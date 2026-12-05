package updates

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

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
