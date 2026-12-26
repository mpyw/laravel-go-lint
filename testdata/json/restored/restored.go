// Package restored holds the cases of the jobs and the callbacks whose value in the
// call can't be encoded, that the worker can't decode, and that it gets without a field.
package restored

import (
	"context"
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"sync"
	"time"

	"go.laravel.com/queue"
)

// ErrLost is what a job returns that runs without a field that the dispatch set.
var ErrLost = errors.New("the job runs without its field")

func work() {}

// ErrBroken is what a Broken returns.
var ErrBroken = errors.New("the job is broken")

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

// A Port is a number.
type Port int

// Send sends nothing.
func (Port) Send(string) error { return nil }

// A Pager encodes itself as text.
type Pager struct{ number int }

// Send sends nothing.
func (*Pager) Send(string) error { return nil }

// MarshalText writes the number.
func (p *Pager) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(p.number)), nil }

// A Silence writes null for itself, which decodes to a nil interface.
type Silence struct{}

// Send sends nothing.
func (Silence) Send(string) error { return nil }

// MarshalJSON writes null.
func (Silence) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// These encode themselves as text, and have no method to decode themselves.
type (
	Level  int
	Place  struct{ X, Y int }
	Sign   bool
	Titles []string
	Word   string
	Blob   []byte
	Hash   [2]byte
)

// MarshalText writes a number.
func (l Level) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(int(l))), nil }

// MarshalText writes the place.
func (*Place) MarshalText() ([]byte, error) { return []byte("0,0"), nil }

// AppendText writes the sign.
func (Sign) AppendText(text []byte) ([]byte, error) { return append(text, "yes"...), nil }

// MarshalText writes the titles.
func (Titles) MarshalText() ([]byte, error) { return []byte("a,b"), nil }

// MarshalText writes the word, which decodes as any text does.
func (w Word) MarshalText() ([]byte, error) { return []byte(w), nil }

// MarshalText writes base64, which decodes as a list of bytes does.
func (Blob) MarshalText() ([]byte, error) { return []byte("aGk="), nil }

// MarshalText writes base64 too.
func (Hash) MarshalText() ([]byte, error) { return []byte("aGk="), nil }

// These have a method called MarshalText or AppendText that encoding/json/v2 doesn't
// call.
type (
	Loud  int
	Quiet int
)

// MarshalText gives no error.
func (Loud) MarshalText() []byte { return nil }

// AppendText takes nothing.
func (Quiet) AppendText() ([]byte, error) { return nil, nil }

// A Fixed encodes itself as JSON, and as text too.
type Fixed int

// MarshalText writes text.
func (Fixed) MarshalText() ([]byte, error) { return []byte("x"), nil }

// MarshalJSON writes a number.
func (Fixed) MarshalJSON() ([]byte, error) { return []byte("1"), nil }

// A Streamed does too.
type Streamed int

// MarshalText writes text.
func (Streamed) MarshalText() ([]byte, error) { return []byte("x"), nil }

// MarshalJSONTo writes a number.
func (Streamed) MarshalJSONTo(e *jsontext.Encoder) error { return e.WriteToken(jsontext.Int(1)) }

// A Blank writes nothing, which omitempty leaves out.
type Blank int

// MarshalText writes nothing.
func (Blank) MarshalText() ([]byte, error) { return nil, nil }

// A Grade encodes and decodes itself.
type Grade int

// MarshalText writes text.
func (Grade) MarshalText() ([]byte, error) { return []byte("x"), nil }

// UnmarshalText reads it.
func (*Grade) UnmarshalText([]byte) error { return nil }

// A Mark decodes itself from JSON.
type Mark int

// MarshalText writes text.
func (Mark) MarshalText() ([]byte, error) { return []byte("x"), nil }

// UnmarshalJSON reads it.
func (*Mark) UnmarshalJSON([]byte) error { return nil }

// A Notify has a sender.
type Notify struct {
	ID     int64
	Sender Sender
}

