// Package chosen gives the HTTP client of an application options of its own.
package chosen

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/httpclient"
)

// Options are the options of an application whose client fails a refused request.
var Options = laravel.Options{HTTP: func(c *httpclient.Client) *httpclient.Client { return c.EnsureSuccessful() }}

// Own sends a request with a client of its own, which the option doesn't change.
func Own(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Post(ctx, url) // want `from this Post goes unnoticed`

	return err
}
