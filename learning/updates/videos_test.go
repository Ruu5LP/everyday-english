package updates

import (
	"strings"
	"testing"
)

const videoFixture = `<feed xmlns="http://www.w3.org/2005/Atom" xmlns:yt="http://www.youtube.com/xml/schemas/2015"><title>英語チャンネル</title><entry><yt:videoId>Abcdefg_123</yt:videoId><title>日常会話</title></entry><entry><yt:videoId>invalid</yt:videoId><title>不正なID</title></entry></feed>`

func TestParseVideoFeedCreatesValidLinks(t *testing.T) {
	items, err := parseVideos(strings.NewReader(videoFixture))
	if err != nil || len(items) != 1 {
		t.Fatalf("videos = %#v, error = %v", items, err)
	}
	if items[0].URL != "https://www.youtube.com/watch?v=Abcdefg_123" || items[0].Source != "YouTube · 英語チャンネル" {
		t.Fatalf("unexpected video: %#v", items[0])
	}
}
