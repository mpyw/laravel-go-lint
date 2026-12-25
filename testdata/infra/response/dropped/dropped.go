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

// Unnoticed are the cases that give no error when the server refuses the request. Their client
// has no options of an application.
var Unnoticed = []Case{plain, chained, put, patch, declared, later, named, closure, retried, kept}

var order = map[string]int{"total": 1}

func plain(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Post(ctx, url) // want `^a status such as 500 from this Post goes unnoticed, since the response is dropped and the error is nil for any status: call EnsureSuccessful\(\) before Post$`

	return err
}

func chained(ctx context.Context, url string) error {
	if _, err := httpclient.New(httpclient.Options{}).JSON(order).Post(ctx, url); err != nil { // want `a status such as 500 from this Post goes unnoticed, .*call EnsureSuccessful\(\) before Post`
		return err
	}

	return nil
}

func put(ctx context.Context, url string) error {
	_, err := (httpclient.New(httpclient.Options{}).Token("secret").AcceptJSON()).Put(ctx, url) // want `from this Put goes unnoticed, .*before Put`

	return err
}

func patch(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Patch(ctx, url) // want `from this Patch goes unnoticed, .*call EnsureSuccessful\(\) before Patch`

	return err
}

func declared(ctx context.Context, url string) error {
	var _, err = httpclient.New(httpclient.Options{}).Post(ctx, url) // want `from this Post goes unnoticed`

	return err
}

func later(ctx context.Context, url string) error {
	var err error
	_, err = httpclient.New(httpclient.Options{}).Post(ctx, url) // want `from this Post goes unnoticed`
	if err != nil {
		slog.Error("charge", "error", err)
	}

	return nil
}

func named(ctx context.Context, url string) (err error) {
	_, err = httpclient.New(httpclient.Options{}).Post(ctx, url) // want `from this Post goes unnoticed`

	return
}

func closure(ctx context.Context, url string) error {
	send := func() error {
		_, err := httpclient.New(httpclient.Options{}).Post(ctx, url) // want `from this Post goes unnoticed`

		return err
	}

	return send()
}

func always(error, int) bool { return true }

func retried(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).RetryWhen(always).Post(ctx, url) // want `from this Post goes unnoticed`

	return err
}

type outcome struct{ err error }

func kept(ctx context.Context, url string) error {
	var last outcome
	_, last.err = httpclient.New(httpclient.Options{}).Post(ctx, url) // want `from this Post goes unnoticed`

	return last.err
}

// Noticed are the cases that fail for a refused request, or that the analyzer can't
// decide.
var Noticed = []Case{ensured, ensuredChain, retrying, hooked, transported, redirected, variable, returned, read, both, bound, get, deleted, send, dropped, blanked, method}

func ensured(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).EnsureSuccessful().Post(ctx, url)

	return err
}

func ensuredChain(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).JSON(order).EnsureSuccessful().AcceptJSON().Post(ctx, url)

	return err
}

func retrying(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Retry(1).Post(ctx, url)

	return err
}

func hooked(ctx context.Context, url string) error {
	var status int
	_, err := httpclient.New(httpclient.Options{}).AfterResponse(func(res *httpclient.Response) { status = res.Status }).Post(ctx, url)
	if err == nil && status >= 400 {
		return io.ErrUnexpectedEOF
	}

	return err
}

func transported(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Transport(http.DefaultTransport).Post(ctx, url)

	return err
}

func redirected(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).CheckRedirect(nil).Post(ctx, url)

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
	res, err := httpclient.New(httpclient.Options{}).Post(ctx, url)
	if err != nil {
		return err
	}

	return res.EnsureSuccessful()
}

func both(ctx context.Context, url string) error {
	res, _ := httpclient.New(httpclient.Options{}).Post(ctx, url)

	return res.EnsureSuccessful()
}

func bound(ctx context.Context, url string) error {
	post := httpclient.New(httpclient.Options{}).Post
	_, err := post(ctx, url)

	return err
}

func get(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Get(ctx, url)

	return err
}

func deleted(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Delete(ctx, url)

	return err
}

func send(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Send(ctx, http.MethodPost, url)

	return err
}

func dropped(ctx context.Context, url string) error {
	_, _ = httpclient.New(httpclient.Options{}).Post(ctx, url)

	return nil
}

func blanked(ctx context.Context, url string) error {
	_, err := httpclient.New(httpclient.Options{}).Post(ctx, url)
	_ = err

	return nil
}

func method(ctx context.Context, url string) error {
	_, err := (*httpclient.Client).Post(client, ctx, url)

	return err
}
