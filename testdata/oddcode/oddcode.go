// Package oddcode holds the smallest code that each of these panics, or loops, of an
// analyzer was found with. Nobody runs it.
package oddcode

import (
	"context"
	"net/http"
	"sync"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/slack"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	. "example.com/app/model/models"
)

func authored() (*Post, any, string) { return &Post{}, &User{}, "user" }

func queried() (*model.Builder[Post], any, string) { return model.Query[Post](), &User{}, "user" }

func ignoring() (model.UniqueRule[User], any) { return model.Unique[User]("email"), 1 }

func channeled() (*routing.Channels, string, func(*web.Request) (bool, error)) {
	return nil, "pages", nil
}

func requested() (*http.Client, *http.Request) { return http.DefaultClient, nil }

// One call gives all the arguments, and the receiver of a method expression.
func several() {
	model.Associate(authored())
	_ = (*model.Builder[Post]).WhereBelongsTo(queried())
	_ = model.UniqueRule[User].Ignore(ignoring())
	(*routing.Channels).PrivateRequest(channeled())
	_, _ = (*http.Client).Do(requested())
}

func named() (*web.Request, string) { return nil, "page" }

// A handler that reads a parameter with such a call.
func read(r *web.Request) *web.Response { return web.Text((*web.Request).PathValue(named())) }

// Import has a JobOptions that the queue never calls, whose literal has no fields.
type Import struct{}

// Handle does nothing.
func (Import) Handle(context.Context) error { return nil }

// JobOptions returns a map.
func (Import) JobOptions() map[string]int { return map[string]int{"tries": 1} }

// UniqueID is one that a job without options doesn't need.
func (*Import) UniqueID() string { return "" }

func dispatched(ctx context.Context) {
	_, _ = queue.Dispatch(ctx, Import{})
}

// A function named _ is in no scope, and its form has no size.
func _[T any](ctx context.Context) {
	type form struct{ Name T }
	var f form
	_, _ = validation.Validate(ctx, &f, rule.Field(&f.Name, rule.Required))
}

// Odd is a rule whose method is declared by an interface alone.
type Odd interface {
	validation.Rule
	Implicit() error
}

func ruled(o Odd) {
	var f struct{ A string }
	validation.For(&f, rule.Field(&f.A, o))
}

// Endless is a pointer to itself.
type Endless *Endless

// Listed has a field that is one.
type Listed struct {
	ID    int64
	Title string  `search:"text"`
	Next  Endless `search:"filterable"`
}

var _ = laravel.Options{Searchable: []any{Listed{}}}

// Page is a model whose name has type arguments.
type Page[T any] struct {
	ID   int64
	Data T
}

var _ = laravel.Routes{Channels: func(channel *routing.Channels) {
	channel.PrivateRequest("pages.{id}", func(r *web.Request) (bool, error) {
		_, err := model.FromRoute[Page[int]](r)

		return err == nil, err
	})
	channel.PrivateRequest(subscribed())
}}

// Snooze is a Slack action with a name of its own.
type Snooze struct{}

func (Snooze) ActionName() string { return "snooze" }

func (Snooze) Handle(context.Context, *slack.Interaction) error { return nil }

// A type without a name has the name of the action that it embeds.
var _ = slack.Button{Action: struct{ Snooze }{}}

func snoozes() (slack.Action, slack.Action) { return Snooze{}, struct{ Snooze }{} }

func registered(app *laravel.Registrar) { app.SlackActions(snoozes()) }

func subscribed() (string, func(*web.Request) (bool, error)) { return "pages", nil }

// A Nicked has a field that one map gives together with another.
type Nicked struct {
	ID   int64
	Nick string
	Has  bool
}

var nicks map[int64]string

func nick(ctx context.Context, n *Nicked, id int64) error {
	n.Nick, n.Has = nicks[id]

	return model.Update(ctx, n, db.Values{"has": true})
}

// The function around this call has no parameters.
func waits(run *workflow.Run) {
	var wg sync.WaitGroup
	wg.Go(func() { _ = workflow.CurrentStep(run) })
	wg.Wait()
}

// An Account logs in, and Ref is another name for a pointer to one.
type Account struct{ ID string }

func (a Account) AuthIdentifier() string  { return a.ID }
func (Account) AuthPassword() string      { return "" }
func (Account) AuthRememberToken() string { return "" }

type Ref = *Account

func bearer(r *web.Request) (Ref, error) {
	id := r.BearerToken()
	account, err := model.Find[Account](r.Context(), id)

	return &account, err
}

var _ = auth.Via(bearer)

type answer struct {
	Owner Owner
	Err   error
}

// An Owner is a user that auth logs in.
type Owner struct{ Password string }

func (Owner) AuthIdentifier() string    { return "" }
func (o Owner) AuthPassword() string    { return o.Password }
func (Owner) AuthRememberToken() string { return "" }

// Go itself declares the method Error, in no package.
func answered(r *web.Request) *web.Response {
	page := answer{Owner: *r.User[Owner]()}
	_ = page.Err.Error()

	return web.JSON(page)
}

type tables struct{}

// A method may have two type arguments.
func (tables) Of[K, V any]() *db.Query { return db.Table("stats") }

type counting struct{}

func (counting) Handle(run *workflow.Run) error {
	if _, err := (tables{}).Of[int, string]().Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(time.Hour)
}

// A Code is read from a text.
type Code struct{ Value string }

func (*Code) UnmarshalText([]byte) error { return nil }
func (*Code) Rules() validation.Rules    { return validation.Rules{} }

type paged[T any] struct{ Item T }

// The form has the field of a type argument, so no field of this package holds a Code.
func ofCode(r *web.Request) { _, _ = r.Validate[paged[Code]]() }

type sized struct{ Width, Height, Depth int }

type counted struct {
	sized
	Count int
}

// A key may name a field of an embedded struct, so there may be more keys than fields.
func ofPromoted() *web.Response {
	return web.JSON(counted{Width: 1, Height: 2, Depth: 3, Count: 4})
}
