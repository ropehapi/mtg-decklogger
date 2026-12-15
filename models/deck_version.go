package models

import "time"

type DeckVersion struct {
	ID          int64     `json:"id"`
	DeckID      int64     `json:"deck_id"`
	Version     int64     `json:"version"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Deck *Deck `json:"deck,omitzero" model:"belongs_to"`
}
