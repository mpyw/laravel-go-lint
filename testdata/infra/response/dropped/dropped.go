// Package dropped is the cases of a write over HTTP whose response the code may drop.
package dropped

import (
	"context"
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/httpclient"
)

// A Case sends a request to url.
type Case func(ctx context.Context, url string) error

// Unnoticed are the cases that give no error when the server refuses the request.
var Unnoticed = []Case{plain, chained, put, patch, standalone, declared, later, named, closure, retried, kept}

var order = map[string]int{"total": 1}

func plain(ctx context.Context, url string) error {
	_, err := httpclient.Post(ctx, url) // want `^a status such as 500 from this Post goes unnoticed, since the response is dropped and the error is nil for any status: call httpclient\.EnsureSuccessful\(\)\.Post instead$`

	return err
}

func chained(ctx context.Context, url string) error {
	if _, err := httpclient.JSON(order).Post(ctx, url); err != nil { // want `a status such as 500 from this Post goes unnoticed, .*call EnsureSuccessful\(\) before Post`
		return err
	}

	return nil
}

func put(ctx context.Context, url string) error {
	_, err := (httpclient.Token("secret").AcceptJSON()).Put(ctx, url) // want `from this Put goes unnoticed, .*before Put`

	return err
}

func patch(ctx context.Context, url string) error {
	_, err := httpclient.Patch(ctx, url) // want `from this Patch goes unnoticed, .*httpclient\.EnsureSuccessful\(\)\.Patch instead`

	return err
}

func standalone(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).JSON(order).Post(ctx, url) // want `from this Post goes unnoticed`

	return err
}

func declared(ctx context.Context, url string) error {
	var _, err = httpclient.Post(ctx, url) // want `from this Post goes unnoticed`

	return err
}

func later(ctx context.Context, url string) error {
	var err error
	_, err = httpclient.Post(ctx, url) // want `from this Post goes unnoticed`
	if err != nil {
		slog.Error("charge", "error", err)
	}

	return nil
}

func named(ctx context.Context, url string) (err error) {
	_, err = httpclient.Post(ctx, url) // want `from this Post goes unnoticed`

	return
}

func closure(ctx context.Context, url string) error {
	send := func() error {
		_, err := httpclient.Post(ctx, url) // want `from this Post goes unnoticed`

		return err
	}

	return send()
}

func always(error, int) bool { return true }

func retried(ctx context.Context, url string) error {
	_, err := httpclient.RetryWhen(always).Post(ctx, url) // want `from this Post goes unnoticed`

	return err
}

// Noticed are the cases that fail for a refused request, or that the analyzer can't
// decide.
var Noticed = []Case{ensured, ensuredChain, retrying, hooked, transported, redirected, variable, returned, read, both, bound, get, deleted, send, dropped, blanked, method}

func ensured(ctx context.Context, url string) error {
	_, err := httpclient.EnsureSuccessful().Post(ctx, url)

	return err
}

func ensuredChain(ctx context.Context, url string) error {
	_, err := httpclient.JSON(order).EnsureSuccessful().AcceptJSON().Post(ctx, url)

	return err
}

func retrying(ctx context.Context, url string) error {
	_, err := httpclient.Retry(1).Post(ctx, url)

	return err
}

func hooked(ctx context.Context, url string) error {
	var status int
	_, err := httpclient.AfterResponse(func(res *httpclient.Response) { status = res.Status }).Post(ctx, url)
	if err == nil && status >= 400 {
		return io.ErrUnexpectedEOF
	}

	return err
}

func transported(ctx context.Context, url string) error {
	_, err := httpclient.Transport(http.DefaultTransport).Post(ctx, url)

	return err
}

func redirected(ctx context.Context, url string) error {
	_, err := httpclient.CheckRedirect(nil).Post(ctx, url)

	return err
}

var client = httpclient.BaseURL("").EnsureSuccessful()

func api() *httpclient.Client { return client }

func variable(ctx context.Context, url string) error {
	_, err := client.Post(ctx, url)

	return err
}

func returned(ctx context.Context, url string) error {
	_, err := api().Post(ctx, url)

	return err
}

func read(ctx context.Context, url string) error {
	res, err := httpclient.Post(ctx, url)
	if err != nil {
		return err
	}

	return res.EnsureSuccessful()
}

func both(ctx context.Context, url string) error {
	res, _ := httpclient.Post(ctx, url)

	return res.EnsureSuccessful()
}

func bound(ctx context.Context, url string) error {
	post := httpclient.New(httpclient.Options{}).Post
	_, err := post(ctx, url)

	return err
}

func get(ctx context.Context, url string) error {
	_, err := httpclient.Get(ctx, url)

	return err
}

func deleted(ctx context.Context, url string) error {
	_, err := httpclient.Delete(ctx, url)

	return err
}

func send(ctx context.Context, url string) error {
	_, err := httpclient.Send(ctx, http.MethodPost, url)

	return err
}

func dropped(ctx context.Context, url string) error {
	_, _ = httpclient.Post(ctx, url)

	return nil
}

func blanked(ctx context.Context, url string) error {
	_, err := httpclient.Post(ctx, url)
	_ = err

	return nil
}

func method(ctx context.Context, url string) error {
	_, err := (*httpclient.Client).Post(client, ctx, url)

	return err
}

type outcome struct{ err error }

func kept(ctx context.Context, url string) error {
	var last outcome
	_, last.err = httpclient.Post(ctx, url) // want `from this Post goes unnoticed`

	return last.err
}
