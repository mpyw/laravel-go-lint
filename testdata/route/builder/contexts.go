package builder

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/factory"
	"go.laravel.com/head"
	"go.laravel.com/log"
	"go.laravel.com/search"
	"go.laravel.com/vite"
)

// Member is a user who logs in.
type Member struct{ ID string }

// AuthIdentifier is the member's ID.
func (m Member) AuthIdentifier() string { return m.ID }

// AuthPassword is empty: no one logs in with it.
func (Member) AuthPassword() string { return "" }

// AuthRememberToken is empty too.
func (Member) AuthRememberToken() string { return "" }

// Running is the application whose context the cases of Contexts have, and Pool a
// connection of its own.
var (
	Running *laravel.App
	Pool    *db.DB
)

// Contexts are the functions that return a context with something more, or something
// less. The context that they are given holds the log value plan and the hidden value
// admin, and the application has a connection called reporting.
var Contexts = []Case[context.Context]{
	{
		func(ctx context.Context) { log.With(ctx, "tenant", "acme") }, // want "With returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return log.With(ctx, "tenant", "acme") },
	},
	{
		func(ctx context.Context) { ctx = log.With(ctx, "tenant", "acme") }, // want "this call of With has no effect, since nothing uses the new context that it gives ctx"
		func(ctx context.Context) context.Context {
			ctx = log.With(ctx, "tenant", "acme")
			return ctx
		},
	},
	{
		func(ctx context.Context) { log.Without(ctx, "plan") }, // want "Without returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return log.Without(ctx, "plan") },
	},
	{
		func(ctx context.Context) { log.WithHidden(ctx, "admin", "2") }, // want "WithHidden returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return log.WithHidden(ctx, "admin", "2") },
	},
	{
		func(ctx context.Context) { log.WithoutHidden(ctx, "admin") }, // want "WithoutHidden returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return log.WithoutHidden(ctx, "admin") },
	},
	{
		func(ctx context.Context) { _ = log.With(ctx, "tenant", "acme") }, // want "With returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return log.With(ctx, "tenant", "acme") },
	},
	{
		func(ctx context.Context) { auth.WithUser(ctx, &Member{"7"}) }, // want "WithUser returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return auth.WithUser(ctx, &Member{"7"}) },
	},
	{
		func(ctx context.Context) { event.Muted(ctx) }, // want "Muted returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return event.Muted(ctx) },
	},
	{
		func(ctx context.Context) { search.Muted(ctx) }, // want "Muted returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return search.Muted(ctx) },
	},
	{
		func(ctx context.Context) { broadcast.ToOthers(ctx) }, // want "ToOthers returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return broadcast.ToOthers(ctx) },
	},
	{
		func(ctx context.Context) { broadcast.ExceptSocket(ctx, "1.2") }, // want "ExceptSocket returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return broadcast.ExceptSocket(ctx, "1.2") },
	},
	{
		func(ctx context.Context) { broadcast.WithRequestSocket(ctx, "1.2") }, // want "WithRequestSocket returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return broadcast.WithRequestSocket(ctx, "1.2") },
	},
	{
		func(ctx context.Context) { vite.WithCSPNonce(ctx, "abc") }, // want "WithCSPNonce returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return vite.WithCSPNonce(ctx, "abc") },
	},
	{
		func(ctx context.Context) { head.NewContext(ctx, head.Config{}, head.Page{}) }, // want "NewContext returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return head.NewContext(ctx, head.Config{}, head.Page{}) },
	},
	{
		func(ctx context.Context) { factory.WithFaker(ctx, nil) }, // want "WithFaker returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return factory.WithFaker(ctx, nil) },
	},
	{
		func(ctx context.Context) { social.FakeDenied(ctx, social.Google) }, // want "FakeDenied returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return social.FakeDenied(ctx, social.Google) },
	},
	{
		func(ctx context.Context) { social.Fake(ctx, social.Google, &social.Profile{}) }, // want "Fake returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context {
			return social.Fake(ctx, social.Google, &social.Profile{})
		},
	},
	{
		func(ctx context.Context) { db.Connection(ctx, "reporting") }, // want "Connection returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return db.Connection(ctx, "reporting") },
	},
	{
		func(ctx context.Context) { db.Writer(ctx) }, // want "Writer returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return db.Writer(ctx) },
	},
	{
		func(ctx context.Context) { db.TrackWrites(ctx) }, // want "TrackWrites returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return db.TrackWrites(ctx) },
	},
	{
		func(ctx context.Context) { db.Concurrent(ctx) }, // want "Concurrent returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return db.Concurrent(ctx) },
	},
	{
		func(ctx context.Context) { Pool.Context(ctx) }, // want "Context returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return Pool.Context(ctx) },
	},
	{
		func(ctx context.Context) { Running.Context(ctx) }, // want "Context returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(ctx context.Context) context.Context { return Running.Context(ctx) },
	},
}

// InTransaction is the function that leaves a transaction. The context that it is
// given is in one.
var InTransaction = []Case[context.Context]{
	{
		func(tx context.Context) { db.Outside(tx) }, // want "Outside returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns"
		func(tx context.Context) context.Context { return db.Outside(tx) },
	},
}

// UnsureContexts are calls that the analyzer leaves alone. The oracle doesn't run
// them.
var UnsureContexts = []func(ctx context.Context){
	// It marks the request's own record, so nothing has to use what it returns.
	func(ctx context.Context) { db.ReadFromWriter(ctx) },
	// The call may be a check that the connection is configured: it panics if not.
	func(ctx context.Context) { _ = db.Connection(ctx, "reporting") },
	// The result goes somewhere.
	func(ctx context.Context) { _ = db.InTransaction(db.Outside(ctx)) },
	// The function has another way to give the copy.
	func(ctx context.Context) { log.Value(ctx, "tenant") },
}
