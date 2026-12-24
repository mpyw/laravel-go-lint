// Package encode holds the cases of the jobs and the callbacks that encoding/json/v2
// can't encode.
package encode

import (
	"context"
	"database/sql"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unsafe"

	"go.laravel.com/db"
	"go.laravel.com/queue"
)

// A Slot is a part of a job.
type Slot struct{ Wait time.Duration }

// A Base is what jobs embed.
type Base struct{ Wait time.Duration }

// A Part is another, which encodes.
type Part struct{ Name string }

// A Private has nothing to encode.
type Private struct{ id int64 }

// A Kind is a text.
type Kind string

// These aren't exported.
type (
	kind  string
	_line string
	dial  struct{ at int64 }
)

// A Wired has a service.
type Wired struct{ DB *sql.DB }

// A Coder has a service too, and encodes itself without it.
type Coder struct{ DB *sql.DB }

// MarshalText writes something.
func (Coder) MarshalText() ([]byte, error) { return []byte("a"), nil }

// UnmarshalText reads it.
func (*Coder) UnmarshalText([]byte) error { return nil }

// An Opener opens something.
type Opener interface{ Open() error }

// A Func is a func.
type Func func()

// A Watchful encodes itself too.
type Watchful struct{ at int64 }

// MarshalText writes something.
func (Watchful) MarshalText() ([]byte, error) { return []byte("at"), nil }

// UnmarshalText reads it.
func (*Watchful) UnmarshalText([]byte) error { return nil }

// MarshalText writes something.
func (dial) MarshalText() ([]byte, error) { return []byte("at"), nil }

// UnmarshalText reads it.
func (*dial) UnmarshalText([]byte) error { return nil }

// Seconds is a number, although it is declared as a time.Duration.
type Seconds time.Duration

// A Clock encodes itself.
type Clock struct{ wait time.Duration }

// MarshalText writes the clock.
func (c *Clock) MarshalText() ([]byte, error) { return []byte(c.wait.String()), nil }

// UnmarshalText reads it.
func (c *Clock) UnmarshalText(text []byte) (err error) {
	c.wait, err = time.ParseDuration(string(text))

	return err
}

// An Account is a model.
type Account struct{ ID int64 }

// A Remind is a reminder to send after a while.
type Remind struct {
	UserID int64
	Wait   time.Duration
}

// Handle runs the job.
func (Remind) Handle(context.Context) error { return nil }

// A Retry has a length of time that omitempty doesn't leave out.
type Retry struct {
	Wait time.Duration `json:"wait,omitempty"`
}

// Handle runs the job.
func (Retry) Handle(context.Context) error { return nil }

// A Digest has a date in a format.
type Digest struct {
	ID int64
	At time.Time `json:"at,format:RFC3339"`
}

// Handle runs the job.
func (Digest) Handle(context.Context) error { return nil }

// A Nano has a length of time in one.
type Nano struct {
	Wait time.Duration `json:",format:nano"`
}

// Handle runs the job.
func (Nano) Handle(context.Context) error { return nil }

// A Quoted has a date in a format with quotes.
type Quoted struct {
	At time.Time `json:"at,format:'2006-01-02'"`
}

// Handle runs the job.
func (Quoted) Handle(context.Context) error { return nil }

// A Watch has a chan.
type Watch struct {
	Done chan struct{}
}

// Handle runs the job.
func (Watch) Handle(context.Context) error { return nil }

// A Notify has a func.
type Notify struct {
	Then func(id int64) error
}

// Handle runs the job.
func (Notify) Handle(context.Context) error { return nil }

// A Wave has a complex number.
type Wave struct {
	Height complex128
}

// Handle runs the job.
func (Wave) Handle(context.Context) error { return nil }

// An Address has an address of memory.
type Address struct {
	At unsafe.Pointer
}

// Handle runs the job.
func (Address) Handle(context.Context) error { return nil }

// A Ping has only an unexported field.
type Ping struct{ id int64 }

// Handle runs the job.
func (Ping) Handle(context.Context) error { return nil }

// An Import has a lock beside its data.
type Import struct {
	Path string
	Lock sync.Mutex
}

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// A Window has a length of time in a struct.
type Window struct {
	Open Slot
}

