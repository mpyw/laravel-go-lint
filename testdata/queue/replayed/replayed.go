// Package replayed holds the cases of the messages and the counters of a workflow that
// run again when the run goes on.
package replayed

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/workflow"
)

// A Stat counts what the workflows did.
type Stat struct {
	ID     int64
	Count  int64
	Marked bool
}

// Deferred are the calls of the deferred functions.
var Deferred int

func welcome() mail.Message {
	return mail.Message{From: mail.Address{Email: "a@example.com"}, To: []mail.Address{{Email: "b@example.com"}}, Subject: "Hi", Text: "Hi"}
}

func send(ctx context.Context) error { return mail.Send(ctx, welcome()) }

func increment(ctx context.Context) error { return model.Increment(ctx, &Stat{ID: 1}, "count", 1) }

// Approved is the token that some cases wait on.
const Approved = workflow.Token[bool]("approved")

const day = 24 * time.Hour

// Cases are the workflows with a want. Each does its work twice or more.
var Cases = []any{
	Welcome{},
	Assigned{},
	Dropped{},
	Timed{},
	Queried{},
	Built{},
	Between{},
	Deferring{},
	Closing{},
	Ending{},
	Grouped{},
}

// Right do their work once.
var Right = []any{
	Stepped{},
	Inline{},
	Last{},
	Trailing{},
	Awake{},
	Instant{},
	Once{},
	Writing{},
	Computed{},
	Afterwards{},
	Retried{},
	Closed{},
	Finishing{},
	Capped{},
	Grouping{},
	Stored{},
	Marked{},
	Unmarked{},
	Versioned{},
	Saved{},
	Raw{},
	Indexed{},
	Bumped{},
	Won{},
	Renamed{},
	Certain{},
}

// Unsure may do their work twice, which the analyzer doesn't know.
var Unsure = []any{
	Gated{},
	Leaving{},
	Handling{},
	Going{},
	Looping{},
	Elsewhere{},
	Claiming{},
	Aliased{},
	Spread{},
	Scoped{},
	Named{},
	Given{},
	Counting{},
	Expressed{},
	Together{},
	Within{},
	Held{},
	NamedRow{},
	Related{},
	Tabled{},
}

// Welcome sends before it sleeps.
type Welcome struct{}

// Handle runs the workflow.
func (Welcome) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil { // want `mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	if err := run.Sleep(day); err != nil {
		return err
	}
	return nil
}

// Assigned keeps the error.
type Assigned struct{}

// Handle runs the workflow.
func (Assigned) Handle(run *workflow.Run) error {
	err := mail.Send(run, welcome()) // want `mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered`
	if err != nil {
		return err
	}
	_ = run.Sleep(day)
	return nil
}

// Dropped drops the error, and waits.
type Dropped struct{}

// Handle runs the workflow.
func (Dropped) Handle(run *workflow.Run) error {
	mail.To(mail.Address{Email: "c@example.com"}).Send(run, welcome()) // want `mail.Send runs again when the run goes on after run.WaitFor, since each advance calls Handle from the top and only a step is remembered`
	_, err := run.WaitFor(Approved)
	return err
}

// Timed counts, and waits for a time.
type Timed struct{}

// Handle runs the workflow.
func (Timed) Handle(run *workflow.Run) error {
	if err := model.Increment(run, &Stat{ID: 1}, "count", 1); err != nil { // want `model.Increment runs again when the run goes on after run.WaitWithin, since each advance calls Handle from the top and only a step is remembered`
		return err
	}
	if _, _, err := run.WaitWithin(Approved, day); err != nil {
		return err
	}
	return nil
}

// Queried counts with a query.
type Queried struct{}

// Handle runs the workflow.
func (Queried) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Where("id", "=", 1).Increment(run, "count", 1); err != nil { // want `Increment runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered`
		return err
	}
	if err := run.Sleep(day); err != nil {
		return err
	}
	return nil
}

// Built counts with a builder, between a step and a sleep.
type Built struct{}

// Handle runs the workflow.
func (Built) Handle(run *workflow.Run) error {
	if err := run.Do("send", send); err != nil {
		return err
	}
	if _, err := model.Query[Stat]().Where("id", "=", 1).Increment(run, "count", 1); err != nil { // want `Increment runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered`
		return err
	}
	if err := run.Sleep(day); err != nil {
		return err
	}
	return nil
}

// Between sends after a sleep and before another.
type Between struct{}

// Handle runs the workflow.
func (w Between) Handle(run *workflow.Run) error {
	if err := run.Sleep(day); err != nil {
		return err
	}
	if err := mail.Queue(run, welcome()); err != nil { // want `mail.Queue runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered`
		return err
	}
	if err := run.Sleep(day, workflow.Named("again")); err != nil {
		return err
	}
	return nil
}

