package restored

import (
	"context"
	"time"

	"go.laravel.com/queue"
)

// An Account is a model.
type Account struct {
	ID    int64
	Owner Sender
	Kept  time.Duration
	note  string
}

// A Welcome has a model, of which the queue stores the key.
type Welcome struct {
	Account  Account   `queue:"model"`
	Accounts []Account `queue:"model"`
	Sender   Sender
	note     string
}

// Handle runs the job.
func (Welcome) Handle(context.Context) error { return nil }

// A base is what jobs embed.
type base struct {
	Sender Sender
	key    string
}

// A Based embeds a struct, whose fields others may hide.
type Based struct {
	base
	ID     int64
	Sender int64
}

// Handle runs the job.
func (Based) Handle(context.Context) error { return nil }

// A Spaced has a tag that encoding/json/v2 refuses.
type Spaced struct {
	ID     int64 `json:"id, omitempty"`
	Sender Sender
	key    string
}

// Handle runs the job.
func (Spaced) Handle(context.Context) error { return nil }

// A Decoded decodes itself.
type Decoded struct {
	Sender Sender
	key    string
}

// Handle runs the job.
func (Decoded) Handle(context.Context) error { return nil }

// UnmarshalJSON reads the job.
func (*Decoded) UnmarshalJSON([]byte) error { return nil }

// An Encoded encodes itself.
type Encoded struct {
	Sender Sender
	key    string
}

// Handle runs the job.
func (Encoded) Handle(context.Context) error { return nil }

// MarshalJSON writes the job.
func (Encoded) MarshalJSON() ([]byte, error) { return []byte("{}"), nil }

// A Box is generic.
type Box[T any] struct {
	Value T
	Pair  [2]T
}

// Handle runs the job.
func (Box[T]) Handle(context.Context) error { return nil }

// A Table has a map.
type Table struct{ Senders map[string]Sender }

// Handle runs the job.
func (Table) Handle(context.Context) error { return nil }

func generic[T Sender](ctx context.Context, value T) {
	_, _ = queue.Dispatch(ctx, Box[T]{Value: value})
	_, _ = queue.Dispatch(ctx, Notify{Sender: value})
}

func client() *Mail { return nil }

// Unsure are calls whose job may be read back whole, or whose mistake isn't read.
func Unsure(ctx context.Context, mails chan *Mail) {
	// The fields of a model aren't stored, and it is read again.
	_, _ = queue.Dispatch(ctx, Welcome{Account: Account{ID: 1, Owner: Mail{}, note: "a"}, Accounts: []Account{{Owner: Client{}}}})

	_, _ = queue.Dispatch(ctx, Based{base: base{Sender: Mail{}, key: "a"}})
	_, _ = queue.Dispatch(ctx, Spaced{ID: 1, Sender: Mail{}, key: "a"})
	_, _ = queue.Dispatch(ctx, Decoded{Sender: Mail{}, key: "a"})
	_, _ = queue.Dispatch(ctx, Encoded{Sender: Mail{}, key: "a"})
	_, _ = queue.Dispatch(ctx, Fanout{Senders: []Sender{1: Mail{}}})
	_, _ = queue.Dispatch(ctx, Table{Senders: map[string]Sender{"a": Mail{}}})
	_, _ = queue.Dispatch(ctx, Optional{Sender: Mail{}, Other: Mail{}})

	// These may be nil.
	mail := &Mail{}
	inner := Sender(mail)
	_, _ = queue.Dispatch(ctx, Notify{Sender: client()})
	_, _ = queue.Dispatch(ctx, Notify{Sender: <-mails})
	_, _ = queue.Dispatch(ctx, Payload{Data: &mail})
	_, _ = queue.Dispatch(ctx, Payload{Data: &inner})
	_, _ = queue.Dispatch(ctx, Box[Sender]{Value: inner})

	// Only a literal in the call is read.
	job := Notify{Sender: Mail{}}
	_, _ = queue.Dispatch(ctx, job)
	_, _ = queue.Bulk(ctx, []Notify{{Sender: Mail{}}})
	generic(ctx, Mail{})
}
