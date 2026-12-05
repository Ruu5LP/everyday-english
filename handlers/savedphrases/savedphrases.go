package savedphrases

import (
	"app/learning"
	"app/models"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"net/http"
)

type SavePhrase struct {
	Key string `json:"key"`
}

func (f *SavePhrase) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.Max(100)))
}

type Entry struct {
	ID     int64           `json:"id"`
	Phrase learning.Phrase `json:"phrase"`
}

func Index(r *web.Request) *web.Response {
	saved, err := model.Query[models.SavedPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	entries := []Entry{}
	for _, item := range saved {
		if phrase, ok := learning.FindPhrase(item.PhraseKey); ok {
			entries = append(entries, Entry{item.ID, phrase})
		}
	}
	custom, err := model.Query[models.CustomPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Vocabulary", inertia.Props{"entries": entries, "customEntries": custom})
}
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SavePhrase]()
	if err != nil {
		return web.Fail(err)
	}
	if _, ok := learning.FindPhrase(form.Key); !ok {
		return web.Abort(http.StatusNotFound)
	}
	user := models.CurrentUser(r)
	count, err := model.Query[models.SavedPhrase]().WhereEq("user_id", user.ID).WhereEq("phrase_key", form.Key).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count == 0 {
		item := models.SavedPhrase{UserID: user.ID, PhraseKey: form.Key}
		if err := model.Create(r, &item); err != nil {
			return web.Fail(err)
		}
	}
	return web.Redirect("/")
}
func Destroy(r *web.Request) *web.Response {
	item, err := model.Query[models.SavedPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "saved_phrase")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/vocabulary")
}
