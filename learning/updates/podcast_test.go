package updates

import (
	"strings"
	"testing"
)

const bbcFixture = `<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><item><title>Give someone a break</title><link>http://www.bbc.co.uk/programmes/p1234567</link><itunes:image href="http://ichef.bbci.co.uk/images/episode.jpg" /></item></channel></rss>`
const hapaFixture = `<rss xmlns:acast="https://schema.acast.com/1.0/" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><item><title>日常会話</title><link>https://hapaeikaiwa.com/not-found</link><acast:episodeUrl>661</acast:episodeUrl><itunes:image href="https://assets.pippa.io/shows/cover.jpg" /></item><item><title>次の話題</title><acast:episodeUrl>next-episode</acast:episodeUrl></item></channel></rss>`

func TestParsePodcastsUsePlayableEpisodePages(t *testing.T) {
	tests := []struct{ source, feed, link, image string }{
		{"Hapa英会話 Podcast", hapaFixture, "https://shows.acast.com/hapa-podcast/episodes/661", "https://assets.pippa.io/shows/cover.jpg"},
		{"BBC Learning English", bbcFixture, "https://www.bbc.co.uk/programmes/p1234567", "https://ichef.bbci.co.uk/images/episode.jpg"},
	}
	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			episodes, err := parsePodcast(strings.NewReader(test.feed), test.source)
			if err != nil || len(episodes) == 0 {
				t.Fatalf("episodes = %#v, error = %v", episodes, err)
			}
			if episodes[0].URL != test.link || episodes[0].Image != test.image || episodes[0].Kind != "音声" {
				t.Fatalf("unexpected episode: %#v", episodes[0])
			}
		})
	}
}

func TestPodcastRejectsUnsafeLinksAndImages(t *testing.T) {
	fixture := `<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><item><title>bad</title><link>https://evil.test/page</link></item><item><title>good</title><link>https://www.bbc.co.uk/programmes/p1</link><itunes:image href="https://evil.test/image.jpg"/></item></channel></rss>`
	episodes, err := parsePodcast(strings.NewReader(fixture), "BBC Learning English")
	if err != nil || len(episodes) != 1 || episodes[0].Image != "" {
		t.Fatalf("unexpected result: %#v, %v", episodes, err)
	}
}
