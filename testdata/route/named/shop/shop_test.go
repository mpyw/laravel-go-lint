package shop

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
)

// What a test does with Routes, and the names that it builds URLs of, say
// nothing of the program: the call of package shop is still reported.
var (
	_ = []func(*routing.Router, *config.Config){Routes}
	_ = func(ctx context.Context) (string, error) { return urls.Route(ctx, "mall.shops.show") }
)
