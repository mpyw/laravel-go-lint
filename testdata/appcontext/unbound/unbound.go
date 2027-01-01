// Package unbound holds the cases of the receivers that have no application of
// their own, and of the functions that laravel.Once and the like return, which appcontext
// reports when their context has none either. The oracle runs each case of
// Queries, Receivers, and Fine.
package unbound

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/process"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
)

// A Post is a model, and so is a User.
type Post struct {
	ID     int64
	UserID int64
	Title  string
}

type User struct {
	ID    int64
	Name  string
	Votes int64
	Posts []Post `model:"has_many"`
}

// SendMail is a job.
type SendMail struct{}

func (SendMail) Handle(context.Context) error { return nil }

func count(context.Context) (int, error) { return 1, nil }

func find(context.Context, int64) (int, error) { return 1, nil }

// inside runs work in a transaction of the application.
func inside(work func()) {
	_ = db.Transaction(Request, func(context.Context) error { work(); return nil })
}

// bare, active, and countUsers are values that nothing in the package changes.
var (
	bare       = context.Background()
	active     = db.Table("users").Where("active", "=", true)
	countUsers = laravel.Once(count)
)

// C is short, so that each case below is on one line, where the oracle finds its want.
type C = context.Context

func fail[T any](_ T, err error) error { return err }

// Shadowed has another ctx in the function of a transaction than that function's.
func Shadowed() {
	_ = db.Transaction(Request, func(ctx context.Context) error {
		if ctx := bare; ctx != nil {
			_, _ = active.Count(ctx) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(ctx starts from context\.Background\(\)\))$`
		}

		return ctx.Err()
	})
}

// Started runs its query beside the function of a transaction, which may end first, and
// Changed has another context in the variable of a transaction's.
func Started() {
	_ = db.Transaction(Request, func(ctx context.Context) error {
		go active.Count(bare) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`

		return ctx.Err()
	})
}

func Changed() {
	_ = db.Transaction(Request, func(ctx context.Context) error {
		ctx = context.WithoutCancel(bare)
		_, _ = active.Count(bare) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`

		return ctx.Err()
	})
}

// Counted counts in a function of the package.
func Counted() { _, _ = active.Count(bare) } // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`

// Queries are the calls of a query that takes the connection of its context.
var Queries = []func(){
	func() {
		_, _ = model.Query[User]().First(context.Background()) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(model\.Query makes a db\.Table query\))$`
	},
	func() {
		_, _ = db.Table("users").Get[User](context.TODO()) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, _ = model.Query[User]().Where("votes", ">", 100).With("posts").OrderByDesc("id").Limit(3).Get(ctx) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(model\.Query makes a db\.Table query\) \(ctx starts from context\.Background\(\)\))$`
	},
	func() {
		users := db.Table("users")
		named := (users.WhereNotNull("name"))
		_, _ = (named).Count(context.Background()) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = active.Exists(context.Background()) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = db.TableSub(active, "a").Paginate[User](context.Background(), pagination.Page{}) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = model.Query[User]().Select("name").Get[string](context.Background()) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_ = db.Table("users").Insert(context.Background(), db.Values{"name": "Taylor"}) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = model.Query[User]().WhereEq("id", 1).Increment(context.Background(), "votes", 1) // want `db\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		grouped := func(q *model.Builder[User]) *model.Builder[User] { return q.WhereEq("votes", 1).OrWhereEq("votes", 2) }
		_, _ = model.Query[User]().WhereGroup(grouped).Count(context.Background()) // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(model\.Query makes a db\.Table query\))$`
	},
	// The transaction has the application, but the query isn't given its context.
	func() { inside(func() { _, _ = active.Count(bare) }) }, // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`
	Counted,
	// Right in the function of a transaction, its context is the one to pass.
	func() { db.Transaction(Request, func(ctx C) error { return fail(active.Count(bare)) }) },               // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(pass ctx, the context of the transaction\))$`
	func() { db.Transaction(Request, func(tx C) error { return fail(model.Query[User]().Count(bare)) }) },   // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(model\.Query makes a db\.Table query\) \(pass tx, the context of the transaction\))$`
	func() { db.Transaction(Request, func(ctx C) error { return fail(db.Exec(bare, "")) }) },                // want `db\.Exec needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(pass ctx, the context of the transaction\))$`
	func() { db.Transaction(Request, func(ctx C) error { return cache.Put(bare, "k", 1, 0) }) },             // want `cache\.Put needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`
	func() { db.Transaction(Request, func(C) error { return fail(active.Count(bare)) }) },                   // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`
	func() { db.Transaction(Request, func(_ C) error { return fail(active.Count(bare)) }) },                 // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`
	func() { db.Transaction(Request, func(ctx C) error { func() { active.Count(bare) }(); return nil }) },   // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`
	func() { work := func(ctx C) error { return fail(active.Count(bare)) }; db.Transaction(Request, work) }, // want `a db\.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(bare starts from context\.Background\(\)\))$`
}

// Receivers are the calls of the other values that take the application of
// their context, and of the functions that laravel.Once and OnceFor return.
var Receivers = []func(){
	func() {
		_ = mail.To(mail.Address{Email: "a@example.com"}).Send(context.Background(), nil) // want `mail\.Mailer\.Send needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = queue.NewChain(SendMail{}, SendMail{}).OnQueue("mail").Dispatch(context.Background()) // want `a queue\.NewChain dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = queue.NewBatch(SendMail{}).Dispatch(context.Background()) // want `a queue\.NewBatch dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = queue.OnQueue("mail").Chain(SendMail{}).Dispatch(context.Background()) // want `a queue\.NewChain dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = queue.OnConnection("redis").Batch(SendMail{}).Dispatch(context.Background()) // want `a queue\.NewBatch dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = process.Dir("/tmp").Timeout(time.Second).Run(context.Background(), "ls") // want `process\.Run needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		api := httpclient.BaseURL("https://api.example.com").AcceptJSON()
		_, _ = api.Get(context.Background(), "/users") // want `httpclient\.Get needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _, _ = cache.Use("redis").Get[string](context.Background(), "k") // want `cache\.Use needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		const store = "redis"
		_, _ = cache.Use(store).Memo().Has(context.Background(), "k") // want `cache\.Use needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = cache.Memo().Has(context.Background(), "k") // want `cache\.Memo needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = cache.Lock("import", time.Minute).Run(context.Background(), nil) // want `cache\.Lock needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = cache.Lock("import", time.Minute).Release(context.Background()) // want `cache\.Lock needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = cache.Use("redis").Lock("import", time.Minute).Acquire(context.Background()) // want `cache\.Use needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_ = storage.Use("s3").Put(context.Background(), "a.txt", nil) // want `storage\.Use needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
	func() {
		_, _ = countUsers(context.Background()) // want `laravel\.Once needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(laravel\.Once made countUsers\))$`
	},
	func() {
		profile := social.UserInfo("https://id.example.com/userinfo")
		_, _ = profile(context.Background(), social.Token{Access: "a"}) // want `httpclient\.Stream needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(social\.UserInfo made profile\))$`
	},
	func() {
		_, _ = social.UserInfo("https://id.example.com/userinfo")(context.Background(), social.Token{Access: "a"}) // want `httpclient\.Stream needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(social\.UserInfo made this function\))$`
	},
	func() {
		_, _ = laravel.OnceFor(find)(context.Background(), 1) // want `laravel\.OnceFor needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
	},
}
