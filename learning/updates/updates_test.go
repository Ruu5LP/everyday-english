package updates

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"app/learning"
)

const articleFixture = `<div class="article-item-list"><div class="item"><a class="thumbnail" href="/tag/STUDY/hotel"><img data-src="https://image-ej.alc.co.jp/images/hotel.webp"></a><div class="title">海外ホテルで使う英語</div></div><div class="item"><a class="thumbnail" href="/tag/STUDY/exam"><img data-src="https://image-ej.alc.co.jp/exam.jpg"></a><div class="title">TOEIC試験の対策</div></div><div class="item"><a class="thumbnail" href="https://evil.test/a"></a><div class="title">旅行の英語</div></div></div>`
const videoFixture = `<feed xmlns="http://www.w3.org/2005/Atom" xmlns:yt="http://www.youtube.com/xml/schemas/2015"><title>英語チャンネル</title><entry><yt:videoId>Abcdefg_123</yt:videoId><title>日常会話</title></entry><entry><yt:videoId>invalid</yt:videoId><title>不正なID</title></entry></feed>`

func TestParseArticleListingFiltersAndClassifies(t *testing.T) {
	items, err := parseArticles(strings.NewReader(articleFixture))
	if err != nil || len(items) != 1 {
		t.Fatalf("articles = %#v, error = %v", items, err)
	}
	if items[0].Category != "旅行英語" || items[0].URL != "https://ej.alc.co.jp/tag/STUDY/hotel" || items[0].ImageURL != "https://image-ej.alc.co.jp/images/hotel.webp" {
		t.Fatalf("unexpected article: %#v", items[0])
	}
}

func TestParseArticleRejectsImagesWithCredentialsOrNonstandardPorts(t *testing.T) {
	for _, image := range []string{
		"https://user:password@image-ej.alc.co.jp/secret.jpg",
		"https://image-ej.alc.co.jp:8443/image.jpg",
	} {
		fixture := `<div class="item"><a class="thumbnail" href="/tag/STUDY/example"><img src="` + image + `"></a><div class="title">旅行の英語</div></div>`
		items, err := parseArticles(strings.NewReader(fixture))
		if err != nil || len(items) != 1 || items[0].ImageURL != "" {
			t.Fatalf("image %q was accepted: %#v, %v", image, items, err)
		}
	}
}

func TestLoadSnapshotRejectsPartiallyDecodedCache(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if cached, err := loadSnapshot(path); err != nil || len(cached.Articles) != 0 {
		t.Fatalf("missing cache: %#v, %v", cached, err)
	}
	if err := os.WriteFile(path, []byte(`{"articles":[{"title":"partially loaded"}],"japanese_videos":42}`), 0600); err != nil {
		t.Fatal(err)
	}
	if cached, err := loadSnapshot(path); err == nil || len(cached.Articles) != 0 {
		t.Fatalf("invalid cache produced partial results: %#v, %v", cached, err)
	}
	if err := os.WriteFile(path, []byte(`{"articles":[{"title":"valid"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if cached, err := loadSnapshot(path); err != nil || len(cached.Articles) != 1 || cached.Articles[0].Title != "valid" {
		t.Fatalf("valid cache: %#v, %v", cached, err)
	}
}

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
func TestParseVideoFeedCreatesValidLinks(t *testing.T) {
	items, err := parseVideos(strings.NewReader(videoFixture))
	if err != nil || len(items) != 1 {
		t.Fatalf("videos = %#v, error = %v", items, err)
	}
	if items[0].URL != "https://www.youtube.com/watch?v=Abcdefg_123" || items[0].Source != "YouTube · 英語チャンネル" {
		t.Fatalf("unexpected video: %#v", items[0])
	}
}

func TestContentExcludesExamItemsFromCachedData(t *testing.T) {
	c := &Catalog{data: snapshot{Articles: []learning.Article{{Title: "VERSANT試験を攻略", URL: "https://example.com/exam"}}}}
	articles, videos, _ := c.Content()
	for _, article := range articles {
		if article.URL == "https://example.com/exam" {
			t.Fatal("exam article was displayed")
		}
	}
	if len(videos) != 2 {
		t.Fatalf("expected both fallback languages, got %#v", videos)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func TestRefreshKeepsFailedSourceAndPersistsOtherUpdates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	oldVideo := Media{Title: "以前の動画", URL: "https://www.youtube.com/watch?v=abcdefghijk"}
	oldAudio := Media{Title: "以前の音声", URL: "https://shows.acast.com/hapa-podcast/episodes/old"}
	c := &Catalog{path: path, data: snapshot{Articles: []learning.Article{{Title: "古い記事"}}, JapaneseVideos: []Media{oldVideo}, HapaAudio: []Media{oldAudio}}, client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		status, body := http.StatusOK, articleFixture
		switch r.URL.String() {
		case japaneseVideoURL:
			status, body = http.StatusServiceUnavailable, "unavailable"
		case englishVideoURL:
			body = videoFixture
		case hapaAudioURL:
			status, body = http.StatusServiceUnavailable, "unavailable"
		case bbcAudioURL:
			body = bbcFixture
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}}
	c.refresh(context.Background())
	if len(c.data.Articles) != 1 || c.data.Articles[0].Title != "海外ホテルで使う英語" {
		t.Fatalf("article not updated: %#v", c.data.Articles)
	}
	if len(c.data.JapaneseVideos) != 1 || c.data.JapaneseVideos[0] != oldVideo {
		t.Fatalf("failed source was lost: %#v", c.data.JapaneseVideos)
	}
	if len(c.data.EnglishVideos) != 1 {
		t.Fatalf("successful feed missing: %#v", c.data.EnglishVideos)
	}
	if len(c.data.HapaAudio) != 1 || c.data.HapaAudio[0] != oldAudio || len(c.data.BBCAudio) != 1 {
		t.Fatalf("audio sources not independently preserved: %#v / %#v", c.data.HapaAudio, c.data.BBCAudio)
	}
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "以前の動画") {
		t.Fatalf("cache not saved: %s, %v", data, err)
	}
}
