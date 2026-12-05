package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestCrossSiteRequestCannotSaveAWord(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).WithHeader("Sec-Fetch-Site", "cross-site").
		Post("/capture", url.Values{"text": {"hello"}}).AssertStatus(419)
	client.AssertDatabaseEmpty("custom_phrases")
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
