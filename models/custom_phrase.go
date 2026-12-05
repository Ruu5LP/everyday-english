package models

import "time"

// CustomPhrase is a user's own text, optionally saved from a page by the extension.
// Its name maps to the existing custom_phrases table.
type CustomPhrase struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Text      string    `json:"text"`
	Meaning   *string   `json:"meaning"`
	SourceURL *string   `json:"source_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
