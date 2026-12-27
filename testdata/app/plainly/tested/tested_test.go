package tested

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
)

func helper(ctx context.Context) (string, laravel.Options) {
	return From(ctx).Currency, laravel.Options{Services: func(*config.Env, *laravel.App) any { return &Services{} }}
}

var _ = helper