// Handle runs the job.
func (Window) Handle(context.Context) error { return nil }

// A Spread has several.
type Spread struct {
	Waits [2]time.Duration
}

// Handle runs the job.
func (Spread) Handle(context.Context) error { return nil }

// A Based embeds a struct with one.
type Based struct{ Base }

// Handle runs the job.
func (Based) Handle(context.Context) error { return nil }

// A Sealed embeds a struct that has only an unexported field.
type Sealed struct {
	Private
	ID int64
}

// Handle runs the job.
func (Sealed) Handle(context.Context) error { return nil }

// A Linked embeds a pointer to one, which is refused when it is nil too.
type Linked struct {
	*Private
	ID int64
}

// Handle runs the job.
func (Linked) Handle(context.Context) error { return nil }

// A Twice has two fields of one name.
type Twice struct {
	User  int64 `json:"id"`
	Order int64 `json:"id"`
}

// Handle runs the job.
func (Twice) Handle(context.Context) error { return nil }

// A Secret has a tag on an unexported field.
type Secret struct {
	ID    int64
	token string `json:"token"`
}

// Handle runs the job.
func (Secret) Handle(context.Context) error { return nil }

// A Tagged embeds a string.
type Tagged struct {
	Kind
	ID int64
}

// Handle runs the job.
func (Tagged) Handle(context.Context) error { return nil }

// An Omitted embeds a struct with an option.
type Omitted struct {
	Part `json:",omitempty"`
	ID   int64
}

// Handle runs the job.
func (Omitted) Handle(context.Context) error { return nil }

// A Plain has a struct without a name.
type Plain struct {
	Options struct{ id int64 }
}

// Handle runs the job.
func (Plain) Handle(context.Context) error { return nil }

// A Welcome has a model, and a length of time.
type Welcome struct {
	Account Account `queue:"model"`
	Wait    time.Duration
	note    string
}

// Handle runs the job.
func (Welcome) Handle(context.Context) error { return nil }

// An Encoded has a model, so the queue doesn't call its MarshalJSON.
type Encoded struct {
	Account *Account `queue:"model"`
	Wait    time.Duration
}

// Handle runs the job.
func (Encoded) Handle(context.Context) error { return nil }

// MarshalJSON writes the job.
func (Encoded) MarshalJSON() ([]byte, error) { return []byte("{}"), nil }

// A Keyed has a model whose key, a number, is stored in quotes.
type Keyed struct {
	Account Account `queue:"model" json:"account_id,string"`
}

// Handle runs the job.
func (Keyed) Handle(context.Context) error { return nil }

// A KeyedPointer has a pointer to one.
type KeyedPointer struct {
	Account *Account `queue:"model" json:"account_id,string"`
}

// Handle runs the job.
func (KeyedPointer) Handle(context.Context) error { return nil }

// saved makes the row of an Account, which the queue reads again to run a job.
func saved(ctx context.Context) (Account, error) {
	if _, err := db.Exec(ctx, "create table if not exists accounts (id integer primary key)"); err != nil {
		return Account{}, err
	}
	_, err := db.Exec(ctx, "insert or replace into accounts (id) values (1)")

	return Account{ID: 1}, err
}

// A Box is generic.
type Box[T any] struct{ Value T }

// Handle runs the job.
func (Box[T]) Handle(context.Context) error { return nil }

// A Run is a func.
type Run func()

// Handle runs the job.
func (Run) Handle(context.Context) error { return nil }

// A Pair is an array.
type Pair [2]time.Duration

// Handle runs the job.
func (Pair) Handle(context.Context) error { return nil }

// A Hook is an array of what JSON has no form for.
type Hook [1]func()

// Handle runs the job.
func (Hook) Handle(context.Context) error { return nil }

// A Quote asks for its length of time in quotes.
type Quote struct {
	Wait time.Duration `json:"wait,string"`
}

// Handle runs the job.
func (Quote) Handle(context.Context) error { return nil }

// A Flag asks for a truth value in quotes, which fails before its length of time.
type Flag struct {
	Paid bool `json:"paid,string"`
	Wait time.Duration
}

