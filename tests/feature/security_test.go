package feature_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"app/database/factories"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func TestCrossSiteRequestCannotSaveAWord(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).WithHeader("Sec-Fetch-Site", "cross-site").
		Post("/capture", url.Values{"text": {"hello"}}).AssertStatus(419)
	client.AssertDatabaseEmpty("custom_phrases")
}

func TestConcurrentLoginAttemptsRespectLimit(t *testing.T) {
	client := tests.New(t)
	login := client.WithContext(db.Concurrent).WithoutRedirects()
	const attempts = 10
	start := make(chan struct{})
	results := make(chan string, attempts)
	var pending sync.WaitGroup
	for range attempts {
		pending.Go(func() {
			<-start
			response := login.From("/login").Post("/login", url.Values{"email": {"missing@example.com"}, "password": {"wrong-password"}})
			if invalid, ok := errors.AsType[*web.InputError](response.Cause); response.Status == http.StatusFound && ok {
				if strings.Contains(invalid.Error(), "ログインの試行回数が多すぎます") {
					results <- "limited"
				} else {
					results <- "invalid"
				}
			} else {
				results <- fmt.Sprintf("unexpected HTTP %d", response.Status)
			}
		})
	}
	close(start)
	pending.Wait()
	close(results)
	counts := map[string]int{}
	for result := range results {
		counts[result]++
	}
	if counts["invalid"] != 5 || counts["limited"] != 5 || len(counts) != 2 {
		t.Fatalf("concurrent login results = %v, want 5 invalid and 5 limited", counts)
	}
}

func TestConcurrentRegistrationsWithSameEmailCreateOnlyOneAccount(t *testing.T) {
	client := tests.New(t)
	registration := client.WithContext(db.Concurrent).From("/register").WithoutRedirects()
	start := make(chan struct{})
	results := make(chan string, 2)
	var pending sync.WaitGroup
	for range 2 {
		pending.Go(func() {
			<-start
			response := registration.Post("/register", url.Values{
				"name": {"Learner"}, "email": {"duplicate@example.com"},
				"password": {"test-password"}, "password_confirmation": {"test-password"},
			})
			if response.Status != http.StatusFound {
				results <- fmt.Sprintf("unexpected HTTP %d", response.Status)
			} else if response.Header.Get("Location") == "/" {
				results <- "created"
			} else if invalid, ok := errors.AsType[*web.InputError](response.Cause); ok && len(invalid.Fields) == 1 && invalid.Fields[0].Field == "email" {
				results <- "duplicate"
			} else {
				results <- "unexpected redirect"
			}
		})
	}
	close(start)
	pending.Wait()
	close(results)
	counts := map[string]int{}
	for result := range results {
		counts[result]++
	}
	if counts["created"] != 1 || counts["duplicate"] != 1 || len(counts) != 2 {
		t.Fatalf("concurrent registrations = %v, want one account and one duplicate error", counts)
	}
	client.AssertDatabaseCount("users", 1)
}

func TestLoginLimitBlocksCorrectPasswordUntilCapacityReturns(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{"name": {"Learner"}, "email": {"limit@example.com"}, "password": {"test-password"}, "password_confirmation": {"test-password"}}).AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/")
	for range 5 {
		client.From("/login").Post("/login", url.Values{"email": {"limit@example.com"}, "password": {"wrong-password"}}).AssertRedirectBackWithErrors("email")
	}
	client.From("/login").Post("/login", url.Values{"email": {"limit@example.com"}, "password": {"test-password"}}).
		AssertRedirectBackWithErrors("email").AssertErrorWhere(func(err *web.InputError) bool {
		return strings.Contains(err.Error(), "ログインの試行回数が多すぎます")
	})
	client.Travel(13*time.Second).Post("/login", url.Values{"email": {"limit@example.com"}, "password": {"test-password"}}).AssertRedirect("/")
}

func TestSuccessfulLoginClearsFailedAttempts(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{"name": {"Learner"}, "email": {"reset@example.com"}, "password": {"test-password"}, "password_confirmation": {"test-password"}}).AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/")
	for range 2 {
		for range 4 {
			client.From("/login").Post("/login", url.Values{"email": {"reset@example.com"}, "password": {"wrong-password"}}).AssertRedirectBackWithErrors("email")
		}
		client.Post("/login", url.Values{"email": {"reset@example.com"}, "password": {"test-password"}}).AssertRedirect("/")
		client.Post("/logout", nil).AssertRedirect("/")
	}
}

func TestLoginRateLimitCoversDifferentEmailAddresses(t *testing.T) {
	client := tests.New(t)
	for i := range 20 {
		client.From("/login").Post("/login", url.Values{
			"email": {fmt.Sprintf("learner%d@example.com", i)}, "password": {"wrong-password"},
		}).AssertRedirectBackWithErrors("email")
	}
	client.Post("/login", url.Values{"email": {"another@example.com"}, "password": {"wrong-password"}}).
		AssertStatus(http.StatusTooManyRequests)
}
