package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var DeckVersion = factory.New(func(fake *factory.Faker) models.DeckVersion {
	return models.DeckVersion{
		Version:     1,
		Description: new(fake.Sentence()),
	}
}).For("deck", Deck)
