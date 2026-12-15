package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/decks"
	"app/handlers/deckversions"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Resource("decks", routing.Resource{
		Index:   decks.Index,
		Store:   decks.Store,
		Update:  decks.Update,
		Destroy: decks.Destroy,
	})

	route.Prefix("/decks/{deck}").Name("decks.").Resource("versions", routing.Resource{
		Store: deckversions.Store,
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
