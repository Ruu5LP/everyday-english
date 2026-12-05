package updates

import (
	"io"
	"net/url"
	"strings"

	"app/learning"

	"golang.org/x/net/html"
)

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
