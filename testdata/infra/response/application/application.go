// Package application imports options that change the client of the application.
package application

import (
	"context"

	"go.laravel.com/httpclient"

	"example.com/app/infra/response/chosen"
)

var _ = chosen.Options

// Send sends a request with the client of the application.
func Send(ctx context.Context, url string) error {
	_, err := httpclient.Post(ctx, url)

	return err
}