// Handle runs the job.
func (Notify) Handle(context.Context) error { return nil }

// A Route holds a sender.
type Route struct{ Via Sender }

// A Fanout holds senders in lists and structs.
type Fanout struct {
	Senders []Sender
	Pair    [2]Sender
	Route   Route
	Backup  *Route
	Routes  []*Route
}

// Handle runs the job.
func (Fanout) Handle(context.Context) error { return nil }

// A Table has a map.
type Table struct{ Senders map[string]Sender }

// Handle runs the job.
func (Table) Handle(context.Context) error { return nil }

// A Payload has data of any type.
type Payload struct {
	Data any
	Rest []any
}

// Handle runs the job.
func (Payload) Handle(context.Context) error { return nil }

// An Optional leaves out its sender when there is none.
type Optional struct {
	Sender Sender `json:",omitzero"`
	Other  Sender `json:",omitempty"`
	Hidden Sender `json:"-"`
}

// Handle runs the job.
func (Optional) Handle(context.Context) error { return nil }

// An Alert has a level.
type Alert struct {
	ID    int64
	Level Level
}

// Handle runs the job.
func (Alert) Handle(context.Context) error { return nil }

// A Visit has a place in a struct.
type Visit struct{ Stop struct{ At Place } }

// Handle runs the job.
func (Visit) Handle(context.Context) error { return nil }

// A Vote has a sign in an array.
type Vote struct{ Signs [2]Sign }

// Handle runs the job.
func (Vote) Handle(context.Context) error { return nil }

// A Shelf has a list.
type Shelf struct{ Titles Titles }

// Handle runs the job.
func (Shelf) Handle(context.Context) error { return nil }

// An Urgent is a level itself.
type Urgent int

// MarshalText writes text.
func (Urgent) MarshalText() ([]byte, error) { return []byte("x"), nil }

// Handle runs the job.
func (Urgent) Handle(context.Context) error { return nil }

// A Loose has levels that a value may lack, or that decode.
type Loose struct {
	Pointer  *Level
	List     []Level
	Zero     Level `json:",omitzero"`
	Empty    Blank `json:",omitempty"`
	Quoted   Level `json:",string"`
	None     [0]Level
	Word     Word
	Blob     Blob
	Hash     Hash
	Loud     Loud
	Quiet    Quiet
	Fixed    Fixed
	Streamed Streamed
	Grade    Grade
	Mark     Mark
}

// Handle runs the job.
func (Loose) Handle(context.Context) error { return nil }

// A Charge has a key that isn't stored.
type Charge struct {
	OrderID int64
	key     string
}

// Handle runs the job.
func (c Charge) Handle(context.Context) error {
	if c.key == "" {
		return ErrLost
	}

	return nil
}

// An Invoice has options, which don't read the invoice.
type Invoice struct {
	Charge Charge
	Rows   []Charge
	key    string
}

// Handle runs the job.
func (i Invoice) Handle(ctx context.Context) error {
	if i.key == "" {
		return ErrLost
	}

	return i.Charge.Handle(ctx)
}

// JobOptions are the same for every invoice.
func (Invoice) JobOptions() queue.Options { return queue.Options{Tries: 1} }

// UniqueID is the same for every invoice.
func (_ Invoice) UniqueID() string { return "invoice" }

// A Routed goes to the queue that a field names, which the dispatch reads.
type Routed struct {
	ID    int64
	queue string
}

// Handle runs the job.
func (Routed) Handle(context.Context) error { return nil }

// JobOptions reads the field.
func (r Routed) JobOptions() queue.Options { return queue.Options{Queue: r.queue} }

// A Unique is one of its key's, which the dispatch reads.
type Unique struct {
	ID  int64
	key string
}

// Handle runs the job.
func (Unique) Handle(context.Context) error { return nil }

// UniqueID reads the field.
func (u Unique) UniqueID() string { return u.key }

// A Debounced is too.
type Debounced struct {
	ID  int64
	key string
}

