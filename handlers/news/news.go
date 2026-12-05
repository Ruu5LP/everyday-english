package news

import (
	"app/learning/updates"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"sync"
)

var catalogOnce sync.Once
var catalog *updates.Catalog

func Index(r *web.Request) *web.Response {
	catalogOnce.Do(func() { catalog = updates.Start("storage/framework/content-cache.json") })
	articles, videos, audio := catalog.Content()
	return inertia.Render("News", inertia.Props{"articles": articles, "videos": videos, "audio": audio})
}
