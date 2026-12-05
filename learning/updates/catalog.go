// Package updates collects public articles, video feeds and podcasts for the local homepage.
package updates

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"app/learning"
)

type Media struct {
	Title  string `json:"title"`
	Source string `json:"source"`
	Kind   string `json:"kind"`
	URL    string `json:"url"`
	Image  string `json:"image"`
}

type snapshot struct {
	Articles       []learning.Article `json:"articles"`
	JapaneseVideos []Media            `json:"japanese_videos"`
	EnglishVideos  []Media            `json:"english_videos"`
	HapaAudio      []Media            `json:"hapa_audio"`
	BBCAudio       []Media            `json:"bbc_audio"`
}

type Catalog struct {
	mu     sync.RWMutex
	data   snapshot
	path   string
	client *http.Client
}

const articleURL = "https://ej.alc.co.jp/tag/STUDY"
const japaneseVideoURL = "https://www.youtube.com/feeds/videos.xml?channel_id=UCPlreGCqby4Qg9Vuem5scpw"
const englishVideoURL = "https://www.youtube.com/feeds/videos.xml?channel_id=UCKyTokYo0nK2OA-az-sDijA"
const hapaAudioURL = "https://feeds.acast.com/public/shows/hapa-podcast"
const bbcAudioURL = "https://podcasts.files.bbci.co.uk/p02pc9zn.rss"

// Start immediately refreshes in the background, then refreshes every six hours while the app runs.
func Start(path string) *Catalog {
	c := &Catalog{path: path, client: contentClient()}
	if cached, err := loadSnapshot(path); err != nil {
		log.Printf("content cache: %v", err)
	} else {
		c.data = cached
	}
	go func() {
		c.refresh(context.Background())
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			c.refresh(context.Background())
		}
	}()
	return c
}

// Content returns fresh results before the manually curated fallback entries.
func (c *Catalog) Content() ([]learning.Article, []Media, []Media) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	articles := make([]learning.Article, 0, len(c.data.Articles)+len(learning.Articles))
	seen := make(map[string]bool)
	for _, list := range [][]learning.Article{c.data.Articles, learning.Articles} {
		for _, article := range list {
			if !seen[article.URL] && !excluded(article.Title) {
				articles = append(articles, article)
				seen[article.URL] = true
			}
		}
	}
	// Keep both languages represented, rather than letting one frequent channel crowd out the other.
	japanese := c.data.JapaneseVideos
	if len(japanese) == 0 {
		japanese = []Media{{Title: "レストラン・カフェ英会話：英語で注文＆質問", Source: "YouTube", Kind: "動画", URL: "https://www.youtube.com/watch?v=twMqs9Mn0q0", Image: "https://i.ytimg.com/vi/twMqs9Mn0q0/hqdefault.jpg"}}
	}
	english := c.data.EnglishVideos
	if len(english) == 0 {
		english = []Media{{Title: "日常の会話を聞いてみよう：What Is It?", Source: "VOA Learning English", Kind: "動画・音声", URL: "https://learningenglish.voanews.com/a/lets-learn-english-lesson-4/3168920.html", Image: "https://gdb.voanews.com/c829a13b-9764-4b89-ad70-1edbdc3d8013_tv_w250_r1.jpg"}}
	}
	videos := make([]Media, 0, 4)
	for i := 0; i < 2; i++ {
		if i < len(japanese) {
			videos = append(videos, japanese[i])
		}
		if i < len(english) {
			videos = append(videos, english[i])
		}
	}
	audio := make([]Media, 0, 2)
	for _, episodes := range [][]Media{c.data.HapaAudio, c.data.BBCAudio} {
		if len(episodes) > 0 {
			audio = append(audio, episodes[0])
		}
	}
	if len(audio) == 0 {
		audio = append(audio, Media{Title: "音声付き：海外旅行で使える英会話フレーズ", Source: "ENGLISH JOURNAL", Kind: "音声", URL: "https://ej.alc.co.jp/tag/STUDY/20201029-tabieigo", Image: "https://image-ej.alc.co.jp/images/CUVlbPdfmw3C72nNR4XsqOz.webp"})
	}
	return articles, videos, audio
}

func (c *Catalog) refresh(ctx context.Context) {
	articles, articleErr := fetch(c.client, ctx, articleURL, parseArticles)
	ja, jaErr := fetch(c.client, ctx, japaneseVideoURL, parseVideos)
	en, enErr := fetch(c.client, ctx, englishVideoURL, parseVideos)
	hapa, hapaErr := fetchPodcast(c.client, ctx, hapaAudioURL, "Hapa英会話 Podcast")
	bbc, bbcErr := fetchPodcast(c.client, ctx, bbcAudioURL, "BBC Learning English")
	for _, err := range []error{articleErr, jaErr, enErr, hapaErr, bbcErr} {
		if err != nil {
			log.Printf("content refresh: %v", err)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(articles) > 0 {
		c.data.Articles = articles
	}
	if len(ja) > 0 {
		c.data.JapaneseVideos = ja
	}
	if len(en) > 0 {
		c.data.EnglishVideos = en
	}
	if len(hapa) > 0 {
		c.data.HapaAudio = hapa
	}
	if len(bbc) > 0 {
		c.data.BBCAudio = bbc
	}
	if articleErr != nil && jaErr != nil && enErr != nil && hapaErr != nil && bbcErr != nil {
		return
	}
	if err := c.save(); err != nil {
		log.Printf("content cache: %v", err)
	}
}