// Handle runs the job.
func (Flag) Handle(context.Context) error { return nil }

type base struct{ Wait time.Duration }

// A Named embeds a struct under a name.
type Named struct {
	base `json:"base"`
}

// Handle runs the job.
func (Named) Handle(context.Context) error { return nil }

// A Chilled embeds a text whose type isn't exported.
type Chilled struct {
	kind
	ID int64
}

// Handle runs the job.
func (Chilled) Handle(context.Context) error { return nil }

// A Labeled gives it a name.
type Labeled struct {
	kind `json:"kind"`
	ID   int64
}

// Handle runs the job.
func (Labeled) Handle(context.Context) error { return nil }

// A Timed embeds a length of time.
type Timed struct {
	time.Duration
	ID int64
}

// Handle runs the job.
func (Timed) Handle(context.Context) error { return nil }

// An Opened embeds an interface, which can't be decoded under a name either.
type Opened struct {
	Opener
	ID int64
}

// Handle runs the job.
func (Opened) Handle(context.Context) error { return nil }

// A Called embeds a func.
type Called struct {
	Func
	ID int64
}

// Handle runs the job.
func (Called) Handle(context.Context) error { return nil }

// A Clocked embeds two types that encode themselves, so it doesn't.
type Clocked struct {
	Clock `json:",omitempty"`
	Watchful
}

// Handle runs the job.
func (Clocked) Handle(context.Context) error { return nil }

// An Embedded says so too, beside which no name counts.
type Embedded struct {
	Clock `json:",embed,omitempty"`
	Watchful
}

// Handle runs the job.
func (Embedded) Handle(context.Context) error { return nil }

// A Hushed embeds one whose type isn't exported.
type Hushed struct {
	dial `json:",omitempty"`
	Watchful
}

// Handle runs the job.
func (Hushed) Handle(context.Context) error { return nil }

// A Fetch has a func in a struct that the application can't edit.
type Fetch struct {
	Client http.Client
}

// Handle runs the job.
func (Fetch) Handle(context.Context) error { return nil }

// A Drafts has several texts that are being written.
type Drafts struct {
	All [2]strings.Builder
}

// Handle runs the job.
func (Drafts) Handle(context.Context) error { return nil }

// A Text has the fields of a type that the application can't edit.
type Text strings.Builder

// Handle runs the job.
func (*Text) Handle(context.Context) error { return nil }

// A Signal is a chan.
type Signal chan int

// Handle runs the job.
func (Signal) Handle(context.Context) error { return nil }

// A Phase is a complex number.
type Phase complex64

// Handle runs the job.
func (Phase) Handle(context.Context) error { return nil }

// A Cleanup has only a service, which can't be stored under an exported name either.
type Cleanup struct{ db *sql.DB }

// Handle runs the job.
func (Cleanup) Handle(context.Context) error { return nil }

// An Alarm has only an interface, which can't be read back.
type Alarm struct{ opener Opener }

// Handle runs the job.
func (Alarm) Handle(context.Context) error { return nil }

// A Purge has data beside services.
type Purge struct {
	id     int64
	db     *sql.DB
	opener Opener
}

// Handle runs the job.
func (Purge) Handle(context.Context) error { return nil }

// A Pages has a few fields.
type Pages struct{ first, last int64 }

// Handle runs the job.
func (Pages) Handle(context.Context) error { return nil }

// A Crowd has many.
type Crowd struct{ a, b, c, d, e int64 }

// Handle runs the job.
func (Crowd) Handle(context.Context) error { return nil }

// A Wrapped has a service in a struct.
type Wrapped struct{ wired Wired }

// Handle runs the job.
func (Wrapped) Handle(context.Context) error { return nil }

// A Coded has a value that encodes itself.
type Coded struct{ coder Coder }

// Handle runs the job.
func (Coded) Handle(context.Context) error { return nil }

// A Blank has nothing to export.
type Blank struct{ _ int64 }

// Handle runs the job.
func (Blank) Handle(context.Context) error { return nil }

// A Vault has a tag on a service.
type Vault struct {
	ID int64
	db *sql.DB `json:"db"`
}

