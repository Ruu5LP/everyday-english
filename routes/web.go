package routes

import (
	"net/http"

	"app/handlers/news"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/vocabulary"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", news.Index).Name("home")
	route.Get("/terms", func(r *web.Request) *web.Response { return inertia.Render("Terms", nil) })
	route.Get("/capture", vocabulary.CaptureForm)
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("login"))
		route.Get("/register", registrations.Create)
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(5))
	})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/capture/form", vocabulary.CaptureForm)
		route.Post("/capture", vocabulary.StoreCustom)
		route.Post("/captures/{custom_phrase}/translation", vocabulary.StoreTranslation)
		route.Patch("/captures/{custom_phrase}", vocabulary.UpdateCustom)
		route.Delete("/captures/{custom_phrase}", vocabulary.DeleteCustom)
		route.Get("/vocabulary", vocabulary.Index)
		route.Post("/vocabulary", vocabulary.StorePreset)
		route.Delete("/vocabulary/{saved_phrase}", vocabulary.DeletePreset)
	})
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
