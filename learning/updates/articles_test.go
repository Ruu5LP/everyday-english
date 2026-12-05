package updates

import (
	"strings"
	"testing"
)

const articleFixture = `<div class="article-item-list"><div class="item"><a class="thumbnail" href="/tag/STUDY/hotel"><img data-src="https://image-ej.alc.co.jp/images/hotel.webp"></a><div class="title">海外ホテルで使う英語</div></div><div class="item"><a class="thumbnail" href="/tag/STUDY/exam"><img data-src="https://image-ej.alc.co.jp/exam.jpg"></a><div class="title">TOEIC試験の対策</div></div><div class="item"><a class="thumbnail" href="https://evil.test/a"></a><div class="title">旅行の英語</div></div></div>`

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