// Handle runs the job.
func (Debounced) Handle(context.Context) error { return nil }

// DebounceID reads the field.
func (d Debounced) DebounceID() string { return d.key }

// A Basket has a list that isn't stored.
type Basket struct {
	ID    int64
	items []string
}

// Handle runs the job.
func (b Basket) Handle(context.Context) error {
	if b.items == nil {
		return ErrLost
	}

	return nil
}

// These are types of fields that aren't stored.
type (
	// A Tree holds itself.
	Tree []Tree

	// A Read decodes itself, and has no method to encode itself.
	Read struct{ ID int64 }
)

// UnmarshalText reads it.
func (*Read) UnmarshalText([]byte) error { return nil }

// A Closed has fields that aren't stored, most of which can't be exported either.
type Closed struct {
	ID     int64
	wait   time.Duration
	waits  []time.Duration
	client *Client
	then   func()
	sender Sender
	levels map[string]Level
	read   Read
	visit  Visit
	data   any
	tree   Tree
	pair   [2]bool
	place  Spot
	rows   []bool
	spots  [1]*Spot
}

// A Spot is a place that encodes.
type Spot struct{ X, Y int }

// Handle returns ErrLost for the first job when nothing else is in it.
func (c Closed) Handle(context.Context) error {
	if reflect.DeepEqual(c, Closed{ID: 1}) {
		return ErrLost
	}

	return nil
}

// A Free keeps what a worker makes for itself.
type Free struct {
	ID    int64
	key   string
	on    bool
	count int
	next  *Free
	lock  sync.Mutex
	kept  string `json:"-"`
}

// Handle runs the job.
func (*Free) Handle(context.Context) error { return nil }

// A Sealed stores its key itself.
type Sealed struct {
	OrderID int64
	key     string
}

// Handle runs the job.
func (s Sealed) Handle(context.Context) error {
	if s.key == "" {
		return ErrLost
	}

	return nil
}

// MarshalJSON writes the key.
func (s Sealed) MarshalJSON() ([]byte, error) { return json.Marshal(s.key) }

// UnmarshalJSON reads it.
func (s *Sealed) UnmarshalJSON(data []byte) error { return json.Unmarshal(data, &s.key) }

// A Rated is one that can't be decoded.
type Rated struct{ Level Level }

// Send sends nothing.
func (Rated) Send(string) error { return nil }

// A Search has an interface in a struct that the application can't edit.
type Search struct{ Arg sql.NamedArg }

// Handle runs the job.
func (Search) Handle(context.Context) error { return nil }

// A Broken fails, so that the callbacks of its chain run.
type Broken struct{}

// Handle fails.
func (Broken) Handle(context.Context) error { return ErrBroken }

// An Escalate is a callback.
type Escalate struct {
	Sender Sender
	key    string
}

// Catch runs when a job fails.
func (e Escalate) Catch(context.Context, error) error {
	if e.key == "" {
		return ErrLost
	}

	return nil
}

// A Case dispatches a job.
type Case struct {
	// Known are the jobs of laravel.Options.Jobs.
	Known []any
	Run   func(ctx context.Context) error
}

