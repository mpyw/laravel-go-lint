// Package replayed holds the cases of the messages and the counters of a workflow that
// run again when the run goes on.
package replayed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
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
	Listed{},
	Owned{Row: Row{ID: 1}},
	&Pointed{Row: Row{ID: 1}},
	Notified{},
	Notifying{},
	Everyone{Users: []*User{{}}},
	Adding{By: 1},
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
	Found{},
	Newest{},
	Compared{},
	Chosen{},
	Chained{},
	Gathered{},
	Refilled{},
	Replaced{},
	&Loaded{},
	Greeted{},
	Welcomed{},
	Emptied{},
	Amounted{},
	Totaled{},
	Zeroed{},
	Deleted{ID: 2},
	Undone{},
	Identified{},
	Digesting{},
	Finished{},
	Ignored{},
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
	Grouped{},
	Whole{},
	Keyed{},
	Numbered{},
	Borrowed{},
	Embedding{},
	Passed{},
	Ranged{},
	Stepping{},
	Handing{},
	Joined{},
	Finding{ID: 1},
	Separate{},
	Counted{},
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

// Grouped asks for rows in a group, and for those that another query finds.
type Grouped struct{}

// Handle runs the workflow.
func (Grouped) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("id", 1) }).WhereExists(db.Table("stats").Select("id")).WhereIn("id", []int64{1}).Increment[int](run, "count", 1); err != nil {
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

// Listed counts the rows of a list.
type Listed struct{}

// Handle runs the workflow.
func (Listed) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereIn("stats.id", []int64{1, 2}).WhereEq("id", 1).Increment(run, "count", 1); err != nil { // want `Increment runs again when the run goes on after run.Sleep`
		return err
	}

	return run.Sleep(day)
}

// Owned counts the row that the workflow names.
type Owned struct{ Row Row }

// Handle runs the workflow.
func (w Owned) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Where("id", "=", int64(w.Row.ID)).WhereEq("id", w.Row.ID).Increment(run, "count", 1); err != nil { // want `Increment runs again when the run goes on after run.Sleep`
		return err
	}

	return run.Sleep(day)
}

// Pointed does the same through a pointer, and reads the rest of the workflow.
type Pointed struct{ Row Row }

// Handle runs the workflow.
func (w *Pointed) Handle(run *workflow.Run) error {
	row := w.Row
	row.ID = 5
	_ = w.Row.Double()
	if _, err := model.Query[Stat]().WhereEq("id", w.Row.ID).Increment(run, "count", 1); err != nil { // want `Increment runs again when the run goes on after run.Sleep`
		return err
	}

	return run.Sleep(day)
}

// Notified tells one user.
type Notified struct{}

// Handle runs the workflow.
func (Notified) Handle(run *workflow.Run) error {
	if err := notification.Send(run, Hello{}, &User{Email: "b@example.com"}); err != nil { // want `notification.Send runs again when the run goes on after run.Sleep`
		return err
	}

	return run.Sleep(day)
}

// Notifying tells the users of a list.
type Notifying struct{}

// Handle runs the workflow.
func (Notifying) Handle(run *workflow.Run) error {
	if err := notification.SendAll(run, Hello{}, []User{{Email: "b@example.com"}}); err != nil { // want `notification.SendAll runs again when the run goes on after run.Sleep`
		return err
	}

	return run.Sleep(day)
}

// Everyone tells the users that the workflow holds.
type Everyone struct{ Users []*User }

// Handle runs the workflow.
func (w Everyone) Handle(run *workflow.Run) error {
	if err := notification.Queue(run, Hello{}, w.Users...); err != nil { // want `notification.Queue runs again when the run goes on after run.Sleep`
		return err
	}

	return run.Sleep(day)
}

// Found counts the rows that have no mark yet, which a query finds.
type Found struct{}

