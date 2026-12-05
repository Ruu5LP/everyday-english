package captures

import (
	"context"
	"net/url"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type NewCapture struct {
	Text      string  `json:"text"`
	Meaning   *string `json:"meaning"`
	SourceURL *string `json:"source_url"`
}

func (f *NewCapture) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Text, rule.Required, rule.Max(500)),
		rule.Field(&f.Meaning, rule.Max(1000)),
		rule.Field(&f.SourceURL, rule.URL, rule.Max(2048), rule.Func(withoutURLCredentials)),
	)
}

func withoutURLCredentials(_ context.Context, field validation.Field) error {
	parsed, err := url.Parse(field.String())
	if err == nil && parsed.User != nil {
		return field.Fail("URLにユーザー名やパスワードを含めることはできません。")
	}
	return nil
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Capture", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewCapture]()
	if err != nil {
		return web.Fail(err)
	}
	phrase := models.CustomPhrase{
		UserID:    models.CurrentUser(r).ID,
		Text:      form.Text,
		Meaning:   form.Meaning,
		SourceURL: form.SourceURL,
	}
	if err := model.Create(r, &phrase); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/vocabulary")
}

type EditMeaning struct {
	Meaning string `json:"meaning"`
}

func (f *EditMeaning) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Meaning, rule.Required, rule.Max(1000)))
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[EditMeaning]()
	if err != nil {
		return web.Fail(err)
	}
	phrase, err := model.Query[models.CustomPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "custom_phrase")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &phrase, db.Values{"meaning": input.Meaning}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/vocabulary")
}

func Destroy(r *web.Request) *web.Response {
	phrase, err := model.Query[models.CustomPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "custom_phrase")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &phrase); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/vocabulary")
}
