package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDecksAreListedInCreationOrder(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.Deck)
	second := client.Create(factories.Deck)

	client.GetJSON("/api/decks").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.id", first.ID).
		AssertJSONPath("1.name", second.Name)
}

func TestADeckCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/decks", map[string]any{
		"name":        "  Mono Green Gargos  ",
		"format":      "Commander",
		"description": "Meu primeiro deck",
	}).
		AssertCreated().
		AssertJSONPath("name", "Mono Green Gargos").
		AssertJSONPath("format", "Commander")

	client.AssertDatabaseHas("decks", db.Values{"name": "Mono Green Gargos", "description": "Meu primeiro deck"})
}

func TestADeckRequiresANameAndFormat(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/decks", map[string]any{"name": "   ", "description": "x"}).
		AssertUnprocessable().
		AssertInvalid("name", "format")

	client.AssertDatabaseCount("decks", 0)
}

func TestUpdatingADeckOnlyChangesTheFieldsSent(t *testing.T) {
	client := tests.New(t)
	deck := client.Create(factories.Deck, func(deck *models.Deck) {
		deck.Name = "Old name"
		deck.Format = "Modern"
	})

	client.PatchJSON("/api/decks/"+itoa(deck.ID), map[string]any{"name": "New name"}).
		AssertOK().
		AssertJSONPath("id", deck.ID).
		AssertJSONPath("name", "New name").
		AssertJSONPath("format", "Modern")

	client.AssertDatabaseHas("decks", db.Values{"id": deck.ID, "name": "New name", "format": "Modern", "description": *deck.Description})
}

func TestUpdatingADeckRejectsAnEmptyName(t *testing.T) {
	client := tests.New(t)
	deck := client.Create(factories.Deck)

	client.PutJSON("/api/decks/"+itoa(deck.ID), map[string]any{"name": ""}).
		AssertUnprocessable().
		AssertInvalid("name")
}

func TestADeckCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	deck := client.Create(factories.Deck)

	client.DeleteJSON("/api/decks/" + itoa(deck.ID)).AssertNoContent()

	client.AssertDatabaseMissing("decks", db.Values{"id": deck.ID})
}

func TestMissingDecksReturnNotFound(t *testing.T) {
	client := tests.New(t)

	client.PutJSON("/api/decks/999", map[string]any{"name": "x"}).AssertNotFound()
	client.DeleteJSON("/api/decks/999").AssertNotFound()
	client.DeleteJSON("/api/decks/6aed5ba091286b8f107ab7d9").AssertNotFound()
}
