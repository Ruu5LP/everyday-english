package routes

import (
	"app/handlers/captures"
	"app/handlers/news"
	"app/handlers/registrations"
	"app/handlers/savedphrases"
	"app/handlers/sessions"
	"app/handlers/translatedmeanings"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"net/http"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", news.Index).Name("home")
	route.Get("/terms", func(r *web.Request) *web.Response { return inertia.Render("Terms", nil) })
	route.Get("/capture", captures.Create)
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("login"))
		route.Get("/register", registrations.Create)
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(5))
	})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/capture/form", captures.Create)
		route.Post("/capture", captures.Store)
		route.Post("/captures/{custom_phrase}/translation", translatedmeanings.Store)
		route.Patch("/captures/{custom_phrase}", captures.Update)
		route.Delete("/captures/{custom_phrase}", captures.Destroy)
		route.Get("/vocabulary", savedphrases.Index)
		route.Post("/vocabulary", savedphrases.Store)
		route.Delete("/vocabulary/{saved_phrase}", savedphrases.Destroy)
	})
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
