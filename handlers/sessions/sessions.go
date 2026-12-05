package sessions

import (
	"errors"
	"log"

	"app/models"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email), rule.Field(&f.Password, rule.Required))
}
func Create(r *web.Request) *web.Response { return inertia.Render("Login", nil) }
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	key := "login:" + form.Email + "|" + r.IP()
	limit := rate.PerMinute(5)
	if _, err := rate.Attempt(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "ログインの試行回数が多すぎます。しばらく待ってください。"))
		}
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		return web.Fail(err)
	}
	if err := rate.Clear(r, key); err != nil {
		log.Print("login: unable to reset rate limit")
	}
	return auth.RedirectIntended("/")
}
func Destroy(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
	}
	inertia.ClearHistory(r)
	return web.Redirect("/")
}
