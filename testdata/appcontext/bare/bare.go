// Package bare holds the cases of the contexts that have no application, which
// appcontext reports where a function needs one. The oracle runs each case of
// Roots, Names, and Fine, and each function that takes the context of a test.
package bare

import (
	"context"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/hash"
	"go.laravel.com/lang"
	"go.laravel.com/process"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/view"
	"go.laravel.com/workflow"
)

type key struct{}

// A team is one that a feature is checked for.
type team struct{}

func (team) FeatureScope() string { return "Team|1" }

var beta = feature.Define("beta", func(context.Context, team) (bool, error) { return true, nil })

// SendMail is a job.
type SendMail struct{}

func (SendMail) Handle(context.Context) error { return nil }

// background is a context that nothing in the package changes.
var background = context.Background()

// Roots are the ways that a context without an application comes to a call.
var Roots = []func(){
	func() {
		config.From(context.Background()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		_, _ = hash.Make((context.TODO()), "secret") // want `hash\.Make needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		ctx := context.Background()
		_ = cache.Put(ctx, "k", "v", time.Hour) // want `cache\.Put needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		var ctx = context.TODO()
		_, _, _ = cache.Get[string](ctx, "k") // want `cache\.Get needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		_, _ = db.Exec(background, "select 1") // want `db\.Exec needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, _ = process.Run(ctx, "ls") // want `process\.Run needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		first, cancel := context.WithCancel(context.WithValue(context.Background(), key{}, 1))
		defer cancel()
		second, cause := context.WithCancelCause(context.WithoutCancel(first))
		defer cause(nil)
		_ = date.Now(second) // want `date\.Now needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		at := time.Now().Add(time.Hour)
		first, cancel := context.WithDeadline(context.Background(), at)
		defer cancel()
		second, cancel := context.WithDeadlineCause(first, at, nil)
		defer cancel()
		third, cancel := context.WithTimeoutCause(second, time.Hour, nil)
		defer cancel()
		_ = storage.From(third) // want `storage\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGUSR1)
		defer stop()
		_ = lang.Locale(ctx) // want `lang\.Locale needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() { ctx := context.Background(); func() { _ = config.From(ctx) }() },                       // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	func() { _ = db.Transaction(context.Background(), func(context.Context) error { return nil }) }, // want `db\.Transaction needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}

// Names are the calls whose panic names another function, or whose context
// isn't the first argument.
var Names = []func(){
	func() {
		_ = view.VendorAsset(context.Background(), "admin", "app.css") // want `urls\.To needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		_ = date.Today(context.Background()) // want `date\.Now needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		_, _ = queue.OnQueue("mail").Dispatch(context.Background(), SendMail{}) // want `queue\.Dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		_, _ = feature.For(team{}).All(context.Background()) // want `feature\.Scoped\.All needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		_ = feature.Everyone.Forget(feature.Everyone{}, context.Background(), beta) // want `feature\.Everyone\.Forget needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() {
		_, _ = workflow.StartOnce(context.Background(), "expenses.1", nil) // want `workflow\.Start needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
	},
	func() { laravel.Background(context.Background(), func(context.Context) error { return nil }) }, // want `laravel\.Background needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}

// A Suite has the methods of its test.
type Suite struct{ *testing.T }

// Test gives a function the context of a test.
func Test(t *testing.T) {
	_ = config.From(t.Context()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}

// Attempt gives the context of a test to a function that takes the test first.
func Attempt(t *testing.T) {
	queuetest.Attempt(t, t.Context(), SendMail{}) // want `queue\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}

// Helper is given the test as a testing.TB.
func Helper(t testing.TB) {
	ctx := t.Context()
	_ = config.From(ctx) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}

// Embedded calls the method of the test that a suite embeds.
func Embedded(s Suite) {
	_ = config.From(s.Context()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}

// Benchmark and Fuzz are given the contexts of a benchmark and of a fuzz test.
func Benchmark(b *testing.B) {
	_ = config.From(b.Context()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}

func Fuzz(f *testing.F) {
	_ = config.From(f.Context()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)`
}
