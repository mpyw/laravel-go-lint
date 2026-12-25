// Package sent is the writes over HTTP with the client of the application, whose response the
// code drops. The commands unheard, customized, and client import it.
package sent

import (
	"context"

	"go.laravel.com/httpclient"
)

// A Case sends a request to url.
type Case func(ctx context.Context, url string) error

// Cases give no error when the server refuses the request, unless the application sets its
// client up. The command unheard has a report on each.
var Cases = []Case{plain, chained, put}

func plain(ctx context.Context, url string) error {
	_, err := httpclient.Post(ctx, url)

	return err
}

func chained(ctx context.Context, url string) error {
	if _, err := httpclient.JSON([]int{1}).Post(ctx, url); err != nil {
		return err
	}

	return nil
}

func put(ctx context.Context, url string) error {
	_, err := (httpclient.Token("secret").AcceptJSON()).Put(ctx, url)

	return err
}

// Followed do as the reports on Cases say, or read the status.
var Followed = []Case{ensured, ensuredChain, read}

func ensured(ctx context.Context, url string) error {
	_, err := httpclient.EnsureSuccessful().Post(ctx, url)

	return err
}

func ensuredChain(ctx context.Context, url string) error {
	_, err := httpclient.JSON([]int{1}).EnsureSuccessful().Post(ctx, url)

	return err
}

func read(ctx context.Context, url string) error {
	res, err := httpclient.Post(ctx, url)
	if err != nil {
		return err
	}

	return res.EnsureSuccessful()
}
