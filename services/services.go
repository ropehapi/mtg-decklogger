package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	MongoURI string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		MongoURI: env.String("MONGO_URI", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
