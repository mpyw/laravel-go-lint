// Package used calls the framework with what package made gives it, and imports none of
// the framework's packages. So go vet gives the analyzers only the parts of those packages
// that package made refers to. Most calls have a mistake, and nobody runs it.
package used

import (
	"context"
	"time"

	"example.com/app/through/made"
)

// Bad is an answer with an enum that nothing passes.
type Bad struct {
	Level int `json:"level" ai:"enum=1|2"`
}

// Good gives its own schema.
type Good struct {
	Color Color `json:"color" ai:"enum=1"`
}

// Color is a number with a schema.
type Color int

// Schema gives the schema of a color.
func (Color) Schema() made.Schema { return made.Schema{} }

// Agents runs agents and prompts.
func Agents(ctx context.Context) {
	_, _ = made.Billing.Output[Good]().Prompt("x").Run(ctx)
	_, _ = made.Billing.Output[Bad]().Prompt("x").Run(ctx)
	_, _ = made.Asked.Output[Bad]().Timeout(time.Second).Run(ctx)
	_, _ = made.Billing.Prompt("x").Meta("a", 1).Run(ctx)
}

// Stream answers with a stream that is canceled.
func Stream(r *made.Request) *made.Response {
	ctx, cancel := context.WithTimeout(r, time.Minute)
	defer cancel()

	return made.Billing.Prompt("x").Stream(ctx).Response()
}

// Queries reads models and rows.
func Queries(ctx context.Context) {
	_, _ = made.Posts.Where("nope", "=", 1).Get(ctx)
	_, _ = made.Posts.With("Nope").Get(ctx)
	_, _ = made.Rows.Where("id", "<>>", 1).Count(ctx)
	_, _ = made.Found.WhereEq("nope", 1).Get(ctx)
	made.Posts.Where("id", "=", 1)
	_, _ = made.Posts.Get(context.Background())
}

// Plan schedules a task.
func Plan(s *made.Schedule) {
	s.Call("nightly", func(context.Context) error { return nil }).DailyAt("25:00")
}

// Table builds a table.
func Table(t *made.Blueprint) {
	t.Enum("state")
}

// Form is read from a request.
type Form struct {
	Name string    `json:"a.b"`
	C    chan bool `json:"c"`
}

// Handle reads a request.
func Handle(r *made.Request) *made.Response {
	form, _ := r.Validate[Form]()
	_ = r.BindInto(form)
	n, _ := r.Session().Get("n").(int)
	r.Background(func(context.Context) error {
		_, err := made.Posts.Get(r)

		return err
	})
	_, _ = made.Posts.Find(r, n)

	return nil
}

// Register adds routes and channels.
func Register(router *made.Router, channels *made.Channels) {
	router.Get("/{a", Handle)
	made.Routes.Get("/{b", Handle)
	channels.PrivateRequest("pages.{a", func(*made.Request) (bool, error) { return true, nil })
}

// Keep stores values.
func Keep(ctx context.Context, c *made.Console) {
	_ = made.Store.Put(ctx, "a", 1, 60)
	_, _ = made.Store.Lock("a", time.Minute).Acquire(ctx)
	_ = made.Disk.Put(ctx, "../a", nil)
	_ = made.Price == made.Price
	_, _ = c.Confirm(ctx, "Sure?", true)
	_ = made.Tick{Name: "a"}
	_ = made.Text{}
	_ = made.Props{"head": 1, "f": func() {}}
}

// User has no address.
type User struct{ ID int }

// Paid is a notification.
type Paid struct{}

// Messages gives the messages of a channel.
func (Paid) Messages(context.Context, *User) (made.Messages, error) {
	return made.Messages{Channels: []any{&made.Text{}}}, nil
}

// Onboard is a workflow.
type Onboard struct{}

// Handle runs it.
func (Onboard) Handle(_ context.Context, run *made.Run) error {
	for range 2 {
		if err := run.Sleep(5); err != nil {
			return err
		}
	}

	return nil
}
