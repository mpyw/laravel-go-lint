package encode

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// A Lost has no Handle method, so the queue never encodes it. The analyzer of jobs
// reports it.
type Lost struct{ Wait time.Duration }

// A Pointed has none when it is a value.
type Pointed struct{ Wait time.Duration }

// Handle runs the job.
func (*Pointed) Handle(context.Context) error { return nil }

// These have fields tagged queue, and stop the boot.
type (
	Misnamed struct {
		Account Account `queue:"models"`
		Wait    time.Duration
	}
	Closed struct {
		account Account `queue:"model"`
		Wait    time.Duration
	}
	Inherited struct {
		Account `queue:"model"`
		Wait    time.Duration
	}
	Beside struct {
		Base
		Account Account `queue:"model"`
	}
)

// Handle runs the job.
func (Misnamed) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Closed) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Inherited) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Beside) Handle(context.Context) error { return nil }

// A Ledger is a model that can't be encoded.
type Ledger struct {
	ID   int64
	Kept time.Duration
}

// A Stored has one, of which the queue stores the key. It leaves the unexported field
// out, tag and all.
type Stored struct {
	Ledger Ledger `queue:"model"`
	token  string `json:"token"`
}

// Handle runs the job.
func (Stored) Handle(context.Context) error { return nil }

// A Paid is an event.
type Paid struct{ Order int64 }

func pointer(Paid) *Remind { return nil }

func generic[T any](ctx context.Context, value T) {
	type local struct {
		Remind
		Value T
	}
	_, _ = queue.Dispatch(ctx, Box[T]{Value: value})
	_, _ = queue.Dispatch(ctx, local{})
}

// Unsure are calls that may give the queue what it can encode, that fail for another
// reason first, or that have a report of another analyzer.
func Unsure(ctx context.Context, job any, reminds chan *Remind) []laravel.Listener {
	// A nil job is null, and runs.
	var remind *Remind
	_, _ = queue.Dispatch(ctx, remind)
	_, _ = queue.Dispatch(ctx, <-reminds)
	_, _ = queue.Bulk(ctx, []*Remind{{UserID: 1}})

	_, _ = queue.Dispatch(ctx, job)
	_, _ = queue.Dispatch(ctx, any(Remind{}))
	_, _ = queue.Dispatch(ctx, Lost{})
	_, _ = queue.Dispatch(ctx, Pointed{})
	_, _ = queue.Dispatch(ctx, Misnamed{})
	_, _ = queue.Dispatch(ctx, Closed{})
	_, _ = queue.Dispatch(ctx, Inherited{})
	_, _ = queue.Dispatch(ctx, Beside{})
	_, _ = queue.Dispatch(ctx, Stored{Ledger: Ledger{ID: 1}})

	// A job isn't a callback, and neither is a slice of them.
	_ = queue.NewBatch(Send{}).Then(Remind{}, []Report{{}})
	generic(ctx, time.Second)

	return []laravel.Listener{laravel.ListenQueued(pointer)}
}

// Options lists jobs, which encodes none.
func Options() laravel.Options { return laravel.Options{Jobs: []any{Remind{}, Report{}}} }
