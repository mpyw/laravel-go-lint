// Package webhooks holds functions of an application that the background work of
// package background calls.
package webhooks

import (
	"context"
	"net/http"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"
)

// Send posts to url.
func Send(ctx context.Context, url string) error {
	_, err := httpclient.Post(ctx, url)

	return err
}

// A Client posts to one URL.
type Client struct{ URL string }

// Send posts to the client's URL.
func (c *Client) Send(ctx context.Context) error { return Send(ctx, c.URL) }

// Detached posts to url, also when ctx has ended.
func Detached(ctx context.Context, url string) error {
	return Send(context.WithoutCancel(ctx), url)
}

// Path reads the request, and runs nothing.
func Path(r *web.Request) string { return r.URL.Path }

// Ping gets url with net/http.
func Ping(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	return res.Body.Close()
}
