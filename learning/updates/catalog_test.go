package updates

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/learning"
)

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