// Handle runs the job.
func (Vault) Handle(context.Context) error { return nil }

// A Dated has a service in a format.
type Dated struct {
	DB *sql.DB `json:"db,format:iso"`
}

// Handle runs the job.
func (Dated) Handle(context.Context) error { return nil }

// A Marked asks for services in quotes.
type Marked struct {
	DBs []*sql.DB `json:"dbs,string"`
}

// Handle runs the job.
func (Marked) Handle(context.Context) error { return nil }

// A Shared has a service and data of one name.
type Shared struct {
	ID int64   `json:"id"`
	DB *sql.DB `json:"id"`
}

// Handle runs the job.
func (Shared) Handle(context.Context) error { return nil }

// A Joined embeds a service with an option.
type Joined struct {
	Wired `json:",omitempty"`
	ID    int64
}

// Handle runs the job.
func (Joined) Handle(context.Context) error { return nil }

// A Raised embeds an interface of Go itself.
type Raised struct {
	error
	ID int64
}

// Handle runs the job.
func (Raised) Handle(context.Context) error { return nil }

// A Hinted embeds a pointer to a text.
type Hinted struct {
	*kind
	ID int64
}

// Handle runs the job.
func (Hinted) Handle(context.Context) error { return nil }

// A Lined embeds a type whose name has no upper case.
type Lined struct {
	_line
	ID int64
}

// Handle runs the job.
func (Lined) Handle(context.Context) error { return nil }

// A Dial has a length of time in a struct that the application can't edit.
type Dial struct{ Dialer net.Dialer }

// Handle runs the job.
func (Dial) Handle(context.Context) error { return nil }

// A Maybe has one in a generic struct, whose argument it chooses.
type Maybe struct{ Wait sql.Null[time.Duration] }

// Handle runs the job.
func (Maybe) Handle(context.Context) error { return nil }

// A Mended has what the reports on the types above say.
type Mended struct {
	Kind `json:"Kind"`
	Part
	Clock    `json:"Clock"`
	Watchful `json:"Watchful,omitempty"`
	Private  `json:"-"`
	dial     `json:"-"`
	Opener   `json:"-"`
	Func     `json:"-"`
	Word     kind
	Seconds  int64
	Token    string      `json:"token"`
	secret   string      `json:"-"`
	Paid     bool        `json:"paid"`
	At       time.Time   `json:"at"`
	Client   http.Client `json:"-"`
}

// Handle runs the job.
func (*Mended) Handle(context.Context) error { return nil }

// A Report is a callback, which every batch and chain can call.
type Report struct{ Took time.Duration }

// Then runs when the jobs have run.
func (Report) Then(context.Context) error { return nil }

// Catch runs when one fails.
func (Report) Catch(context.Context, error) error { return nil }

// Finally runs at the end.
func (Report) Finally(context.Context) error { return nil }

// A Done is one that encodes.
type Done struct{ ID int64 }

// Then runs when the jobs have run.
func (Done) Then(context.Context) error { return nil }

// A Send has data.
type Send struct {
	To string
	At time.Time
}

// Handle runs the job.
func (Send) Handle(context.Context) error { return nil }

// An Empty has no field.
type Empty struct{}

// Handle runs the job.
func (Empty) Handle(context.Context) error { return nil }

// A Later has lengths of time that a value may lack.
type Later struct {
	Wait  *time.Duration
	Waits []time.Duration
	By    map[string]time.Duration
	None  [0]time.Duration
	Any   any
	Zero  time.Duration `json:",omitzero"`
}

// Handle runs the job.
func (Later) Handle(context.Context) error { return nil }

// A Delayed has lengths of time in types that encode them.
type Delayed struct {
	Wait    Seconds
	Clock   Clock
	Options queue.Options
}

// Handle runs the job.
func (Delayed) Handle(context.Context) error { return nil }

// A Hooked leaves out what JSON has no form for.
type Hooked struct {
	ID   int64
	Then func()     `json:"-"`
	lock sync.Mutex `json:"-"`
	done chan int
}

// Handle runs the job.
func (Hooked) Handle(context.Context) error { return nil }

