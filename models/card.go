package models

import "time"

type Card struct {
	ID        int64     `json:"id"`
	OracleID  string    `json:"oracle_id"`
	Name      string    `json:"name"`
	ManaCost  *string   `json:"mana_cost"`
	CMC       *int      `json:"cmc"`
	TypeLine  *string   `json:"type_line"`
	Colors    *string   `json:"colors"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
