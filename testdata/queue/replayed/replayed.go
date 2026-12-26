// Package replayed holds the cases of the mail and the texts of a workflow that are sent
// again when the run goes on.
package replayed

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/sms"
	"go.laravel.com/workflow"
)

// A Stat is a row that a step marks.
type Stat struct {
	ID     int64
	Count  int64
	Marked bool
}

func welcome() mail.Message { return digest(1) }

// digest is mail to n recipients.
func digest(n int64) mail.Message {
	message := mail.Message{From: mail.Address{Email: "a@example.com"}, Subject: "Hi", Text: "Hi"}
	for range n {
		message.To = append(message.To, mail.Address{Email: "b@example.com"})
	}
	return message
}

// keyed is mail with a key.
func keyed(key string) mail.Message {
	message := welcome()
	message.Headers = map[string]string{"X-Key": key}
	return message
}

func built(run *workflow.Run) mail.Message { return keyed(string(run.ID())) }

func key(run *workflow.Run) string { return string(run.ID()) }

func texter(*workflow.Run) *sms.Texter { return sms.To("+15555550123") }

func both(run *workflow.Run) (context.Context, mail.Mailable) { return run, welcome() }

func read(to *string, key string) { *to = key }

func send(ctx context.Context) error { return mail.Send(ctx, welcome()) }

func render(ctx context.Context) (mail.Email, error) {
	email, err := mail.Render(ctx, welcome())
	if err != nil {
		return mail.Email{}, err
	}
	return *email, nil
}

func load(context.Context) (User, error) { return User{Email: "b@example.com"}, nil }

func mark(ctx context.Context) error {
	_, err := db.Table("stats").Where("id", "=", 1).Update(ctx, db.Values{"marked": true})
	return err
}

func unmarked(ctx context.Context) (int64, error) {
	n, err := db.Table("stats").WhereEq("marked", false).Count(ctx)
	return int64(n), err
}

// found is err, but for one of no row.
func found(err error) error {
	if _, ok := errors.AsType[*db.NotFoundError](err); ok {
		return nil
	}
	return err
}

func clear(err *error) { *err = found(*err) }

var errUnsent = errors.New("unsent")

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
	return notification.Messages{Mail: welcome()}, nil
}

// Approved is the token that a case waits on.
const Approved = workflow.Token[bool]("approved")

const day = 24 * time.Hour

// Cases are the workflows with a want. Each sends every message twice or more.
var Cases = []any{
	Welcome{},
	Assigned{},
	Queued{},
	Texted{},
	Texting{},
	Between{},
	Twice{},
	Marking{},
	Found{},
}

// Right send each message once at most.
var Right = []any{
	Stepped{},
	Retried{},
	Last{},
	Trailing{},
	Awake{},
	Instant{},
	Ended{},
	Finished{},
	Ignored{},
	Emptied{},
	Cleared{},
	Asked{},
	Digested{},
	Dropped{},
	Undone{},
	Within{},
	Swallowed{},
}