// Deferring defers a send before it sleeps.
type Deferring struct{}

// Handle runs the workflow.
func (Deferring) Handle(run *workflow.Run) error {
	defer mail.Send(run, welcome()) // want `the deferred mail.Send runs at the end of every advance of the run, such as the one that run.Sleep suspends, since a suspended run runs its deferred calls: call it in a step of run.Do after run.Sleep$`
	if err := run.Sleep(day); err != nil {
		return err
	}
	return nil
}

// Closing sends in a deferred function before it sleeps.
type Closing struct{}

// Handle runs the workflow.
func (Closing) Handle(run *workflow.Run) error {
	defer func() {
		Deferred++
		if err := mail.Send(run, welcome()); err != nil { // want `the deferred mail.Send runs at the end of every advance of the run, such as the one that run.Sleep suspends, since a suspended run runs its deferred calls: call it in a step of run.Do after run.Sleep$`
			return
		}
	}()
	if err := run.Sleep(day); err != nil {
		return err
	}
	return nil
}

// Closed sends in a deferred function once the sleep is over.
type Closed struct{}

// Handle runs the workflow.
func (Closed) Handle(run *workflow.Run) error {
	slept := false
	defer func() {
		if slept {
			_ = mail.Send(run, welcome())
		}
	}()
	if err := run.Sleep(day); err != nil {
		return err
	}
	slept = true
	return nil
}

// Finishing leaves the deferred function until the sleep is over.
type Finishing struct{}

// Handle runs the workflow.
func (Finishing) Handle(run *workflow.Run) error {
	slept := false
	defer func() {
		if !slept {
			return
		}
		_ = mail.Send(run, welcome())
	}()
	if err := run.Sleep(day); err != nil {
		return err
	}
	slept = true
	return nil
}

// Capped counts to one, however often it runs.
type Capped struct{}

// Handle runs the workflow.
func (Capped) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Where("id", "=", 1).WhereLt("stats.count", 1).Increment(run, "count", 1); err != nil {
		return err
	}
	if _, err := model.Query[Stat]().WhereEq("count", 0).Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Grouping asks for the counted column in a group.
type Grouping struct{}

// Handle runs the workflow.
func (Grouping) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereGroup(func(q *db.Query) *db.Query { return q.WhereLt("count", 1) }).Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Stored asks with a query that a variable holds.
type Stored struct{}

// Handle runs the workflow.
func (Stored) Handle(run *workflow.Run) error {
	fresh := db.Table("stats").WhereLt("count", 1)
	if _, err := fresh.Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Grouped asks for another column in a group.
type Grouped struct{}

// Handle runs the workflow.
func (Grouped) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("id", 1) }).WhereExists(db.Table("stats").Select("id")).WhereIn("id", []int64{1}).Increment[int](run, "count", 1); err != nil { // want `Increment runs again when the run goes on after run.Sleep`
		return err
	}
	return run.Sleep(day)
}

func fresh(q *db.Query) *db.Query { return q.WhereLt("count", 1) }

func stats() *db.Query { return fresh(db.Table("stats")) }

func counter() (context.Context, string, int) { return context.Background(), "count", 1 }

// Scoped counts with a function that may ask for the counted column.
type Scoped struct{}

// Handle runs the workflow.
func (Scoped) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Scope(fresh).Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Named asks for a column that it is given, and Given counts in one.
type Named struct{ Column string }

// Handle runs the workflow.
func (w Named) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq(w.Column, 0).Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Given counts in a column that it is given.
type Given struct{ Column string }

