package models

import "time"

type Card struct {
	ID          int64     `json:"id"`
	OracleId    string    `json:"oracleId"`
	Name        string    `json:"name"`
	ManaCost    string    `json:"manaCost"`
	Cmc         string    `json:"cmc"`
	TypeLine    string    `json:"typeLine"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
