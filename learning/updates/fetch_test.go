package updates

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestContentClientFollowsOnlySameOriginRedirects(t *testing.T) {
	var externalRequests atomic.Int32
	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		externalRequests.Add(1)
		_, _ = io.WriteString(w, bbcFixture)
	}))
	defer external.Close()
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/same":
			http.Redirect(w, r, "/feed", http.StatusFound)
		case "/external":
			http.Redirect(w, r, external.URL, http.StatusFound)
		default:
			_, _ = io.WriteString(w, bbcFixture)
		}
	}))
	defer feed.Close()
	client := contentClient()
	if episodes, err := fetchPodcast(client, context.Background(), feed.URL+"/same", "BBC Learning English"); err != nil || len(episodes) != 1 {
		t.Fatalf("same-origin redirect: %v, episodes: %#v", err, episodes)
	}
	if _, err := fetchPodcast(client, context.Background(), feed.URL+"/external", "BBC Learning English"); err == nil {
		t.Fatal("cross-origin podcast redirect was accepted")
	}
	if _, err := fetch(client, context.Background(), feed.URL+"/external", parseArticles); err == nil {
		t.Fatal("cross-origin article redirect was accepted")
	}
	if count := externalRequests.Load(); count != 0 {
		t.Fatalf("redirect sent %d requests to a different origin", count)
	}
}

func TestFetchRejectsOversizedResponse(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", maxResponseBytes+1))), Header: make(http.Header)}, nil
	})}
	if _, err := fetch(client, context.Background(), "https://example.com", parseArticles); err == nil {
		t.Fatal("oversized response was accepted")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