// A Hiding hides the length of time that it embeds.
type Hiding struct {
	Base
	Wait int64
}

// Handle runs the job.
func (Hiding) Handle(context.Context) error { return nil }

// A Nil embeds a pointer that may be nil.
type Nil struct {
	*Base
	ID int64
}

// Handle runs the job.
func (Nil) Handle(context.Context) error { return nil }

// An Own encodes itself.
type Own struct{ wait time.Duration }

// Handle runs the job.
func (Own) Handle(context.Context) error { return nil }

// MarshalJSON writes the job.
func (Own) MarshalJSON() ([]byte, error) { return []byte("{}"), nil }

// UnmarshalJSON reads it.
func (*Own) UnmarshalJSON([]byte) error { return nil }

// A Case dispatches a job.
type Case struct {
	// Known are the jobs of laravel.Options.Jobs.
	Known []any
	// Run dispatches the job. Its context is that of a job of a batch.
	Run func(ctx context.Context) error
}

// Dispatches are the cases of the functions of package queue. One with a want fails
// although the application lists the job.
var Dispatches = []Case{
	{[]any{Remind{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Remind{UserID: 1}) // want `every dispatch of encode\.Remind fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{&Remind{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Remind{Wait: time.Minute}) // want `every dispatch of \*encode\.Remind fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Remind{}}, func(ctx context.Context) error {
		job := Remind{UserID: 1}
		return queue.DispatchSync(ctx, job) // want `every dispatch of encode\.Remind fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{[]any{Send{}, Remind{}}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, Send{}, []Remind{{UserID: 1}}) // want `every dispatch of encode\.Remind fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Send{}, Remind{}}, func(ctx context.Context) error {
		_, err := queue.NewChain(Send{}, Remind{}).Dispatch(ctx) // want `every dispatch of encode\.Remind fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Retry{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Retry{}) // want `every dispatch of encode\.Retry fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Digest{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Digest{ID: 1}) // want "every dispatch of encode\\.Digest fails, since encoding/json/v2 can't encode it \\(Go struct field At has unsupported `format` tag option\\): remove the format option from the json tag of At$"
		return err
	}},
	{[]any{Nano{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Nano{}) // want "every dispatch of encode\\.Nano fails, since encoding/json/v2 can't encode it \\(Go struct field Wait has unsupported `format` tag option\\): remove the format option from the json tag of Wait$"
		return err
	}},
	{[]any{Quoted{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Quoted{}) // want "every dispatch of encode\\.Quoted fails, since encoding/json/v2 can't encode it \\(Go struct field At has unsupported `format` tag option\\): remove the format option from the json tag of At$"
		return err
	}},
	{[]any{Watch{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Watch{}) // want `every dispatch of encode\.Watch fails, since encoding/json/v2 can't encode its field Done of type chan struct \{\}: take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Notify{}) // want `every dispatch of encode\.Notify fails, since encoding/json/v2 can't encode its field Then of type func\(int64\) error: take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Wave{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Wave{}) // want `every dispatch of encode\.Wave fails, since encoding/json/v2 can't encode its field Height of type complex128: take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Address{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Address{}) // want `every dispatch of encode\.Address fails, since encoding/json/v2 can't encode its field At of type unsafe\.Pointer: take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Ping{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Ping{id: 1}) // want `every dispatch of encode\.Ping fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): export the field id$`
		return err
	}},
	{[]any{&Import{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Import{Path: "a"}) // want `every dispatch of \*encode\.Import fails, since encoding/json/v2 can't encode its field Lock of type sync\.Mutex \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Window{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Window{}) // want `every dispatch of encode\.Window fails, since encoding/json/v2 can't encode its field Open\.Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Spread{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Spread{}) // want `every dispatch of encode\.Spread fails, since encoding/json/v2 can't encode its field Waits\[0\] of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Based{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Based{}) // want `every dispatch of encode\.Based fails, since encoding/json/v2 can't encode its field Base\.Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Sealed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Sealed{ID: 1}) // want `every dispatch of encode\.Sealed fails, since encoding/json/v2 can't encode its field Private of type encode\.Private \(Go struct has no exported fields\): export the field id$`
		return err
	}},
	{[]any{Linked{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Linked{ID: 1}) // want `every dispatch of encode\.Linked fails, since encoding/json/v2 can't encode its field Private of type encode\.Private \(Go struct has no exported fields\): export the field id$`
		return err
	}},
	{[]any{Twice{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Twice{}) // want `every dispatch of encode\.Twice fails, since encoding/json/v2 can't encode it \(Go struct fields User and Order conflict over JSON object name "id"\): give User or Order another name in its json tag$`
		return err
	}},
	{[]any{Secret{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Secret{ID: 1}) // want "every dispatch of encode\\.Secret fails, since encoding/json/v2 can't encode it \\(unexported Go struct field token cannot have non-ignored `json:\"token\"` tag\\): export the field token, or tag it json:\"-\" to keep it out of the JSON$"
		return err
	}},
	{[]any{Tagged{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Tagged{ID: 1}) // want `every dispatch of encode\.Tagged fails, since encoding/json/v2 can't encode it \(embedded Go struct field Kind of non-struct type must be explicitly given a JSON name\): give Kind a name in its json tag, such as json:"Kind"$`
		return err
	}},
	{[]any{Omitted{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Omitted{ID: 1}) // want "every dispatch of encode\\.Omitted fails, since encoding/json/v2 can't encode it \\(Go struct field Part cannot have any options other than `embed` specified\\): remove the options from the json tag of Part$"
		return err
	}},
	{[]any{Plain{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Plain{}) // want `every dispatch of encode\.Plain fails, since encoding/json/v2 can't encode its field Options of type struct \{ id int64 \} \(Go struct has no exported fields\): export the field id$`
		return err
	}},
	{[]any{Welcome{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Welcome{Account: Account{ID: 1}}) // want `every dispatch of encode\.Welcome fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Encoded{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Encoded{Account: &Account{ID: 1}}) // want `every dispatch of encode\.Encoded fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Box[time.Duration]{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Box[time.Duration]{}) // want `every dispatch of encode\.Box\[time\.Duration\] fails, since encoding/json/v2 can't encode its field Value of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Run(nil)}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Run(nil)) // want `every dispatch of encode\.Run fails, since encoding/json/v2 can't encode it \(JSON has no form for a func\): declare encode\.Run as a struct with the data that it needs$`
		return err
	}},
	{[]any{Pair{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Pair{}) // want `every dispatch of encode\.Pair fails, since encoding/json/v2 can't encode its element \[0\] of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Hook{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Hook{}) // want `every dispatch of encode\.Hook fails, since encoding/json/v2 can't encode its element \[0\] of type func\(\) \(JSON has no form for a func\): declare encode\.Hook as a struct with the data that it needs$`
		return err
	}},
	{[]any{Quote{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Quote{}) // want `every dispatch of encode\.Quote fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Flag{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Flag{}) // want "every dispatch of encode\\.Flag fails, since encoding/json/v2 can't encode its field Paid of type bool \\(invalid use of `string` tag option\\): remove the string option from the json tag of Paid$"
		return err
	}},
	{[]any{Named{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Named{}) // want `every dispatch of encode\.Named fails, since encoding/json/v2 can't encode its field base\.Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},

	// These are callbacks.
	{[]any{Send{}, Report{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Send{}).Then(Report{}).Dispatch(ctx) // want `every dispatch with the callback encode\.Report fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Send{}, Done{}, Report{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Send{}).Then(Done{}).Catch(Report{}).Dispatch(ctx) // want `every dispatch with the callback encode\.Report fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Send{}, &Report{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Send{}).Finally(&Report{}).Dispatch(ctx) // want `every dispatch with the callback \*encode\.Report fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Send{}, Report{}}, func(ctx context.Context) error {
		_, err := queue.NewChain(Send{}).Catch(Report{}).Dispatch(ctx) // want `every dispatch with the callback encode\.Report fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},

	{[]any{Chilled{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Chilled{}) // want `every dispatch of encode\.Chilled fails, since encoding/json/v2 can't encode it \(embedded Go struct field kind of non-struct type must be explicitly given a JSON name\): declare kind as a field with a name, such as Kind kind$`
		return err
	}},
	{[]any{Labeled{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Labeled{}) // want `every dispatch of encode\.Labeled fails, since encoding/json/v2 can't encode it \(Go struct field kind is not exported\): declare kind as a field with a name, such as Kind kind$`
		return err
	}},
	{[]any{Timed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Timed{}) // want `every dispatch of encode\.Timed fails, since encoding/json/v2 can't encode it \(embedded Go struct field Duration of non-struct type must be explicitly given a JSON name\): replace Duration with an int64 field, such as Seconds int64$`
		return err
	}},
	{[]any{Opened{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Opened{}) // want `every dispatch of encode\.Opened fails, since encoding/json/v2 can't encode it \(embedded Go struct field Opener of non-struct type must be explicitly given a JSON name\): take Opener out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Called{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Called{}) // want `every dispatch of encode\.Called fails, since encoding/json/v2 can't encode it \(embedded Go struct field Func of non-struct type must be explicitly given a JSON name\): take Func out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Clocked{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Clocked{}) // want "every dispatch of encode\\.Clocked fails, since encoding/json/v2 can't encode it \\(Go struct field Clock cannot have any options other than `embed` specified\\): give Clock a name in its json tag, such as json:\"Clock\"$"
		return err
	}},
	{[]any{Embedded{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Embedded{}) // want "every dispatch of encode\\.Embedded fails, since encoding/json/v2 can't encode it \\(Go struct field Clock cannot have any options other than `embed` specified\\): take Clock out, or tag it json:\"-\" to keep it out of the JSON$"
		return err
	}},
	{[]any{Hushed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Hushed{}) // want "every dispatch of encode\\.Hushed fails, since encoding/json/v2 can't encode it \\(Go struct field dial cannot have any options other than `embed` specified\\): take dial out, or tag it json:\"-\" to keep it out of the JSON$"
		return err
	}},
	{[]any{Fetch{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fetch{}) // want `every dispatch of encode\.Fetch fails, since encoding/json/v2 can't encode its field Client\.CheckRedirect of type func\(\*http\.Request, \[\]\*http\.Request\) error: take the field Client out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Drafts{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Drafts{}) // want `every dispatch of encode\.Drafts fails, since encoding/json/v2 can't encode its field All\[0\] of type strings\.Builder \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{&Text{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Text{}) // want `every dispatch of \*encode\.Text fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): declare encode\.Text as a struct with the data that it needs$`
		return err
	}},
	{[]any{Signal(nil)}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Signal(nil)) // want `every dispatch of encode\.Signal fails, since encoding/json/v2 can't encode it \(JSON has no form for a chan\): declare encode\.Signal as a struct with the data that it needs$`
		return err
	}},
	{[]any{Phase(1)}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Phase(1)) // want `every dispatch of encode\.Phase fails, since encoding/json/v2 can't encode it \(JSON has no form for a complex number\): declare encode\.Phase as a struct with the data that it needs$`
		return err
	}},
	{[]any{Cleanup{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Cleanup{}) // want `every dispatch of encode\.Cleanup fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): take the field db out, and make the value in Handle$`
		return err
	}},
	{[]any{Alarm{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Alarm{}) // want `every dispatch of encode\.Alarm fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): take the field opener out, and make the value in Handle$`
		return err
	}},
	{[]any{Purge{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Purge{}) // want `every dispatch of encode\.Purge fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): export the field id, and set the fields db and opener in Handle$`
		return err
	}},
	{[]any{Pages{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Pages{}) // want `every dispatch of encode\.Pages fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): export the fields first and last$`
		return err
	}},
	{[]any{Crowd{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Crowd{}) // want `every dispatch of encode\.Crowd fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): export the fields a, b, c and 2 more$`
		return err
	}},
	{[]any{Wrapped{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Wrapped{}) // want `every dispatch of encode\.Wrapped fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): take the field wired out, and make the value in Handle$`
		return err
	}},
	{[]any{Coded{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Coded{}) // want `every dispatch of encode\.Coded fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): export the field coder$`
		return err
	}},
	{[]any{Blank{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Blank{}) // want `every dispatch of encode\.Blank fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): declare encode\.Blank as a struct with the data that it needs$`
		return err
	}},
	{[]any{Vault{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Vault{}) // want "every dispatch of encode\\.Vault fails, since encoding/json/v2 can't encode it \\(unexported Go struct field db cannot have non-ignored `json:\"db\"` tag\\): tag db json:\"-\" to keep it out of the JSON$"
		return err
	}},
	{[]any{Dated{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Dated{}) // want "every dispatch of encode\\.Dated fails, since encoding/json/v2 can't encode it \\(Go struct field DB has unsupported `format` tag option\\): take DB out, or tag it json:\"-\" to keep it out of the JSON$"
		return err
	}},
	{[]any{Marked{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Marked{}) // want "every dispatch of encode\\.Marked fails, since encoding/json/v2 can't encode its field DBs of type \\[\\]\\*sql\\.DB \\(invalid use of `string` tag option\\): take DBs out, or tag it json:\"-\" to keep it out of the JSON$"
		return err
	}},
	{[]any{Shared{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Shared{}) // want `every dispatch of encode\.Shared fails, since encoding/json/v2 can't encode it \(Go struct fields ID and DB conflict over JSON object name "id"\): take DB out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Joined{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Joined{}) // want "every dispatch of encode\\.Joined fails, since encoding/json/v2 can't encode it \\(Go struct field Wired cannot have any options other than `embed` specified\\): take Wired out, or tag it json:\"-\" to keep it out of the JSON$"
		return err
	}},
	{[]any{Raised{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Raised{}) // want `every dispatch of encode\.Raised fails, since encoding/json/v2 can't encode it \(embedded Go struct field error of non-struct type must be explicitly given a JSON name\): take error out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Hinted{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Hinted{}) // want `every dispatch of encode\.Hinted fails, since encoding/json/v2 can't encode it \(embedded Go struct field kind of non-struct type must be explicitly given a JSON name\): declare kind as a field with a name, such as Kind \*kind$`
		return err
	}},
	{[]any{Lined{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Lined{}) // want `every dispatch of encode\.Lined fails, since encoding/json/v2 can't encode it \(embedded Go struct field _line of non-struct type must be explicitly given a JSON name\): declare _line as a field with a name, such as Value _line$`
		return err
	}},
	{[]any{Dial{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Dial{}) // want `every dispatch of encode\.Dial fails, since encoding/json/v2 can't encode its field Dialer\.Timeout of type time\.Duration: take the field Dialer out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Maybe{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Maybe{}) // want `every dispatch of encode\.Maybe fails, since encoding/json/v2 can't encode its field Wait\.V of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},

	// The framework runs these.
	{[]any{&Mended{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Mended{Kind: "a", Word: "b"})
		return err
	}},
	{[]any{Keyed{}}, func(ctx context.Context) error {
		account, err := saved(ctx)
		if err != nil {
			return err
		}
		_, err = queue.Dispatch(ctx, Keyed{Account: account})
		return err
	}},
	{[]any{KeyedPointer{}}, func(ctx context.Context) error {
		account, err := saved(ctx)
		if err != nil {
			return err
		}
		_, err = queue.Dispatch(ctx, KeyedPointer{Account: &account})
		return err
	}},
	{[]any{Send{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Send{To: "a"})
		return err
	}},
	{[]any{&Send{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Send{})
		return err
	}},
	{[]any{Empty{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Empty{})
		return err
	}},
	{[]any{Later{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Later{})
		return err
	}},
	{[]any{Delayed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Delayed{Wait: 60})
		return err
	}},
	{[]any{Hooked{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Hooked{ID: 1})
		return err
	}},
	{[]any{Hiding{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Hiding{Wait: 1})
		return err
	}},
	{[]any{Nil{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Nil{ID: 1})
		return err
	}},
	{[]any{Own{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Own{wait: 1})
		return err
	}},
	{[]any{Box[int]{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Box[int]{})
		return err
	}},
	{[]any{Box[*time.Duration]{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Box[*time.Duration]{})
		return err
	}},
	{[]any{Send{}, Done{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Send{}).Then(Done{ID: 1}).Dispatch(ctx)
		return err
	}},
}
