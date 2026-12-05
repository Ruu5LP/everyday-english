// Package vocabulary handles the two kinds of entries shown in the user's wordbook.
package vocabulary

import (
	"app/learning"
	"app/models"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type presetEntry struct {
	ID     int64                 `json:"id"`
	Phrase learning.PresetPhrase `json:"phrase"`
}

// Index shows saved preset phrases alongside the user's custom phrases.
func Index(r *web.Request) *web.Response {
	saved, err := model.Query[models.SavedPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	entries := []presetEntry{}
	for _, item := range saved {
		if phrase, ok := learning.FindPresetPhrase(item.PhraseKey); ok {
			entries = append(entries, presetEntry{item.ID, phrase})
		}
	}
	custom, err := model.Query[models.CustomPhrase]().WhereEq("user_id", models.CurrentUser(r).ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Vocabulary", inertia.Props{"entries": entries, "customEntries": custom})
}
