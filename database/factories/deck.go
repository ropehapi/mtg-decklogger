package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Deck = factory.New(func(fake *factory.Faker) models.Deck {
	return models.Deck{
		Name:        fake.Words(3),
		Format:      "Commander",
		Description: new(fake.Sentence()),
	}
})