// Handle runs the workflow.
func (Found) Handle(run *workflow.Run) error {
	ids, err := db.Table("stats").WhereEq("marked", false).Pluck[int64](run, "id")
	if err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereIn("id", ids).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Newest counts one such row.
type Newest struct{}

// Handle runs the workflow.
func (Newest) Handle(run *workflow.Run) error {
	id, err := db.Table("stats").WhereEq("marked", false).Max[int64](run, "id")
	if err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq("id", id).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Compared compares the ID with the mark.
type Compared struct{}

// Handle runs the workflow.
func (Compared) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereColumn("id", ">", "marked").Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Chosen asks for the rows in the condition.
type Chosen struct{}

// Handle runs the workflow.
func (Chosen) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereIn("id", db.Table("stats").Select("id").WhereEq("marked", false)).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Chained asks for the mark in a group.
type Chained struct{}

// Handle runs the workflow.
func (Chained) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).WhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("marked", false) }).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Gathered builds the list of IDs from those that it found.
type Gathered struct{}

// Handle runs the workflow.
func (Gathered) Handle(run *workflow.Run) error {
	id, err := db.Table("stats").WhereEq("marked", false).Max[int64](run, "id")
	if err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereIn("id", []int64{id}).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Refilled keeps the ID that it found in the workflow.
type Refilled struct{ ID int64 }

// Handle runs the workflow.
func (w Refilled) Handle(run *workflow.Run) error {
	id, err := db.Table("stats").WhereEq("marked", false).Max[int64](run, "id")
	if err != nil {
		return err
	}
	w.ID = id
	if _, err := db.Table("stats").WhereEq("id", w.ID).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Replaced reads the ID into the workflow.
type Replaced struct{ Row Row }

// Handle runs the workflow.
func (w Replaced) Handle(run *workflow.Run) error {
	if err := w.Row.load(run); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq("id", w.Row.ID).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Loaded does the same through a pointer to the workflow.
type Loaded struct{ Row Row }

// Handle runs the workflow.
func (w *Loaded) Handle(run *workflow.Run) error {
	if err := load(run, w); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq("id", w.Row.ID).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Greeted tells the users that have no mark yet.
type Greeted struct{}

// Handle runs the workflow.
func (Greeted) Handle(run *workflow.Run) error {
	users, err := db.Table("stats").Select("id").WhereEq("marked", false).Get[User](run)
	if err != nil {
		return err
	}
	if err := notification.SendAll(run, Hello{}, users); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Welcomed does the same with a list of pointers.
type Welcomed struct{}

// Handle runs the workflow.
func (Welcomed) Handle(run *workflow.Run) error {
	var users []*User
	if count, err := db.Table("stats").WhereEq("marked", false).Count(run); err == nil && count > 0 {
		users = append(users, &User{Email: "b@example.com"})
	}
	if err := notification.Send(run, Hello{}, users...); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Emptied tells no one, and counts no row.
type Emptied struct{}

// Handle runs the workflow.
func (Emptied) Handle(run *workflow.Run) error {
	if err := notification.SendAll(run, Hello{}, []User{}); err != nil {
		return err
	}
	if err := notification.Send[*User](run, Hello{}); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereIn("id", []int64{}).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Whole counts every row, and a step may delete them.
type Whole struct{}

// Handle runs the workflow.
func (Whole) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Increment(run, "count", 1); err != nil {
		return err
	}
	if _, err := model.Query[Stat]().Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Keyed writes the list with its keys.
type Keyed struct{}

// Handle runs the workflow.
func (Keyed) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereIn("id", []int64{0: 1}).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Numbered counts the IDs themselves, and compares with another operator.
type Numbered struct{ Operator string }

// Handle runs the workflow.
func (w Numbered) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).Increment(run, "id", 1); err != nil {
		return err
	}
	if _, err := db.Table("stats").Where("id", w.Operator, 1).Increment(run, "count", 1); err != nil {
		return err
	}
	if _, err := db.Table("stats").Where("id", ">", 0).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Borrowed names the row by way of a pointer.
type Borrowed struct{ Row *Row }

// Handle runs the workflow.
func (w Borrowed) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", w.Row.ID).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Embedding names it by the field of an embedded struct, or by a value that isn't a number.
type Embedding struct {
	Row
	Any any
}

// Handle runs the workflow.
func (w Embedding) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", w.ID).Increment(run, "count", 1); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq("id", w.Any).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Passed names it by a variable, by what a function gives, or not at all.
type Passed struct{ Row Row }

// Handle runs the workflow.
func (w Passed) Handle(run *workflow.Run) error {
	id := w.Row.ID
	if _, err := db.Table("stats").WhereEq("id", id).Increment(run, "count", 1); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq("id", w.Row.Double()).Increment(run, "count", 1); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq(byID()).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Ranged takes the ID from a loop.
type Ranged struct {
	IDs []int64
	Row Row
}

// Handle runs the workflow.
func (w Ranged) Handle(run *workflow.Run) error {
	for _, w.Row.ID = range w.IDs {
		break
	}
	if _, err := db.Table("stats").WhereEq("id", w.Row.ID).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Stepping goes on to the next row.
type Stepping struct {
	IDs [2]int64
	ID  int64
}

// Handle runs the workflow.
func (w Stepping) Handle(run *workflow.Run) error {
	w.IDs[0]++
	if _, err := db.Table("stats").WhereEq("id", w.ID).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Handing gives the address of the workflow away, or takes the users from one call.
type Handing struct{ ID int64 }

// Handle runs the workflow.
func (w Handing) Handle(run *workflow.Run) error {
	next := &(*(&w)).ID
	*next = 2
	if _, err := db.Table("stats").WhereEq("id", w.ID).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := notification.SendAll(told()); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Joined joins another table.
type Joined struct{}

// Handle runs the workflow.
func (Joined) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").Join("others", "others.id", "=", "stats.id").WhereEq("id", 1).Increment(run, "count", 1); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Adding counts by a number of the workflow, and says more of an error.
type Adding struct{ By int64 }

// Handle runs the workflow.
func (w Adding) Handle(run *workflow.Run) error {
	_, err := db.Table("stats").WhereEq("id", 1).Increment(run, "count", w.By) // want `Increment runs again when the run goes on after run.Sleep`
	if err != nil {
		return fmt.Errorf("adding: %w", err)
	}

	return run.Sleep(day)
}

// Amounted adds what no step has counted yet.
type Amounted struct{}

// Handle runs the workflow.
func (Amounted) Handle(run *workflow.Run) error {
	n, err := db.Table("stats").WhereEq("marked", false).Count(run)
	if err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq("id", 1).Increment(run, "count", int64(n)); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Totaled does the same with a model.
type Totaled struct{}

// Handle runs the workflow.
func (Totaled) Handle(run *workflow.Run) error {
	n, err := db.Table("stats").WhereEq("marked", false).Count(run)
	if err != nil {
		return err
	}
	if err := model.Increment(run, &Stat{ID: 1}, "count", int64(n)); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Zeroed adds nothing, and tells no one.
type Zeroed struct{}

// Handle runs the workflow.
func (Zeroed) Handle(run *workflow.Run) error {
	if _, err := db.Table("stats").WhereEq("id", 1).Increment(run, "count", 0); err != nil {
		return err
	}
	defer notification.Send(run, Hello{}, []*User{}...)

	return run.Sleep(day)
}

// Deleted counts a row for the last time, and then deletes it.
type Deleted struct{ ID int64 }

// Handle runs the workflow.
func (w Deleted) Handle(run *workflow.Run) error {
	if err := run.Do("open", open); err != nil {
		return err
	}
	if _, err := db.Table("stats").WhereEq("id", w.ID).Increment(run, "count", 1); err != nil {
		return err
	}
	if err := run.Do("close", closed); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Undone counts at the end of an advance, and the next deletes the row before that.
type Undone struct{}

// Handle runs the workflow.
func (Undone) Handle(run *workflow.Run) error {
	if err := run.Do("open", open); err != nil {
		return err
	}
	defer model.Increment(run, &Stat{ID: 2}, "count", 1)
	if err := run.Sleep(day); err != nil {
		return err
	}

	return run.Do("close", closed)
}

// Identified counts the row that has no mark yet, as a model.
type Identified struct{}

// Handle runs the workflow.
func (Identified) Handle(run *workflow.Run) error {
	id, err := db.Table("stats").WhereEq("marked", false).Max[int64](run, "id")
	if err != nil {
		return err
	}
	_ = model.Increment(run, &Stat{ID: id}, "count", 1)
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Digesting tells how many have no mark yet, and says nothing for none.
type Digesting struct{}

// Handle runs the workflow.
func (Digesting) Handle(run *workflow.Run) error {
	n, err := db.Table("stats").WhereEq("marked", false).Count(run)
	if err != nil {
		return err
	}
	if err := notification.Send(run, Digest{Count: int(n)}, &User{Email: "b@example.com"}); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Finished ends once nothing is left without a mark.
type Finished struct{}

// Handle runs the workflow.
func (Finished) Handle(run *workflow.Run) error {
	_, err := model.Query[Stat]().WhereEq("marked", false).First(run)
	if err != nil {
		return nil
	}
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Ignored ends then too, by way of a function that leaves the error out.
type Ignored struct{}

// Handle runs the workflow.
func (Ignored) Handle(run *workflow.Run) error {
	_, err := model.Query[Stat]().WhereEq("marked", false).First(run)
	if err != nil {
		return found(err)
	}
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Finding tells a user that a query found, whose columns may decide what it is told.
type Finding struct{ ID int64 }

// Handle runs the workflow.
func (w Finding) Handle(run *workflow.Run) error {
	user, err := model.Find[User](run, w.ID)
	if err != nil {
		return err
	}
	if err := notification.Send(run, Hello{}, &user); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Separate has a step between, which might delete the row.
type Separate struct{}

// Handle runs the workflow.
func (Separate) Handle(run *workflow.Run) error {
	if err := model.Increment(run, &Stat{ID: 1}, "count", 1); err != nil {
		return err
	}
	if err := run.Do("send", send); err != nil {
		return err
	}

	return run.Sleep(day)
}

// Counted gives model.Increment its arguments from one call.
type Counted struct{}

// Handle runs the workflow.
func (Counted) Handle(run *workflow.Run) error {
	if err := model.Increment(one()); err != nil {
		return err
	}

	return run.Sleep(day)
}

func one() (context.Context, *Stat, string, int64) {
	return context.Background(), &Stat{ID: 1}, "count", 1
}

// open adds a second row, and closed adds its count to the first and deletes it.
func open(ctx context.Context) error {
	_, err := db.Exec(ctx, "insert into stats (id, count) values (2, 0)")

	return err
}

func closed(ctx context.Context) error {
	if _, err := db.Exec(ctx, "update stats set count = count + (select count from stats where id = 2) where id = 1"); err != nil {
		return err
	}
	_, err := db.Table("stats").WhereEq("id", 2).Delete(ctx)

	return err
}

// found is err, but for one of no row.
func found(err error) error {
	if _, ok := errors.AsType[*db.NotFoundError](err); ok {
		return nil
	}

	return err
}

// Digest is a notification with nothing to say of none.
type Digest struct{ Count int }

// Messages builds its mail.
func (d Digest) Messages(ctx context.Context, user *User) (notification.Messages, error) {
	if d.Count == 0 {
		return notification.Messages{}, nil
	}

	return Hello{}.Messages(ctx, user)
}

// A Row names a row of the table.
type Row struct{ ID int64 }

// Double is no ID of the workflow.
func (r Row) Double() int64 { return 2 * r.ID }

// load reads the row that has no mark yet.
func (r *Row) load(ctx context.Context) (err error) {
	r.ID, err = db.Table("stats").WhereEq("marked", false).Max[int64](ctx, "id")

	return err
}

func load(ctx context.Context, w *Loaded) error { return w.Row.load(ctx) }

func byID() (string, any) { return "id", 1 }

// A User gets a notification.
type User struct {
	ID    int64
	Email string
}

// MailAddress is where the user gets mail.
func (u *User) MailAddress() mail.Address { return mail.Address{Email: "b@example.com"} }

// Hello is a notification.
type Hello struct{}

// Messages builds its mail.
func (Hello) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Mail: mail.Message{From: mail.Address{Email: "a@example.com"}, Subject: "Hi", Text: "Hi"}}, nil
}

func told() (context.Context, notification.Notification[*User], []User) {
	return context.Background(), Hello{}, nil
}