// Handle runs the workflow.
func (w Given) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).Increment(run, w.Column, 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Counting counts with a query of a function.
type Counting struct{}

// Handle runs the workflow.
func (Counting) Handle(run *workflow.Run) error {
	if _, err := stats().Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Expressed builds its query with a method expression.
type Expressed struct{}

// Handle runs the workflow.
func (Expressed) Handle(run *workflow.Run) error {
	if _, err := (*db.Query).WhereLt(db.Table("stats"), "count", 1).Increment(run, "count", 1); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereExists(stats()).Increment(run, "count", 1); err != nil {
		return err
	}
	where := db.Table("stats").WhereLt
	if _, err := where("count", 1).Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Together gives the count its arguments from one call.
type Together struct{}

// Handle runs the workflow.
func (Together) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Increment(counter()); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Within asks with another query.
type Within struct{}

// Handle runs the workflow.
func (Within) Handle(run *workflow.Run) error {
	none := db.Table("stats").Select("id").WhereEq("count", 0)
	if _, err := db.Table("stats").WhereExists(none).Increment(run, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Held defers a function that a variable holds.
type Held struct{}

// Handle runs the workflow.
func (Held) Handle(run *workflow.Run) error {
	done := func() { _ = mail.Send(run, welcome()) }
	defer done()
	return run.Sleep(day)
}

// Stepped sends in a step.
type Stepped struct{}

// Handle runs the workflow.
func (Stepped) Handle(run *workflow.Run) error {
	if err := run.Do("send", send); err != nil {
		return err
	}
	if err := run.Sleep(day); err != nil {
		return err
	}
	return nil
}

// Inline sends in the function of a step.
type Inline struct{}

// Handle runs the workflow.
func (Inline) Handle(run *workflow.Run) error {
	if err := run.Do("send", func(ctx context.Context) error {
		return mail.Send(ctx, welcome())
	}); err != nil {
		return err
	}
	if err := run.Sleep(day); err != nil {
		return err
	}
	return nil
}

// Last sends after its last sleep.
type Last struct{}

// Handle runs the workflow.
func (Last) Handle(run *workflow.Run) error {
	if err := run.Sleep(day); err != nil {
		return err
	}
	return mail.Send(run, welcome())
}

// Trailing sends after its last sleep, and checks the error.
type Trailing struct{}

// Handle runs the workflow.
func (Trailing) Handle(run *workflow.Run) error {
	if err := run.Sleep(day); err != nil {
		return err
	}
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return nil
}

// Awake never sleeps.
type Awake struct{}

// Handle runs the workflow.
func (Awake) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return run.Do("nothing", func(context.Context) error { return nil })
}

// Instant sleeps for no time.
type Instant struct{}

// Handle runs the workflow.
func (Instant) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	if err := run.Sleep(0); err != nil {
		return err
	}
	_, _, err := run.WaitWithin(Approved, 0)
	return err
}

// Gated sends only when it has not yet.
type Gated struct{}

// Handle runs the workflow.
func (Gated) Handle(run *workflow.Run) error {
	count, err := run.Step("count", func(ctx context.Context) (int, error) {
		return model.Query[Stat]().Count(ctx)
	})
	if err != nil {
		return err
	}
	if count == 1 {
		if err := mail.Send(run, welcome()); err != nil {
			return err
		}
	}
	return run.Sleep(day)
}

// Once ends before it sleeps once it has sent.
type Once struct{}

// Handle runs the workflow.
func (Once) Handle(run *workflow.Run) error {
	stat, err := model.Find[Stat](run, 1)
	if err != nil {
		return err
	}
	if stat.Count > 0 {
		return nil
	}
	if err := model.Increment(run, &stat, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Leaving may end before it sleeps.
type Leaving struct{ Quiet bool }

// Handle runs the workflow.
func (w Leaving) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	if w.Quiet {
		return nil
	}
	return run.Sleep(day)
}

// Handling may end with another error than none.
type Handling struct{}

// Handle runs the workflow.
func (Handling) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); errors.Is(err, context.Canceled) {
		return nil
	}
	return run.Sleep(day)
}

// Writing writes the same row each time.
type Writing struct{}

// Handle runs the workflow.
func (Writing) Handle(run *workflow.Run) error {
	if err := model.Update(run, &Stat{ID: 1}, db.Values{"count": 1}); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Going goes past the sleep with a goto.
type Going struct{}

// Handle runs the workflow.
func (Going) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	goto done
done:
	log := func() {}
	log()
	return run.Sleep(day)
}

// Looping sends and sleeps in a loop.
type Looping struct{}

// Handle runs the workflow.
func (w Looping) Handle(run *workflow.Run) error {
	for range 2 {
		if err := mail.Send(run, welcome()); err != nil {
			return err
		}
	}
	for i := range 2 {
		if err := run.Sleep(day, workflow.Named(string(rune('a'+i)))); err != nil {
			return err
		}
	}
	return nil
}

// Elsewhere sends in a function of its own.
type Elsewhere struct{}

// Handle runs the workflow.
func (Elsewhere) Handle(run *workflow.Run) error {
	if err := send(run); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Computed sleeps for a time that it is given.
type Computed struct{ For int }

// Handle runs the workflow.
func (w Computed) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	if err := run.SleepUntil(time.Time{}); err != nil {
		return err
	}
	return run.Sleep(time.Duration(w.For))
}

// Claiming waits for a token that it has claimed, whose value may be there.
type Claiming struct{}

// Handle runs the workflow.
func (Claiming) Handle(run *workflow.Run) error {
	claim := run.Inbox[bool]
	inbox := claim(Approved)
	_ = inbox
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	_, err := run.WaitFor(Approved)
	return err
}

// Afterwards defers a send once its last sleep is over.
type Afterwards struct{}

// Handle runs the workflow.
func (Afterwards) Handle(run *workflow.Run) error {
	if err := run.Sleep(day); err != nil {
		return err
	}
	defer mail.Send(run, welcome())
	return nil
}

// Retried sends in a step that is tried again.
type Retried struct{}

// Handle runs the workflow.
func (Retried) Handle(run *workflow.Run) error {
	if err := run.Do("send", send, workflow.Tries(3)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Ending returns what its sleep does.
type Ending struct{}

// Handle runs the workflow.
func (Ending) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil { // want `mail.Send runs again when the run goes on after run.Sleep`
		return err
	}
	return run.Sleep(day)
}

// Aliased sleeps through another variable of the run.
type Aliased struct{}

// Handle runs the workflow.
func (Aliased) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	same := run
	return same.Sleep(day)
}

func limits() (workflow.Token[bool], time.Duration) { return Approved, day }

// Spread gives a wait its arguments from one call.
type Spread struct{}

// Handle runs the workflow.
func (Spread) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	_, _, err := run.WaitWithin(limits())
	return err
}

func mark(ctx context.Context) error {
	_, err := db.Table("stats").Where("id", "=", 1).Update(ctx, db.Values{"marked": true})

	return err
}

// Marked counts only a row that no step has marked yet, so that the advance after
// the sleep finds none.
type Marked struct{}

// Handle runs the workflow.
func (Marked) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Where("id", "=", 1).WhereEq("marked", false).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Unmarked does the same with the builder of a model.
type Unmarked struct{}

// Handle runs the workflow.
func (Unmarked) Handle(run *workflow.Run) error {
	if _, err := model.Query[Stat]().WhereEq("id", 1).WhereEq("marked", false).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Versioned counts the row of a version that a step then changes.
type Versioned struct{ Version bool }

// Handle runs the workflow.
func (w Versioned) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Where("id", "=", 1).WhereEq("marked", w.Version).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// NamedRow counts the row that a value of the run names, which nothing here marks.
type NamedRow struct{ Key bool }

// Handle runs the workflow.
func (w NamedRow) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEq("marked", w.Key).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Tabled counts in a table that it is given.
type Tabled struct{ Table string }

// Handle runs the workflow.
func (w Tabled) Handle(run *workflow.Run) error {
	if _, err := db.Table(w.Table).WhereEq("id", 1).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Related counts a row that has another, which may go.
type Related struct{}

// Handle runs the workflow.
func (Related) Handle(run *workflow.Run) error {
	if _, err := model.Query[Stat]().WhereEq("id", 1).Has("Others").Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Saved marks the row with model.Save.
type Saved struct{ Marked bool }

// Handle runs the workflow.
func (w Saved) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEq("marked", w.Marked).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", func(ctx context.Context) error {
		stat, err := model.Find[Stat](ctx, 1)
		if err != nil {
			return err
		}
		stat.Marked = true

		return model.Save(ctx, &stat)
	}); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Raw marks the row with SQL.
type Raw struct{ Marked bool }

// Handle runs the workflow.
func (w Raw) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEq("marked", w.Marked).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update stats set marked = true where id = 1")

		return err
	}); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Indexed marks the row with a value that it sets in the map.