// Unsure may send twice, which isn't reported.
var Unsure = []any{
	Addressed{},
	Rendered{},
	Notified{},
	Counted{},
	Deferring{},
	Waiting{},
	Until{},
	Keyed{},
	Named{},
	Declared{},
	Handed{},
	Renamed{},
	Ranged{},
	Pointed{},
	Read{},
	Loaded{},
	Built{},
	Handing{},
	Computed{},
	Leaving{},
	Handling{},
	Mapped{},
	Else{},
	Later{},
	Another{},
	Again{},
	Kept{},
	Nothing{},
	Tidying{},
	Going{},
	Looping{},
	Elsewhere{},
	Aliased{},
	Borrowed{},
	Spread{},
	Valued{},
	Numbered{},
	Called{},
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

// Assigned keeps the error, and drops that of the sleep.
type Assigned struct{}

// Handle runs the workflow.
func (Assigned) Handle(run *workflow.Run) error {
	err := mail.Send(run, welcome()) // want `mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
	if err != nil {
		return err
	}
	_ = run.Sleep(day)
	return nil
}

// Queued queues mail, and says more of an error.
type Queued struct{}

// Handle runs the workflow.
func (Queued) Handle(run *workflow.Run) error {
	if err := mail.Queue(run, welcome()); err != nil { // want `mail.Queue runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		count := 1
		return fmt.Errorf("queueing %d: %w", count, err)
	}
	return run.Sleep(day)
}

// Texted sends a text.
type Texted struct{}

// Handle runs the workflow.
func (Texted) Handle(run *workflow.Run) error {
	if err := sms.To("+15555550123").Send(run, "Hi"); err != nil { // want `sms.Texter.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	return run.Sleep(day)
}

// Texting queues one, with a delay.
type Texting struct{}

// Handle runs the workflow.
func (Texting) Handle(run *workflow.Run) error {
	if err := sms.To("+15555550123").Delay(time.Minute).Queue(run, "Hi"); err != nil { // want `sms.Texter.Queue runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	return run.Sleep(day)
}

// Between sends after a sleep and before another, beside a step.
type Between struct{}

// Handle runs the workflow.
func (Between) Handle(run *workflow.Run) error {
	if err := run.Sleep(day); err != nil {
		return err
	}
	if err := mail.Send(run, welcome()); err != nil { // want `mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}
	return run.Sleep(day, workflow.Named("again"))
}

// Twice sends two messages, and each is sent again.
type Twice struct{}

// Handle runs the workflow.
func (Twice) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil { // want `mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	if err := mail.Queue(run, welcome()); err != nil { // want `mail.Queue runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	return run.Sleep(day)
}

// Marking writes to such a user, and a step comes before the sleep.
type Marking struct{}

// Handle runs the workflow.
func (Marking) Handle(run *workflow.Run) error {
	stat, err := model.Find[Stat](run, 1)
	if err != nil {
		return err
	}
	if err := mail.Send(run, digest(stat.ID)); err != nil { // want `mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Found writes to a user that a query finds.
type Found struct{}

// Handle runs the workflow.
func (Found) Handle(run *workflow.Run) error {
	stat, err := model.Find[Stat](run, 1)
	if err != nil {
		return err
	}
	if err := mail.Send(run, digest(stat.ID)); err != nil { // want `mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step$`
		return err
	}
	return run.Sleep(day)
}

// Stepped sends in a step.
type Stepped struct{}

// Handle runs the workflow.
func (Stepped) Handle(run *workflow.Run) error {
	if err := run.Do("send", send); err != nil {
		return err
	}
	return run.Sleep(day)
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
	return run.Do("mark", mark)
}

// Instant sleeps for no time.
type Instant struct{}

// Handle runs the workflow.
func (Instant) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return run.Sleep(0)
}

// Ended sleeps until a time that is over.
type Ended struct{}

// Handle runs the workflow.
func (Ended) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return run.SleepUntil(time.Time{})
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

// Emptied ends then too, by an error that it sets to nil.
type Emptied struct{}

// Handle runs the workflow.
func (Emptied) Handle(run *workflow.Run) error {
	_, err := model.Query[Stat]().WhereEq("marked", false).First(run)
	if err != nil {
		err = found(err)
		return err
	}
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Cleared does the same through a pointer.
type Cleared struct{}

// Handle runs the workflow.
func (Cleared) Handle(run *workflow.Run) error {
	_, err := model.Query[Stat]().WhereEq("marked", false).First(run)
	if err != nil {
		clear(&err)
		return err
	}
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Asked sends only what a step has not yet.
type Asked struct{}

// Handle runs the workflow.
func (Asked) Handle(run *workflow.Run) error {
	first := false
	if err := run.Do("first", func(context.Context) error { first = true; return nil }); err != nil {
		return err
	}
	if first {
		if err := mail.Send(run, welcome()); err != nil {
			return err
		}
	}
	return run.Sleep(day)
}

// Digested logs a digest that has no recipient the second time.
type Digested struct{}

// Handle runs the workflow.
func (Digested) Handle(run *workflow.Run) error {
	n, err := unmarked(run)
	if err != nil {
		return err
	}
	if err := mail.Send(run, digest(n)); err != nil {
		slog.WarnContext(run, "no digest", "error", err)
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Dropped drops the error of such a digest.
type Dropped struct{}

// Handle runs the workflow.
func (Dropped) Handle(run *workflow.Run) error {
	n, err := unmarked(run)
	if err != nil {
		return err
	}
	_ = mail.Send(run, digest(n))
	if err := run.Do("mark", mark); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Undone queues mail in a transaction that the sleep rolls back.
type Undone struct{}

// Handle runs the workflow.
func (Undone) Handle(run *workflow.Run) error {
	tx, err := db.From(run).Begin(run)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(run))
	if err := mail.Queue(tx.Context(run), welcome()); err != nil {
		return err
	}
	if err := run.Sleep(day); err != nil {
		return err
	}
	return tx.Commit(run)
}

// Within does the same with the context of the run.
type Within struct{}

// Handle runs the workflow.
func (Within) Handle(run *workflow.Run) error {
	tx, err := db.From(run).Begin(run)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(run))
	run.Context = tx.Context(run.Context)
	if err := mail.Queue(run, welcome()); err != nil {
		return err
	}
	if err := run.Sleep(day); err != nil {
		return err
	}
	return tx.Commit(run)
}

// Addressed sends with a Mailer.
type Addressed struct{}

// Handle runs the workflow.
func (Addressed) Handle(run *workflow.Run) error {
	if err := mail.To(mail.Addr("c@example.com")).Send(run, welcome()); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Rendered sends an email whose ID, the key by which a provider knows it, a step has made.
type Rendered struct{}

// Handle runs the workflow.
func (Rendered) Handle(run *workflow.Run) error {
	email, err := run.Step("render", render)
	if err != nil {
		return err
	}
	if err := mail.Use("count").SendEmail(run, &email); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Notified sends a notification.
type Notified struct{}

// Handle runs the workflow.
func (Notified) Handle(run *workflow.Run) error {
	if err := notification.Send(run, Hello{}, &User{}); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Counted adds to a counter.
type Counted struct{}

// Handle runs the workflow.
func (Counted) Handle(run *workflow.Run) error {
	if err := model.Increment(run, &Stat{ID: 1}, "count", 1); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Deferring defers a send.
type Deferring struct{}

// Handle runs the workflow.
func (Deferring) Handle(run *workflow.Run) error {
	defer mail.Send(run, welcome())
	return run.Sleep(day)
}

// Waiting waits for a token, whose value may be there.
type Waiting struct{}

// Handle runs the workflow.
func (Waiting) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	_, err := run.WaitFor(Approved)
	return err
}

// Until sleeps until a time.
type Until struct{}

// Handle runs the workflow.
func (Until) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return run.SleepUntil(run.StartedAt().Add(day))
}

// Keyed gives the mail the ID of the run, by which a transport may know it.
type Keyed struct{}

// Handle runs the workflow.
func (Keyed) Handle(run *workflow.Run) error {
	if err := mail.Send(run, keyed(string(run.ID()))); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Named keeps that ID in a variable, and in a field of another.
type Named struct{}

// Handle runs the workflow.
func (Named) Handle(run *workflow.Run) error {
	id := string(run.ID())
	var keys struct{ Values [1]string }
	keys.Values[0] = id
	if err := mail.Send(run, keyed(keys.Values[0])); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Declared declares such a variable.
type Declared struct{}

// Handle runs the workflow.
func (Declared) Handle(run *workflow.Run) error {
	var id = string(run.ID())
	if err := mail.Send(run, keyed(id)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Handed gets that ID from a function that is given the run.
type Handed struct{}

// Handle runs the workflow.
func (Handed) Handle(run *workflow.Run) error {
	id := key(run)
	if err := mail.Send(run, keyed(id)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Renamed asks another variable for it.
type Renamed struct{}

// Handle runs the workflow.
func (Renamed) Handle(run *workflow.Run) error {
	same := run
	id := string(same.ID())
	if err := mail.Send(run, keyed(id)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Ranged takes it from a loop.
type Ranged struct{}

// Handle runs the workflow.
func (Ranged) Handle(run *workflow.Run) error {
	key := ""
	for _, key = range []string{string(run.ID())} {
	}
	if err := mail.Send(run, keyed(key)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Pointed sets it through a pointer.
type Pointed struct{}

// Handle runs the workflow.
func (Pointed) Handle(run *workflow.Run) error {
	key := new(string)
	*key = string(run.ID())
	if err := mail.Send(run, keyed(*key)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Read reads it into a variable.
type Read struct{}

// Handle runs the workflow.
func (Read) Handle(run *workflow.Run) error {
	var key string
	read(&key, string(run.ID()))
	if err := mail.Send(run, keyed(key)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Loaded sends what a step gives.
type Loaded struct{}

// Handle runs the workflow.
func (Loaded) Handle(run *workflow.Run) error {
	user, err := run.Step("load", load)
	if err != nil {
		return err
	}
	if err := mail.Send(run, keyed(user.Email)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Built builds its mail from the run.
type Built struct{}

// Handle runs the workflow.
func (Built) Handle(run *workflow.Run) error {
	if err := mail.Send(run, built(run)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Handing gives the run to the function that makes the texter.
type Handing struct{}

// Handle runs the workflow.
func (Handing) Handle(run *workflow.Run) error {
	if err := texter(run).Send(run, "Hi"); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Computed sleeps for a time that it is given.
type Computed struct{ For time.Duration }

// Handle runs the workflow.
func (w Computed) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return run.Sleep(w.For)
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

// Mapped returns an error of its own.
type Mapped struct{}

// Handle runs the workflow.
func (Mapped) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return errUnsent
	}
	return run.Sleep(day)
}

// Else does something else without an error.
type Else struct{}

// Handle runs the workflow.
func (Else) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	} else {
		slog.InfoContext(run, "sent")
	}
	return run.Sleep(day)
}

// Later checks the error later.
type Later struct{}

// Handle runs the workflow.
func (Later) Handle(run *workflow.Run) error {
	err := mail.Send(run, welcome())
	slog.InfoContext(run, "sent")
	if err != nil {
		return err
	}
	return run.Sleep(day)
}

// Another checks another error.
type Another struct{}

// Handle runs the workflow.
func (Another) Handle(run *workflow.Run) error {
	stat, failed := model.Find[Stat](run, 1)
	err := mail.Send(run, digest(stat.ID))
	if failed != nil {
		return failed
	}
	_ = err
	return run.Sleep(day)
}

// Again checks what a second call gives.
type Again struct{}

// Handle runs the workflow.
func (Again) Handle(run *workflow.Run) error {
	err := mail.Send(run, welcome())
	if err := cmp.Or(err, found(err)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Kept keeps the error in a field, and asks for it there.
type Kept struct{}

// Handle runs the workflow.
func (Kept) Handle(run *workflow.Run) error {
	var kept struct{ err error }
	kept.err = mail.Send(run, welcome())
	if kept.err != nil {
		return kept.err
	}
	return run.Sleep(day)
}

// Nothing checks an error and does nothing.
type Nothing struct{}

// Handle runs the workflow.
func (Nothing) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
	}
	return run.Sleep(day)
}

// Tidying has a function where it returns the error.
type Tidying struct{}

// Handle runs the workflow.
func (Tidying) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		defer func() { return }()
		return err
	}
	return run.Sleep(day)
}

// Going goes to its end with a goto.
type Going struct{}

// Handle runs the workflow.
func (Going) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	goto done
done:
	_ = 1
	return run.Sleep(day)
}

// Looping sends in a loop.
type Looping struct{}

// Handle runs the workflow.
func (Looping) Handle(run *workflow.Run) error {
	for range 2 {
		if err := mail.Send(run, welcome()); err != nil {
			return err
		}
	}
	return run.Sleep(day)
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

// Borrowed makes another run sleep.
type Borrowed struct{ Other *workflow.Run }

// Handle runs the workflow.
func (w Borrowed) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return w.Other.Sleep(day)
}

// Spread gives the send its arguments from one call.
type Spread struct{}

// Handle runs the workflow.
func (Spread) Handle(run *workflow.Run) error {
	if err := mail.Send(both(run)); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Valued calls the send and the sleep through variables.
type Valued struct{}

// Handle runs the workflow.
func (Valued) Handle(run *workflow.Run) error {
	mailing, sleep := mail.Send, run.Sleep
	if err := mailing(run, welcome()); err != nil {
		return err
	}
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return sleep(day)
}

// Swallowed names its result, and a deferred function leaves the error of a digest out.
type Swallowed struct{}

// Handle runs the workflow.
func (Swallowed) Handle(run *workflow.Run) (err error) {
	defer func() {
		if err != nil {
			err = nil
		}
	}()
	n, err := unmarked(run)
	if err != nil {
		return err
	}
	if err := mail.Send(run, digest(n)); err != nil {
		return err
	}
	if err := run.Do("mark", mark); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Numbered gives a number too, which its return names first.
type Numbered struct{}

// Handle runs the workflow.
func (Numbered) Handle(run *workflow.Run) (int, error) {
	if err := mail.Send(run, welcome()); err != nil {
		return 0, err
	}
	return 1, run.Sleep(day)
}

// Called is what Calling runs.
type Called struct{}

// Handle runs the workflow.
func (Called) Handle(run *workflow.Run) error {
	if err := mail.Send(run, welcome()); err != nil {
		return err
	}
	return run.Sleep(day)
}

// Calling runs the Handle of another workflow.
func Calling(run *workflow.Run) error { return Called{}.Handle(run) }
