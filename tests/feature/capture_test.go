package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func TestCaptureCanBeOpenedBeforeLogin(t *testing.T) {
	client := tests.New(t)
	client.Get("/capture").AssertOK().AssertInertia("Capture")
	client.Get("/capture/form").AssertRedirect("/login")
	client.Post("/capture", url.Values{"text": {"good morning"}}).AssertRedirect("/login")
	client.AssertDatabaseEmpty("custom_phrases")
}

func TestCaptureCanBeSavedWithSourceAndOptionalMeaning(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).Post("/capture", url.Values{
		"text": {"good morning"}, "meaning": {"おはよう"}, "source_url": {"https://example.com/article"},
	}).AssertRedirect("/vocabulary")
	client.AssertDatabaseHas("custom_phrases", db.Values{"user_id": user.ID, "text": "good morning", "meaning": "おはよう", "source_url": "https://example.com/article"})
	client.ActingAs(&user).Post("/capture", url.Values{"text": {"thank you"}}).AssertRedirect("/vocabulary")
	client.AssertDatabaseHas("custom_phrases", db.Values{"user_id": user.ID, "text": "thank you", "meaning": nil, "source_url": nil})
	client.ActingAs(&user).Get("/vocabulary").AssertOK().AssertInertia("Vocabulary")
}

func TestCaptureRejectsMissingTextAndUnsafeSource(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).From("/capture/form").Post("/capture", url.Values{"text": {""}}).AssertRedirectBackWithErrors("text")
	client.ActingAs(&user).From("/capture/form").Post("/capture", url.Values{"text": {"hello"}, "source_url": {"javascript:alert(1)"}}).AssertRedirectBackWithErrors("source_url")
	client.ActingAs(&user).From("/capture/form").Post("/capture", url.Values{"text": {"hello"}, "source_url": {"https://user:password@example.com/article"}}).AssertRedirectBackWithErrors("source_url")
	client.AssertDatabaseEmpty("custom_phrases")
}

func TestCustomPhrasesBelongToTheirUser(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	phrase := models.CustomPhrase{UserID: owner.ID, Text: "good morning"}
	if err := model.Create(client.Context(), &phrase); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/captures/%d", phrase.ID)
	client.ActingAs(&other).Delete(path).AssertStatus(http.StatusNotFound)
	client.AssertDatabaseHas("custom_phrases", db.Values{"id": phrase.ID, "user_id": owner.ID})
	client.ActingAs(&owner).Delete(path).AssertRedirect("/vocabulary")
	client.AssertDatabaseMissing("custom_phrases", db.Values{"id": phrase.ID})
}

func TestRegistrationReturnsToCaptureForm(t *testing.T) {
	client := tests.New(t)
	client.Get("/capture/form").AssertRedirect("/login")
	client.Post("/register", url.Values{
		"name": {"New learner"}, "email": {"new@example.com"},
		"password": {"test-password"}, "password_confirmation": {"test-password"},
	}).AssertRedirect("/capture/form")
}

func TestTranslationsFillOnlyEmptyMeanings(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	phrase := models.CustomPhrase{UserID: owner.ID, Text: "good morning"}
	if err := model.Create(client.Context(), &phrase); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/captures/%d/translation", phrase.ID)
	client.ActingAs(&other).PostJSON(path, map[string]string{"meaning": "おはよう"}).AssertStatus(http.StatusNotFound)
	client.ActingAs(&owner).PostJSON(path, map[string]string{"meaning": "おはよう"}).AssertOK().AssertJSON(map[string]string{"meaning": "おはよう"})
	client.ActingAs(&owner).PostJSON(path, map[string]string{"meaning": "別の意味"}).AssertOK().AssertJSON(map[string]string{"meaning": "おはよう"})
	client.AssertDatabaseHas("custom_phrases", db.Values{"id": phrase.ID, "meaning": "おはよう"})
}

func TestTranslationDoesNotOverwriteManualMeaning(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	meaning := "自分で入力した意味"
	phrase := models.CustomPhrase{UserID: owner.ID, Text: "hello", Meaning: &meaning}
	if err := model.Create(client.Context(), &phrase); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).PostJSON(fmt.Sprintf("/captures/%d/translation", phrase.ID), map[string]string{"meaning": "機械翻訳"}).AssertOK().AssertJSON(map[string]string{"meaning": meaning})
	client.AssertDatabaseHas("custom_phrases", db.Values{"id": phrase.ID, "meaning": meaning})
}

func TestOnlyOwnerCanEditMeaning(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	old := "自動翻訳"
	phrase := models.CustomPhrase{UserID: owner.ID, Text: "hello", Meaning: &old}
	if err := model.Create(client.Context(), &phrase); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/captures/%d", phrase.ID)
	client.ActingAs(&other).Patch(path, url.Values{"meaning": {"書き換え"}}).AssertStatus(http.StatusNotFound)
	client.ActingAs(&owner).Patch(path, url.Values{"meaning": {"こんにちは"}}).AssertRedirect("/vocabulary")
	client.AssertDatabaseHas("custom_phrases", db.Values{"id": phrase.ID, "meaning": "こんにちは"})
}
