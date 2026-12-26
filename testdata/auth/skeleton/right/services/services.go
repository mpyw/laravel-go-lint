// Package services builds what the application shares.
package services

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
)

// Services has nothing yet.
type Services struct{}

// New builds the services.
func New(*config.Env, *laravel.App) Services { return Services{} }

// From gives the services of a context.
func From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }
