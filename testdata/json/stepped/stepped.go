// Package stepped holds the cases of what go.laravel.com/workflow stores of a run: the
// workflow, the results of its steps, its output, and what it is resumed with.
package stepped

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"go.laravel.com/workflow"
)

// ErrLost is what a workflow returns that runs without a field that the start set.
var ErrLost = errors.New("the workflow runs without its field")

// A Sender sends a text.
type Sender interface{ Send(text string) error }

// A Mail is one that encodes.
type Mail struct{ From string }

// Send sends nothing.
func (Mail) Send(string) error { return nil }

// A Client has nothing to encode.
type Client struct{ host string }

// Send sends nothing.
func (Client) Send(string) error { return nil }

// A Level encodes itself as text, and has no method to decode itself.
type Level int

// MarshalText writes the number.
func (l Level) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(int(l))), nil }

// A Receipt is a result.
type Receipt struct {
	ID   int64
	Took time.Duration
}

// An Order is one that encodes.
type Order struct {
	ID int64
	At time.Time
}

// A Trial waits for a while.
type Trial struct {
	UserID int64
	Grace  time.Duration
}

// Handle runs the workflow.
func (Trial) Handle(*workflow.Run) error { return nil }

// A Ledger is a model.
type Ledger struct {
	ID   int64
	Kept time.Duration
}

// An Import has a model, which a workflow stores as it is, as a job doesn't.
type Import struct {
	Ledger Ledger `queue:"model"`
}

// Handle runs the workflow.
func (Import) Handle(*workflow.Run) error { return nil }

// An Approve has a sender.
type Approve struct {
	ID     int64
	Sender Sender
}

// Handle runs the workflow.
func (Approve) Handle(*workflow.Run) error { return nil }

// A Rank has a level.
type Rank struct{ Level Level }

// Handle runs the workflow.
func (Rank) Handle(*workflow.Run) error { return nil }

// A Renew has a key that isn't stored.
type Renew struct {
	ID  int64
	key string
}

// Handle runs the workflow.
func (r Renew) Handle(*workflow.Run) error {
	if r.key == "" {
		return ErrLost
	}

	return nil
}

// A Case starts or resumes a workflow.
type Case struct {
	Workflow any
	// Run starts the workflow, or resumes the run that waits for a value.
	Run func(ctx context.Context) error
}

// Starts are the cases of the functions that start a workflow. One with a want fails,
// in the call or in the run, or returns ErrLost.
var Starts = []Case{
	{Trial{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Trial{UserID: 1}) // want `every start of stepped\.Trial fails, since encoding/json/v2 can't encode its field Grace of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{&Trial{}, func(ctx context.Context) error {
		_, err := workflow.StartOnce(ctx, "trials.1", &Trial{}) // want `every start of \*stepped\.Trial fails, since encoding/json/v2 can't encode its field Grace of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{Trial{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("slow").Start(ctx, Trial{}) // want `every start of stepped\.Trial fails, since encoding/json/v2 can't encode its field Grace of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{Import{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Import{Ledger: Ledger{ID: 1}}) // want `every start of stepped\.Import fails, since encoding/json/v2 can't encode its field Ledger\.Kept of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{Approve{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Approve{Sender: Client{}}) // want `this start of stepped\.Approve fails, since encoding/json/v2 can't encode its field Sender of type stepped\.Client \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{Approve{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Approve{Sender: Mail{}}) // want `a run can't read stepped\.Approve back, since encoding/json/v2 can't decode its field Sender of type stepped\.Sender, an interface with methods: declare the field as stepped\.Mail, or make the value in Handle$`
		return err
	}},
	{Rank{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Rank{}) // want `a run can't read stepped\.Rank back, since encoding/json/v2 can't decode its field Level of type stepped\.Level from the text that its own method writes: give stepped\.Level an UnmarshalText method$`
		return err
	}},
	{Renew{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Renew{ID: 1, key: "a"}) // want `this start of stepped\.Renew loses a value, since encoding/json/v2 leaves out its field key of type string, which isn't exported: export the field, or set it in Handle$`
		return err
	}},

	// The framework runs these.
	{Approve{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Approve{ID: 1})
		return err
	}},
}

