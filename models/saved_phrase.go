package models

import "time"

type SavedPhrase struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	PhraseKey string    `json:"phrase_key"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
