package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Card = factory.New(func(fake *factory.Faker) models.Card {
	return models.Card{
		OracleId:      fake.UUID(),
		Name:        fake.Words(2),
		TypeLine: fake.Words(1),
	}
})
