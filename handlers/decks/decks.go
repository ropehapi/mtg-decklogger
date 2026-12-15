package decks

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewDeck struct {
	Name        string  `json:"name"`
	Format      string  `json:"format"`
	Description *string `json:"description"`
}

func (f *NewDeck) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Format, rule.Required, rule.Max(255)),
	)
}

type DeckChanges struct {
	Name        validation.Sometimes[string]  `json:"name"`
	Format      validation.Sometimes[string]  `json:"format"`
	Description validation.Sometimes[*string] `json:"description"`
}

func (f *DeckChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Format, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	decks, err := model.Query[models.Deck]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(decks)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewDeck]()
	if err != nil {
		return web.Fail(err)
	}

	deck := models.Deck{Name: form.Name, Format: form.Format, Description: form.Description}
	if err := model.Create(r, &deck); err != nil {
		return web.Fail(err)
	}

	return web.Created(deck)
}

func Update(r *web.Request) *web.Response {
	deck, err := model.FromRoute[models.Deck](r, "deck")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DeckChanges]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &deck, db.Values{
		"name":        form.Name,
		"format":      form.Format,
		"description": form.Description,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(deck)
}

func Destroy(r *web.Request) *web.Response {
	deck, err := model.FromRoute[models.Deck](r, "deck")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &deck); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
