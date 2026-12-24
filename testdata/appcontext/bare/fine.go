package bare

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/log"
	"go.laravel.com/rate"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

var (
	// App and Conn are the application and the connection of the cases.
	App  *laravel.App
	Conn *db.DB
	// Request is one that the application serves.
	Request *web.Request
	// Client is a test client of the application.
	Client *laraveltest.Client
)

// Fine are calls that work: the context carries the application, or the
// function doesn't need one.
var Fine = []func(){
	func() { _ = config.From(App.Context(context.Background())) },
	func() { _ = config.From(Request) },
	func() {
		ctx := App.Context(context.Background())
		_ = date.Today(ctx)
	},
	func() { _ = config.From(Client.Context()) },
	func() {
		ctx, cancel := context.WithCancel(App.Context(context.Background()))
		defer cancel()
		_ = config.From(ctx)
	},
	func() {
		// The connection stands in for the application, but only for db.
		_, _ = db.Exec(Conn.Context(context.Background()), "select ? + ?", 1, 2)
	},
	func() { _ = log.With(context.Background(), "k", "v") },
	func() { _ = db.InTransaction(context.Background()) },
	func() { _, _ = validation.Validate(context.Background(), &struct{ Name string }{}) },
	func() { _ = task.Run(context.Background(), func(context.Context) error { return nil }) },
	func() { _ = strings.ToUpper("k") },
	func() { _ = rate.PerMinute(1) },
}

// Served is a test whose context is that of the client.
type Served struct{ testing.TB }

func (Served) Context() context.Context { return Client.Context() }

// Helper is given a test that may be Served.
func Helper(t testing.TB) {
	_ = config.From(t.Context())
}

// Works gives the context of a test to a function that doesn't need an
// application.
func Works(t *testing.T) {
	_ = db.InTransaction(t.Context())
}
