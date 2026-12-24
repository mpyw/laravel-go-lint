// Command command holds the calls of a main function, which has no context from Laravel.
// The oracle can't import it. Package bare has a case of the fix.
package main

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// early runs before main.
var early = config.From(context.Background()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`

type tool struct{}

func (tool) main() {
	_ = config.From(context.Background()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
}

func setUp() {
	_ = config.From(context.Background()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
}

func main() {
	app, err := laravel.New(laravel.Options{})
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	_ = config.From(ctx) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(in main, pass app\.Context\(ctx\), with the app of laravel\.New\))$`
	_ = config.From(app.Context(ctx))
	// A function in main may be a handler, which has a request to pass.
	_ = func(*web.Request) *web.Response {
		_ = config.From(context.Background()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`

		return web.NoContent()
	}
	_ = early
	tool{}.main()
	setUp()
}
