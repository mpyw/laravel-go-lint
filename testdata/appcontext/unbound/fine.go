package unbound

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

var (
	// App and Conn are the application and the connection of the cases.
	App  *laravel.App
	Conn *db.DB
	// Request is one that the application serves.
	Request *web.Request
)

// Fine are calls that work: the receiver or the context has the application, or
// a connection, or the method doesn't need one.
var Fine = []func(){
	func() { _, _ = db.Table("users").Count(Request) },
	func() { _, _ = model.Query[User]().First(App.Context(context.Background())) },
	func() { _, _ = db.Table("users").Count(Conn.Context(context.Background())) },
	func() { _, _ = db.Table("users").On(Conn).Where("votes", ">", 1).Count(context.Background()) },
	func() { _, _ = model.Query[User]().On(Conn).Count(context.Background()) },
	func() {
		_ = db.Transaction(Request, func(ctx context.Context) error {
			_, err := active.Count(ctx)
			return err
		})
	},
	func() { _, _, _ = cache.From(Request).Get[string](context.Background(), "k") },
	func() { _, _ = cache.New(cache.NewMemoryStore(), "").Memo().Has(Request, "k") },
	func() { _, _ = storage.From(Request).Exists(context.Background(), "a.txt") },
	func() { _, _ = process.New(process.Options{}).Dir("/").Run(context.Background(), "true") },
	func() { _, _ = countUsers(Request) },
	// The panic comes when the range starts, and nothing ranges over it.
	func() { _ = db.Table("users").Chunk[User](context.Background(), 100) },
	// The method returns before it needs a connection.
	func() { _, _ = model.Query[User]().Update(context.Background(), nil) },
}
