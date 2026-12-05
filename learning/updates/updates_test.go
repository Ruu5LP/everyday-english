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
