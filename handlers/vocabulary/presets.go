package vocabulary

import (
	"net/http"

	"app/learning"
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type SavePreset struct {
	Key string `json:"key"`
}

func (f *SavePreset) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.Max(100)))
}

func StorePreset(r *web.Request) *web.Response {
	form, err := r.Validate[SavePreset]()
	if err != nil {
		return web.Fail(err)
	}
	if _, ok := learning.FindPresetPhrase(form.Key); !ok {
		return web.Abort(http.StatusNotFound)
	}
	user := models.CurrentUser(r)
	_, _, err = model.FirstOrCreate[models.SavedPhrase](r, db.Values{"user_id": user.ID, "phrase_key": form.Key}, nil)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}

func DeletePreset(r *web.Request) *web.Response {
	item, err := model.Query[models.SavedPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "saved_phrase")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/vocabulary")
}