// A Flow is a workflow that runs one of Steps.
type Flow struct{ Case int }

// Handle runs the case.
func (f Flow) Handle(run *workflow.Run) error { return Steps[f.Case](run) }

func wait(context.Context) (time.Duration, error) { return time.Hour, nil }

func charge(context.Context) (Receipt, error) { return Receipt{ID: 1}, nil }

func text(context.Context) (strings.Builder, error) { return strings.Builder{}, nil }

func client(context.Context) (http.Client, error) { return http.Client{}, nil }

func undo(context.Context) (func(), error) { return nil, nil }

func address(context.Context) (unsafe.Pointer, error) { return nil, nil }

// These have no exported fields.
type (
	wired struct{ db *sql.DB }
	mixed struct {
		id int64
		db *sql.DB
	}
)

func service(context.Context) (wired, error) { return wired{}, nil }

func both(context.Context) (mixed, error) { return mixed{}, nil }

func stats(context.Context) (sql.DBStats, error) { return sql.DBStats{}, nil }

func rank(context.Context) (Level, error) { return 1, nil }

// Steps are what a workflow does. A run of one with a want fails.
var Steps = []func(run *workflow.Run) error{
	func(run *workflow.Run) error {
		_, err := run.Step("wait", wait) // want `every step that returns time\.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := (*workflow.Run).Step(run, "charge", charge, workflow.Tries(1)) // want `every step that returns stepped\.Receipt fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	},
	func(run *workflow.Run) error {
		task := run.Go("wait", wait) // want `every step that returns time\.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds$`
		_, err := task.Wait()

		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("rank", rank) // want `a run can't read the stepped\.Level of a step back, since encoding/json/v2 can't decode it from the text that its own method writes: give stepped\.Level an UnmarshalText method$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("load", text) // want `every step that returns strings\.Builder fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\)$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("load", client) // want `every step that returns http\.Client fails, since encoding/json/v2 can't encode its field CheckRedirect of type func\(\*http\.Request, \[\]\*http\.Request\) error$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("load", undo) // want `every step that returns func\(\) fails, since encoding/json/v2 can't encode it \(JSON has no form for a func\)$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("load", address) // want `every step that returns unsafe\.Pointer fails, since encoding/json/v2 can't encode it \(JSON has no form for an unsafe\.Pointer\)$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("load", service) // want `every step that returns stepped\.wired fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): take the field db out$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("load", both) // want `every step that returns stepped\.mixed fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): export the field id$`
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step("load", stats) // want `every step that returns sql\.DBStats fails, since encoding/json/v2 can't encode its field WaitDuration of type time\.Duration$`
		return err
	},

	// The framework runs these.
	func(run *workflow.Run) error {
		_, err := run.Step("order", func(context.Context) (Order, error) { return Order{ID: 1}, nil })
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Step[*Receipt]("receipt", func(context.Context) (*Receipt, error) { return nil, nil })
		return err
	},
	func(run *workflow.Run) error {
		return run.Do("wait", func(context.Context) error { return nil })
	},
}

// These have an output.
type (
	Timed   struct{}
	Charged struct{}
	Leveled struct{}
	Counted struct{}
)

// Handle returns a length of time.
func (Timed) Handle(*workflow.Run) (time.Duration, error) { return 0, nil } // want `every run that returns time\.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds$`

// Handle returns one in a struct.
func (*Charged) Handle(*workflow.Run) (receipt Receipt, err error) { return receipt, nil } // want `every run that returns stepped\.Receipt fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`

// Handle returns a level, which the framework never decodes.
func (Leveled) Handle(*workflow.Run) (Level, error) { return 1, nil }

// Handle returns a number.
func (Counted) Handle(*workflow.Run) (int, error) { return 1, nil }

// An Output is a workflow with an output, and its Handle method.
type Output struct{ Workflow, Handle any }

// Outputs are the cases of the outputs. A run of one with a want fails.
var Outputs = []Output{
	{Timed{}, Timed.Handle},
	{&Charged{}, (*Charged).Handle},
	{Leveled{}, Leveled.Handle},
	{Counted{}, Counted.Handle},
}

// An Ask waits for a value.
type Ask[T any] struct{}

// Handle waits.
func (Ask[T]) Handle(run *workflow.Run) error {
	_, err := run.WaitFor(workflow.Token[T]("answer"))

	return err
}

// An Answer is a value.
type Answer struct {
	Yes bool
	by  string
}

// A Vote waits for an answer.
type Vote struct{}

// Handle returns ErrLost for one without its field.
func (Vote) Handle(run *workflow.Run) error {
	answer, err := run.WaitFor(workflow.Token[Answer]("answer"))
	if err == nil && answer.by == "" {
		return ErrLost
	}

	return err
}

// A Replay keeps the result of a step each time that the run comes to it, which is
// twice, since a later step fails the first time.
type Replay struct{}

// Seen are the results.
var Seen []Answer

// Handle runs the two steps.
func (Replay) Handle(run *workflow.Run) error {
	answer, err := run.Step("answer", func(context.Context) (Answer, error) { return Answer{Yes: true, by: "a"}, nil })
	if err != nil {
		return err
	}
	Seen = append(Seen, answer)

	return run.Do("retry", func(ctx context.Context) error {
		if workflow.CurrentStep(ctx).Number == 1 {
			return errors.New("the first try fails")
		}

		return nil
	}, workflow.Backoff())
}

// Resumes are the cases of the functions that take a value for a token. The workflow is
// started first, and waits for it.
var Resumes = []Case{
	{Ask[time.Duration]{}, func(ctx context.Context) error {
		_, err := workflow.Resume(ctx, workflow.Token[time.Duration]("answer"), time.Hour) // want `every resume with time\.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{Ask[Receipt]{}, func(ctx context.Context) error {
		_, err := workflow.ResumeURL(ctx, "answer", Receipt{ID: 1}) // want `every resume with stepped\.Receipt fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{Ask[Approve]{}, func(ctx context.Context) error {
		_, err := workflow.Resume(ctx, "answer", Approve{Sender: Client{}}) // want `this resume with stepped\.Approve fails, since encoding/json/v2 can't encode its field Sender of type stepped\.Client \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{Ask[*Approve]{}, func(ctx context.Context) error {
		_, err := workflow.Resume(ctx, "answer", &Approve{Sender: Mail{}}) // want `a run can't read the \*stepped\.Approve of a resume back, since encoding/json/v2 can't decode its field Sender of type stepped\.Sender, an interface with methods: declare the field as stepped\.Mail, or make the value in the workflow$`
		return err
	}},
	{Ask[Level]{}, func(ctx context.Context) error {
		_, err := workflow.Resume(ctx, "answer", Level(1)) // want `a run can't read the stepped\.Level of a resume back, since encoding/json/v2 can't decode it from the text that its own method writes: give stepped\.Level an UnmarshalText method$`
		return err
	}},
	{Vote{}, func(ctx context.Context) error {
		_, err := workflow.Resume(ctx, "answer", Answer{Yes: true, by: "a"}) // want `this resume with stepped\.Answer loses a value, since encoding/json/v2 leaves out its field by of type string, which isn't exported: export the field, or set it in the workflow$`
		return err
	}},

	// The framework runs these.
	{Ask[bool]{}, func(ctx context.Context) error {
		_, err := workflow.Resume(ctx, "answer", true)
		return err
	}},
	{Ask[Approve]{}, func(ctx context.Context) error {
		_, err := workflow.Resume(ctx, "answer", Approve{ID: 1})
		return err
	}},
}
