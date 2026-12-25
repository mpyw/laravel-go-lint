// Command notifier drops a response itself.
package main

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/httpclient"
)

func main() {
	_ = laravel.Options{Config: nil}
	_ = notify(context.Background(), "")
}

func notify(ctx context.Context, url string) error {
	_, err := httpclient.Patch(ctx, url) // want `^a status such as 500 from this Patch goes unnoticed, .*: call httpclient\.EnsureSuccessful\(\)\.Patch instead$`

	return err
}
