// Package updates collects public articles, video feeds and podcasts for the local homepage.
package updates

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"app/learning"
	"golang.org/x/net/html"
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
const maxResponseBytes = 4 << 20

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

func loadSnapshot(path string) (snapshot, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return snapshot{}, nil
	}
	if err != nil {
		return snapshot{}, err
	}
	var cached snapshot
	if err := json.Unmarshal(data, &cached); err != nil {
		return snapshot{}, err
	}
	return cached, nil
}

// Follow redirects only within the original feed's origin, never to a different service.
func contentClient() *http.Client {
	return &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			origin := via[0].URL
			if req.URL.Scheme != origin.Scheme || req.URL.Host != origin.Host || req.URL.User != nil {
				return fmt.Errorf("redirect to a different origin is not allowed")
			}
			return nil
		},
	}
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

func fetch[T any](client *http.Client, ctx context.Context, address string, parse func(io.Reader) ([]T, error)) ([]T, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "EverydayEnglishLocal/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", address, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%s: read response: %w", address, err)
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("%s: response too large", address)
	}
	items, err := parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("%s: no matching items", address)
	}
	return items, nil
}

func (c *Catalog) save() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0755); err != nil {
		return err
	}
	data, err := json.Marshal(c.data)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(c.path), ".content-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(name, c.path)
}

func parseArticles(r io.Reader) ([]learning.Article, error) {
	root, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	var items []learning.Article
	walk(root, func(node *html.Node) {
		if node.Type != html.ElementNode || !hasClass(node, "item") {
			return
		}
		var href, title, image string
		walk(node, func(n *html.Node) {
			if n.Type != html.ElementNode {
				return
			}
			if n.Data == "a" && hasClass(n, "thumbnail") {
				href = attr(n, "href")
			}
			if n.Data == "img" && image == "" {
				image = attr(n, "data-src")
				if image == "" {
					image = attr(n, "src")
				}
			}
			if hasClass(n, "title") {
				title = strings.TrimSpace(textContent(n))
			}
		})
		link, err := url.Parse(href)
		if err != nil || !strings.HasPrefix(href, "/tag/STUDY/") || link.Host != "" || title == "" || excluded(title) {
			return
		}
		imageURL, err := url.Parse(image)
		if err != nil || imageURL.Scheme != "https" || imageURL.Hostname() != "image-ej.alc.co.jp" || imageURL.User != nil || imageURL.Port() != "" {
			image = ""
		}
		items = append(items, learning.Article{Title: title, Source: "ENGLISH JOURNAL", URL: "https://ej.alc.co.jp" + href, Category: category(title), ImageURL: image})
	})
	return items, nil
}

func walk(n *html.Node, visit func(*html.Node)) {
	visit(n)
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		walk(child, visit)
	}
}
func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}
func hasClass(n *html.Node, class string) bool {
	for _, value := range strings.Fields(attr(n, "class")) {
		if value == class {
			return true
		}
	}
	return false
}
func textContent(n *html.Node) string {
	var b strings.Builder
	walk(n, func(node *html.Node) {
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
		}
	})
	return b.String()
}
func excluded(title string) bool {
	title = strings.ToLower(title)
	for _, word := range []string{"toeic", "toefl", "ielts", "versant", "英検", "資格試験", "試験対策", "受験"} {
		if strings.Contains(title, word) {
			return true
		}
	}
	return false
}
func category(title string) string {
	for _, word := range []string{"旅行", "空港", "ホテル", "旅先", "レストラン", "観光"} {
		if strings.Contains(title, word) {
			return "旅行英語"
		}
	}
	for _, word := range []string{"日常", "会話", "あいさつ", "挨拶", "友達", "友人", "話す"} {
		if strings.Contains(title, word) {
			return "日常会話"
		}
	}
	for _, word := range []string{"勉強法", "学習法", "教材", "アプリ"} {
		if strings.Contains(title, word) {
			return "勉強法・教材"
		}
	}
	return "単語・表現"
}

var videoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

type atomFeed struct {
	Title   string `xml:"title"`
	Entries []struct {
		ID    string `xml:"http://www.youtube.com/xml/schemas/2015 videoId"`
		Title string `xml:"title"`
	} `xml:"entry"`
}

func parseVideos(r io.Reader) ([]Media, error) {
	var feed atomFeed
	if err := xml.NewDecoder(r).Decode(&feed); err != nil {
		return nil, err
	}
	var videos []Media
	for _, entry := range feed.Entries {
		if !videoID.MatchString(entry.ID) || strings.TrimSpace(entry.Title) == "" || excluded(entry.Title) {
			continue
		}
		videos = append(videos, Media{Title: entry.Title, Source: "YouTube · " + strings.TrimSpace(feed.Title), Kind: "動画", URL: "https://www.youtube.com/watch?v=" + entry.ID, Image: "https://i.ytimg.com/vi/" + entry.ID + "/hqdefault.jpg"})
	}
	return videos, nil
}