type Indexed struct{ Marked bool }

// Handle runs the workflow.
func (w Indexed) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEq("marked", w.Marked).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", func(ctx context.Context) error {
		values := db.Values{}
		values["marked"] = true
		_, err := db.Table("stats").WhereEq("id", 1).Update(ctx, values)

		return err
	}); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Bumped marks the row with a number.
type Bumped struct{ Marked bool }

// Handle runs the workflow.
func (w Bumped) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEq("marked", w.Marked).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", func(ctx context.Context) error {
		_, err := db.Table("stats").WhereEq("id", 1).Increment(ctx, "marked", 1)

		return err
	}); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Won counts a row that has no winner yet.
type Won struct{}

// Handle runs the workflow.
func (Won) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEq("winner_id", nil).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update stats set winner_id = 1 where id = 1")

		return err
	}); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Renamed counts the row of an owner, which a step then gives to another.
type Renamed struct{ From int64 }

// Handle runs the workflow.
func (w Renamed) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEq("owner_id", w.From).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update stats set owner_id = 2 where id = 1")

		return err
	}); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Certain counts under a condition that is always there.
type Certain struct{ Marked bool }

// Handle runs the workflow.
func (w Certain) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereEqIf(true, "marked", w.Marked).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update stats set marked = true where id = 1")

		return err
	}); err != nil {
		return err
	}

	return run.Sleep(day)
}
