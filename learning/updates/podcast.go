package updates

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Read only the newest entries: podcast feeds can contain years of episodes.
func fetchPodcast(client *http.Client, ctx context.Context, address, source string) ([]Media, error) {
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
	episodes, err := parsePodcast(io.LimitReader(resp.Body, 2<<20), source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if len(episodes) == 0 {
		return nil, fmt.Errorf("%s: no matching episodes", address)
	}
	return episodes, nil
}

type podcastItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	EpisodeSlug string `xml:"https://schema.acast.com/1.0/ episodeUrl"`
	Image       struct {
		URL string `xml:"href,attr"`
	} `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd image"`
}

var episodeSlug = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,150}$`)

func parsePodcast(r io.Reader, source string) ([]Media, error) {
	decoder := xml.NewDecoder(r)
	var episodes []Media
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return episodes, nil
		}
		if err != nil {
			return nil, err
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "item" {
			continue
		}
		var item podcastItem
		if err := decoder.DecodeElement(&item, &element); err != nil {
			return nil, err
		}
		title := strings.TrimSpace(item.Title)
		if title == "" || excluded(title) {
			continue
		}
		var link string
		switch source {
		case "Hapa英会話 Podcast":
			if !episodeSlug.MatchString(item.EpisodeSlug) {
				continue
			}
			link = "https://shows.acast.com/hapa-podcast/episodes/" + item.EpisodeSlug
		case "BBC Learning English":
			link = safePodcastURL(item.Link, "www.bbc.co.uk")
			if link == "" {
				continue
			}
		default:
			return nil, fmt.Errorf("unknown podcast source")
		}
		image := safePodcastURL(item.Image.URL, "assets.pippa.io", "ichef.bbci.co.uk")
		episodes = append(episodes, Media{Title: title, Source: source, Kind: "音声", URL: link, Image: image})
		if len(episodes) == 2 {
			return episodes, nil
		}
	}
}

func safePodcastURL(raw string, allowedHosts ...string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.Port() != "" {
		return ""
	}
	for _, host := range allowedHosts {
		if parsed.Hostname() == host {
			parsed.Scheme = "https"
			return parsed.String()
		}
	}
	return ""
}
