package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAVersionCanBeAddedToADeck(t *testing.T) {
	client := tests.New(t)
	deck := client.Create(factories.Deck)

	client.PostJSON("/api/decks/"+itoa(deck.ID)+"/versions", map[string]any{
		"version":     2,
		"description": "Primeiro upgrade",
	}).
		AssertCreated().
		AssertJSONPath("deck_id", deck.ID).
		AssertJSONPath("version", 2)

	client.AssertDatabaseHas("deck_versions", db.Values{"deck_id": deck.ID, "version": 2, "description": "Primeiro upgrade"})
}

func TestAVersionRequiresAPositiveVersionNumber(t *testing.T) {
	client := tests.New(t)
	deck := client.Create(factories.Deck)

	client.PostJSON("/api/decks/"+itoa(deck.ID)+"/versions", map[string]any{"description": "x"}).
		AssertUnprocessable().
		AssertInvalid("version")

	client.PostJSON("/api/decks/"+itoa(deck.ID)+"/versions", map[string]any{"version": 0}).
		AssertUnprocessable().
		AssertInvalid("version")
}

func TestAVersionRequiresAnExistingDeck(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/decks/999/versions", map[string]any{"version": 1}).AssertNotFound()
}

func TestADuplicateVersionConflicts(t *testing.T) {
	client := tests.New(t)
	version := client.Create(factories.DeckVersion, func(version *models.DeckVersion) {
		version.Version = 3
	})

	client.PostJSON("/api/decks/"+itoa(version.DeckID)+"/versions", map[string]any{"version": 3}).
		AssertConflict()

	client.AssertDatabaseCount("deck_versions", 1)
}

func TestDeletingADeckDeletesItsVersions(t *testing.T) {
	client := tests.New(t)
	version := client.Create(factories.DeckVersion)

	client.DeleteJSON("/api/decks/" + itoa(version.DeckID)).AssertNoContent()

	client.AssertDatabaseCount("deck_versions", 0)
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
