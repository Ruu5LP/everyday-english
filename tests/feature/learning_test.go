package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"
)

func TestGuestCanBrowseButCannotUseVocabulary(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertOK().AssertInertia("News")
	client.Get("/vocabulary").AssertRedirect("/login")
	client.Post("/vocabulary", url.Values{"key": {"bill"}}).AssertRedirect("/login")
	client.AssertDatabaseEmpty("saved_phrases")
}

func TestVocabularyShowsOnlyOwnersCustomAndPresetPhrases(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	client.ActingAs(&owner).Post("/vocabulary", url.Values{"key": {"bill"}}).AssertRedirect("/")
	client.ActingAs(&owner).Post("/capture", url.Values{"text": {"hello"}}).AssertRedirect("/vocabulary")
	client.ActingAs(&other).Post("/vocabulary", url.Values{"key": {"weekend"}}).AssertRedirect("/")
	client.ActingAs(&other).Post("/capture", url.Values{"text": {"goodbye"}}).AssertRedirect("/vocabulary")

	client.ActingAs(&owner).Get("/vocabulary").AssertOK().AssertInertia("Vocabulary").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries", 1).First("entries", func(entry *webtest.JSON) {
				entry.Equals("phrase.key", "bill").Etc()
			}).Count("customEntries", 1).First("customEntries", func(entry *webtest.JSON) {
				entry.Equals("text", "hello").Etc()
			})
		})
}

func TestConcurrentSavesOfSamePhraseAreIdempotent(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	authenticated := client.ActingAs(&user).WithContext(db.Concurrent).WithoutRedirects()
	const requests = 8
	start := make(chan struct{})
	statuses := make(chan int, requests)
	var pending sync.WaitGroup
	for range requests {
		pending.Go(func() {
			<-start
			response := authenticated.Post("/vocabulary", url.Values{"key": {"bill"}})
			statuses <- response.Status
		})
	}
	close(start)
	pending.Wait()
	close(statuses)
	for status := range statuses {
		if status != http.StatusFound {
			t.Errorf("concurrent save returned HTTP %d, want 302", status)
		}
	}
	client.AssertDatabaseCount("saved_phrases", 1)
}

func TestRegistrationLoginAndVocabulary(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name": {"Test Learner"}, "email": {"LEARNER@example.com"},
		"password": {"test-password"}, "password_confirmation": {"test-password"},
	}).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"email": "learner@example.com"})
	client.Post("/vocabulary", url.Values{"key": {"bill"}}).AssertRedirect("/")
	client.Post("/vocabulary", url.Values{"key": {"bill"}}).AssertRedirect("/")
	client.AssertDatabaseCount("saved_phrases", 1)
	client.Get("/vocabulary").AssertOK().AssertInertia("Vocabulary")
	client.Post("/logout", nil).AssertRedirect("/")
	client.Get("/vocabulary").AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {"learner@example.com"}, "password": {"test-password"}}).AssertRedirect("/vocabulary")
	client.Get("/vocabulary").AssertOK().AssertInertia("Vocabulary")
}

func TestUsersCannotDeleteSomeoneElsesPhrase(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	item := models.SavedPhrase{UserID: owner.ID, PhraseKey: "bill"}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/vocabulary/%d", item.ID)
	client.ActingAs(&other).Delete(path).AssertStatus(http.StatusNotFound)
	client.AssertDatabaseHas("saved_phrases", db.Values{"id": item.ID, "user_id": owner.ID})
	client.ActingAs(&owner).Delete(path).AssertRedirect("/vocabulary")
	client.AssertDatabaseMissing("saved_phrases", db.Values{"id": item.ID})
}

func TestCannotSaveUnknownPhrase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).Post("/vocabulary", url.Values{"key": {"unknown"}}).AssertStatus(http.StatusNotFound)
	client.AssertDatabaseEmpty("saved_phrases")
}
