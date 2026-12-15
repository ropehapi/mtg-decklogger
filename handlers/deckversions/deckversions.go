package deckversions

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewDeckVersion struct {
	Version     int64   `json:"version"`
	Description *string `json:"description"`
}

func (f *NewDeckVersion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required, rule.Min(1)),
	)
}

func Store(r *web.Request) *web.Response {
	deck, err := model.FromRoute[models.Deck](r, "deck")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewDeckVersion]()
	if err != nil {
		return web.Fail(err)
	}

	version := models.DeckVersion{DeckID: deck.ID, Version: form.Version, Description: form.Description}
	err = model.Create(r, &version)
	if db.IsUniqueViolation(err) {
		return web.Abortf(http.StatusConflict, "Version %d already exists for this deck.", form.Version)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(version)
}