// Dispatches are the cases of the jobs. One with a want fails, in the call or in the
// worker, or returns ErrLost.
var Dispatches = []Case{
	// The value in the call can't be encoded.
	{[]any{Notify{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Notify{Sender: Client{host: "a"}}) // want `this dispatch of restored\.Notify fails, since encoding/json/v2 can't encode its field Sender of type restored\.Client \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Payload{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Payload{Data: time.Second}) // want `this dispatch of restored\.Payload fails, since encoding/json/v2 can't encode its field Data of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Payload{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Payload{Rest: []any{1, &struct{ Then func() }{}}}) // want `this dispatch of restored\.Payload fails, since encoding/json/v2 can't encode its field Rest\[1\]\.Then of type func\(\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Payload{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Payload{Data: [2]time.Duration{}}) // want `this dispatch of restored\.Payload fails, since encoding/json/v2 can't encode its field Data\[0\] of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	{[]any{Payload{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Payload{Data: http.Client{}}) // want `this dispatch of restored\.Payload fails, since encoding/json/v2 can't encode its field Data\.CheckRedirect of type func\(\*http\.Request, \[\]\*http\.Request\) error: take the field Data out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Search{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Search{Arg: sql.NamedArg{Name: "a", Value: work}}) // want `this dispatch of restored\.Search fails, since encoding/json/v2 can't encode its field Arg\.Value of type func\(\): take the field Arg out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Payload{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Payload{Data: sql.DBStats{}}) // want `this dispatch of restored\.Payload fails, since encoding/json/v2 can't encode its field Data\.WaitDuration of type time\.Duration: take the field Data out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Search{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Search{Arg: sql.NamedArg{Name: "a", Value: time.Second}}) // want `this dispatch of restored\.Search fails, since encoding/json/v2 can't encode its field Arg\.Value of type time\.Duration: use an int64 instead, such as a number of seconds$`
		return err
	}},
	// That comes before what the worker can't decode.
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Senders: []Sender{Mail{}}, Pair: [2]Sender{Client{}, Client{}}}) // want `this dispatch of restored\.Fanout fails, since encoding/json/v2 can't encode its field Pair\[0\] of type restored\.Client \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Backup: &Route{Client{}}}) // want `this dispatch of restored\.Fanout fails, since encoding/json/v2 can't encode its field Backup\.Via of type restored\.Client \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},

	// The worker can't decode the value.
	{[]any{Table{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Table{Senders: map[string]Sender{"a": Mail{}}}) // want `the queue can't read restored\.Table back, since encoding/json/v2 can't decode its field Senders\["a"\] of type restored\.Sender, an interface with methods: declare the elements as restored\.Mail, or make the value in Handle$`
		return err
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Notify{ID: 1, Sender: Mail{From: "a"}}) // want `the queue can't read restored\.Notify back, since encoding/json/v2 can't decode its field Sender of type restored\.Sender, an interface with methods: declare the field as restored\.Mail, or make the value in Handle$`
		return err
	}},
	{[]any{&Notify{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Notify{1, (&Mail{})}) // want `the queue can't read \*restored\.Notify back, since encoding/json/v2 can't decode its field Sender of type restored\.Sender, an interface with methods: declare the field as \*restored\.Mail, or make the value in Handle$`
		return err
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		var port Port
		return queue.DispatchSync(ctx, Notify{Sender: port}) // want `the queue can't read restored\.Notify back, since encoding/json/v2 can't decode its field Sender of type restored\.Sender, an interface with methods: declare the field as restored\.Port, or make the value in Handle$`
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		pager := Pager{number: 1}
		_, err := queue.Dispatch(ctx, Notify{Sender: &pager}) // want `the queue can't read restored\.Notify back, since encoding/json/v2 can't decode its field Sender of type restored\.Sender, an interface with methods: make the value in Handle$`
		return err
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Notify{Sender: Rated{Level: 1}}) // want `the queue can't read restored\.Notify back, since encoding/json/v2 can't decode its field Sender of type restored\.Sender, an interface with methods: make the value in Handle$`
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Senders: []Sender{nil, Mail{}, Port(1)}}) // want `the queue can't read restored\.Fanout back, since encoding/json/v2 can't decode its field Senders\[1\] of type restored\.Sender, an interface with methods: make the value in Handle$`
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Senders: []Sender{Mail{}, Mail{}}}) // want `the queue can't read restored\.Fanout back, since encoding/json/v2 can't decode its field Senders\[0\] of type restored\.Sender, an interface with methods: declare the elements as restored\.Mail, or make the value in Handle$`
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Pair: [2]Sender{Mail{}}}) // want `the queue can't read restored\.Fanout back, since encoding/json/v2 can't decode its field Pair\[0\] of type restored\.Sender, an interface with methods: declare the elements as restored\.Mail, or make the value in Handle$`
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Route: Route{Via: Mail{}}}) // want `the queue can't read restored\.Fanout back, since encoding/json/v2 can't decode its field Route\.Via of type restored\.Sender, an interface with methods: declare the field as restored\.Mail, or make the value in Handle$`
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Backup: &Route{Mail{}}}) // want `the queue can't read restored\.Fanout back, since encoding/json/v2 can't decode its field Backup\.Via of type restored\.Sender, an interface with methods: declare the field as restored\.Mail, or make the value in Handle$`
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Routes: []*Route{{Via: Mail{}}}}) // want `the queue can't read restored\.Fanout back, since encoding/json/v2 can't decode its field Routes\[0\]\.Via of type restored\.Sender, an interface with methods: declare the field as restored\.Mail, or make the value in Handle$`
		return err
	}},

	// It can't decode the type.
	{[]any{Alert{}}, func(ctx context.Context) error {
		job := Alert{ID: 1}
		_, err := queue.Dispatch(ctx, job) // want `the queue can't read restored\.Alert back, since encoding/json/v2 can't decode its field Level of type restored\.Level from the text that its own method writes: give restored\.Level an UnmarshalText method$`
		return err
	}},
	{[]any{Visit{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Visit{}) // want `the queue can't read restored\.Visit back, since encoding/json/v2 can't decode its field Stop\.At of type restored\.Place from the text that its own method writes: give restored\.Place an UnmarshalText method$`
		return err
	}},
	{[]any{Vote{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Vote{}) // want `the queue can't read restored\.Vote back, since encoding/json/v2 can't decode its field Signs\[0\] of type restored\.Sign from the text that its own method writes: give restored\.Sign an UnmarshalText method$`
		return err
	}},
	{[]any{Shelf{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Shelf{}) // want `the queue can't read restored\.Shelf back, since encoding/json/v2 can't decode its field Titles of type restored\.Titles from the text that its own method writes: give restored\.Titles an UnmarshalText method$`
		return err
	}},
	{[]any{Urgent(0)}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Urgent(1)) // want `the queue can't read restored\.Urgent back, since encoding/json/v2 can't decode it from the text that its own method writes: give restored\.Urgent an UnmarshalText method$`
		return err
	}},

	// The job runs without a field.
	{[]any{Charge{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Charge{OrderID: 1, key: "a"}) // want `this dispatch of restored\.Charge loses a value, since encoding/json/v2 leaves out its field key of type string, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{&Charge{}}, func(ctx context.Context) error {
		key := "a"
		_, err := queue.Dispatch(ctx, &Charge{1, key}) // want `this dispatch of \*restored\.Charge loses a value, since encoding/json/v2 leaves out its field key of type string, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Invoice{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Invoice{key: "a"}) // want `this dispatch of restored\.Invoice loses a value, since encoding/json/v2 leaves out its field key of type string, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Invoice{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Invoice{Charge: Charge{key: "a"}, key: "b"}) // want `this dispatch of restored\.Invoice loses a value, since encoding/json/v2 leaves out its field Charge\.key of type string, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Invoice{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Invoice{Rows: []Charge{{OrderID: 1}, {key: "a"}}}) // want `this dispatch of restored\.Invoice loses a value, since encoding/json/v2 leaves out its field Rows\[1\]\.key of type string, which isn't exported: export the field, or set it in Handle$`
		return err
	}},

	{[]any{Basket{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Basket{ID: 1, items: []string{"a"}}) // want `this dispatch of restored\.Basket loses a value, since encoding/json/v2 leaves out its field items of type \[\]string, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, wait: time.Second}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field wait of type time\.Duration, which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, waits: []time.Duration{1}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field waits of type \[\]time\.Duration, which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, client: &Client{}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field client of type \*restored\.Client, which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, then: work}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field then of type func\(\), which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, sender: Mail{}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field sender of type restored\.Sender, which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, levels: map[string]Level{"a": 1}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field levels of type map\[string\]restored\.Level, which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, read: Read{ID: 1}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field read of type restored\.Read, which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, visit: Visit{struct{ At Place }{Place{X: 1}}}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field visit of type restored\.Visit, which isn't exported: set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, data: 0}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field data of type interface \{\}, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, tree: Tree{nil}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field tree of type restored\.Tree, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, pair: [2]bool{false, true}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field pair of type \[2\]bool, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, place: Spot{Y: 1}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field place of type restored\.Spot, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, rows: []bool{false}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field rows of type \[\]bool, which isn't exported: export the field, or set it in Handle$`
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 1, spots: [1]*Spot{{}}}) // want `this dispatch of restored\.Closed loses a value, since encoding/json/v2 leaves out its field spots of type \[1\]\*restored\.Spot, which isn't exported: export the field, or set it in Handle$`
		return err
	}},

	// These are callbacks, whose errors the queue logs.
	{[]any{Broken{}, Escalate{}}, func(ctx context.Context) error {
		_, err := queue.NewChain(Broken{}).Catch(Escalate{Sender: Client{}}).Dispatch(ctx) // want `this dispatch with the callback restored\.Escalate fails, since encoding/json/v2 can't encode its field Sender of type restored\.Client \(Go struct has no exported fields\): take the field out, or tag it json:"-" to keep it out of the JSON$`
		return err
	}},
	{[]any{Broken{}, Escalate{}}, func(ctx context.Context) error {
		_, err := queue.NewChain(Broken{}).Catch(Escalate{Sender: Mail{}, key: "a"}).Dispatch(ctx) // want `the queue can't read the callback restored\.Escalate back, since encoding/json/v2 can't decode its field Sender of type restored\.Sender, an interface with methods: declare the field as restored\.Mail, or make the value in the callback's method$`
		return err
	}},
	{[]any{Broken{}, Escalate{}}, func(ctx context.Context) error {
		_, err := queue.NewChain(Broken{}).Catch(Escalate{key: "a"}).Dispatch(ctx) // want `this dispatch with the callback restored\.Escalate loses a value, since encoding/json/v2 leaves out its field key of type string, which isn't exported: export the field, or set it in the callback's method$`
		return err
	}},

	// The framework runs these.
	{[]any{Notify{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Notify{ID: 1, Sender: nil})
		return err
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		var mail *Mail
		_, err := queue.Dispatch(ctx, Notify{Sender: mail})
		return err
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		var sender Sender
		_, err := queue.Dispatch(ctx, Notify{Sender: sender})
		return err
	}},
	{[]any{Notify{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Notify{Sender: Silence{}})
		return err
	}},
	{[]any{Payload{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Payload{Data: Mail{From: "a"}, Rest: []any{Port(1), nil}})
		return err
	}},
	{[]any{Optional{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Optional{Hidden: Mail{}})
		return err
	}},
	{[]any{Fanout{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fanout{Senders: []Sender{nil}, Backup: &Route{}, Routes: []*Route{nil, {}}})
		return err
	}},
	{[]any{Loose{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Loose{Word: "a"})
		return err
	}},
	{[]any{Routed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Routed{ID: 1, queue: "slow"})
		return err
	}},
	{[]any{Unique{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Unique{ID: 1, key: "a"})
		return err
	}},
	{[]any{Debounced{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Debounced{ID: 1, key: "a"})
		return err
	}},
	{[]any{Closed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Closed{ID: 2, pair: [2]bool{false, 1: false}, place: Spot{X: 0}, rows: []bool{}, spots: [1]*Spot{nil}})
		return err
	}},
	{[]any{&Free{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Free{ID: 1, key: "", on: false, count: 0, next: nil, lock: sync.Mutex{}, kept: "a"})
		return err
	}},
	{[]any{Sealed{}}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Sealed{OrderID: 1, key: "a"})
		return err
	}},
}
