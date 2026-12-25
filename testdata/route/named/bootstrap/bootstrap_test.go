package bootstrap

import (
	"context"

	"go.laravel.com/urls"

	"example.com/app/route/named/faked"
)

var _ = faked.Options

// The test is built with package faked, whose route needs no parameter.
var _ = func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show") }
