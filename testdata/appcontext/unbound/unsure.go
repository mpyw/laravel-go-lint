package unbound

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

// Shared may be given another query by another package, and CountPosts another
// function.
var (
	Shared     = db.Table("posts")
	CountPosts = laravel.Once(count)
)

type repository struct{ users *db.Query }

func users() *db.Query { return db.Table("users").On(Conn) }

func counter() func(context.Context) (int, error) { return count }

// Unsure are calls that the analyzer says nothing of. In some the receiver may
// have an application or a connection. In the others it has none, and the
// analyzer doesn't see it, or doesn't check the method.
func Unsure(q *db.Query, r repository, name string, post *Post, lock bool) {
	ctx := context.Background()
	_, _ = q.Count(ctx)
	_, _ = r.users.Count(ctx)
	_, _ = users().Count(ctx)
	_, _ = users().Where("id", ">", 1).Count(ctx)
	_, _ = Shared.Count(ctx)
	_, _ = CountPosts(ctx)
	_, _ = counter()(ctx)

	assigned := db.Table("users")
	if lock {
		assigned = assigned.On(Conn)
	}
	_, _ = assigned.Count(ctx)

	table := db.Table
	_, _ = table("users").Count(ctx)
	_, _ = func() func(context.Context) (int, error) { return count }()(ctx)

	// Each may give a query on a connection.
	_, _ = db.Table("users").When(lock, func(q *db.Query) *db.Query { return q.On(Conn) }).Count(ctx)
	_, _ = model.Query[User]().Scope(func(q *model.Builder[User]) *model.Builder[User] { return q.On(Conn) }).Count(ctx)

	// Each panics, with one name or another.
	_, _ = model.Query[User]().LockForUpdate().First(ctx)
	_, _ = model.Query[User]().Update(ctx, db.Values{"votes": 1})
	_, _ = model.Query[User]().Update(ctx, nil)
	_, _ = model.Related[User](post, "user").First(ctx)
	_, _, _ = cache.Use(name).Get[string](ctx, "k")
	_, _, _ = cache.Use("").Get[string](ctx, "k")

	// The table has the methods of the framework's constructors only.
	_, _ = (*db.Query).Count(db.Table("users"), ctx)
	_ = new(mail.Mailer).Send(ctx, nil)
	for range db.Table("users").Chunk[User](ctx, 100) {
		break
	}
}
