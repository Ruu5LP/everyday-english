package vocabulary

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type TranslatedMeaning struct {
	Meaning string `json:"meaning"`
}

func (f *TranslatedMeaning) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Meaning, rule.Required, rule.Max(1000)))
}

func StoreTranslation(r *web.Request) *web.Response {
	input, err := r.Validate[TranslatedMeaning]()
	if err != nil {
		return web.Fail(err)
	}
	userID := models.CurrentUser(r).ID
	phrase, err := model.Query[models.CustomPhrase]().WhereEq("user_id", userID).FromRoute(r, "custom_phrase")
	if err != nil {
		return web.Fail(err)
	}
	if phrase.Meaning == nil {
		_, err = model.Query[models.CustomPhrase]().WhereEq("id", phrase.ID).WhereEq("user_id", userID).WhereNull("meaning").Update(r, db.Values{"meaning": input.Meaning})
		if err != nil {
			return web.Fail(err)
		}
		phrase, err = model.Query[models.CustomPhrase]().WhereEq("user_id", userID).FromRoute(r, "custom_phrase")
		if err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(struct {
		Meaning *string `json:"meaning"`
	}{Meaning: phrase.Meaning})
}
