// Package typed holds output types and tool inputs whose enums no value passes, for
// the analyzer aischema. The wants are its words, since the framework names a value and
// not the tag.
package typed

import (
	"context"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/numeric"

	"example.com/app/ai/typed/foreign"
)

// A Case gives the framework the answers that set the field, and runs one.
type Case struct {
	Answers []string
	Run     func(ctx context.Context) error
}

// Level is a number.
type Level int

type number struct {
	Level Level `json:"level" ai:"enum=1|2|3"`
}

type flag struct {
	Ok *bool `json:"ok" ai:"enum=true"`
}

type list struct {
	Tags []string `json:"tags" ai:"required,enum=a|b"`
}

type spaced struct {
	Status string `json:"status" ai:"enum=open | closed"`
}

type Embedded struct {
	Count float64 `json:"count" ai:"enum=1"`
}

type outer struct {
	Embedded
}

type nested struct {
	Rows []struct {
		Size [2]int `json:"size" ai:"enum=1"`
	} `json:"rows"`
}

type meta struct {
	Extra map[string]string `json:"extra" ai:"enum=a"`
	Inner struct{}          `json:"inner" ai:"enum=a"`
}

// Base has a level that a later field of the same name takes the place of, or not.
type Base struct {
	Level int `json:"level" ai:"enum=1|2"`
}

type later struct {
	Base
	Level string `json:"level" ai:"enum=a|b"`
}

// Ranked has an enum inside the value that a later field takes the place of.
type Ranked struct {
	Level struct {
		Rank int `json:"rank" ai:"enum=1"`
	} `json:"level"`
}

type laterPlain struct {
	Ranked
	Level string `json:"level,omitempty"`
}

type earlier struct {
	Level string `json:"level" ai:"enum=a|b"`
	Base
}

// Size has a Schema that ai never calls, and the others are like it.
type Size int

// Schema isn't that of ai.SchemaProvider.
func (Size) Schema() string { return "size" }

// Width has a Schema with a parameter.
type Width int

// Schema isn't that of ai.SchemaProvider.
func (Width) Schema(int) ai.Schema { return ai.Schema{} }

type sized struct {
	Size  Size  `json:"size" ai:"enum=1"`
	Width Width `json:"width" ai:"enum=1"`
}

// Points is a number that is read from text.
type Points int

// UnmarshalText reads points.
func (*Points) UnmarshalText([]byte) error { return nil }

type read struct {
	Price  numeric.Decimal            `json:"price" ai:"enum=1.5"`
	Points Points                     `json:"points" ai:"enum=1"`
	Lines  map[string]numeric.Decimal `json:"lines" ai:"enum=1"`
	Wait   time.Duration              `json:"wait" ai:"enum=1"`
	Rows   [][]string                 `json:"rows" ai:"enum=a"`
	Prices []numeric.Decimal          `json:"prices" ai:"enum=1"`
	Fixed  [1]*numeric.Decimal        `json:"fixed" ai:"enum=1"`
	Order  struct {
		Total *numeric.Decimal `json:"total"`
	} `json:"order" ai:"enum=1"`
	Tree branch `json:"branch" ai:"enum=1"`
}

type branch struct {
	Name string   `json:"name"`
	Next []branch `json:"next"`
}

type orderInput struct {
	Level int `json:"level" ai:"enum=1|2"`
}

// Boxed has a field of any type, whose tag every instantiation has.
type Boxed[T any] struct {
	Item  T   `json:"item" ai:"enum=1"`
	Items []T `json:"items"`
	Level int `json:"level"`
}

// Labeled has values with a space.
type Labeled[T any] struct {
	Item T `json:"item" ai:"enum=a |b"`
}

func run[T any](ctx context.Context) error {
	_, err := ai.AgentOf[T]("typed").Prompt("q").Run(ctx)

	return err
}

// Refused each give a type whose enum no answer passes.
var Refused = []Case{
	{[]string{`{"score":1}`, `{"score":"1"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[foreign.Rated]("typed").Prompt("q").Run(ctx) // want `every answer that sets Rated\.Score is refused, since the values of an enum are strings and Score has the type example\.com/app/ai/typed/foreign\.Score: use min and max in place of the enum, or make Score a string`

		return err
	}},
	{[]string{`{"level":1}`, `{"level":"1"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[number]("typed").Prompt("q").Run(ctx) // want `every answer that sets number\.Level is refused, since the values of an enum are strings and Level has the type Level: use min and max in place of the enum, or make Level a string`

		return err
	}},
	{[]string{`{"ok":true}`, `{"ok":"true"}`}, func(ctx context.Context) error {
		_, err := ai.Structured[*flag]("q").Run(ctx) // want `every answer that sets flag\.Ok is refused, since the values of an enum are strings and Ok has the type bool: remove the enum`

		return err
	}},
	{[]string{`{"tags":["a"]}`, `{"tags":"a"}`}, func(ctx context.Context) error {
		_, err := ai.Output[list](ai.Prompt("q")).Run(ctx) // want `every answer that sets list\.Tags is refused, since the values of an enum are strings and Tags has the type \[\]string: move the enum to a type of the item's own with a Schema method`

		return err
	}},
	{[]string{`{"status":"open"}`, `{"status":"closed"}`}, func(ctx context.Context) error {
		_, err := ai.WithOutput[spaced](ai.Agent("typed")).Prompt("q").Run(ctx) // want `the enum of spaced\.Status allows "open " and " closed", since ai splits it at \| without trimming: remove the spaces around each \|`

		return err
	}},
	{[]string{`{"count":1}`, `{"count":"1"}`}, func(ctx context.Context) error {
		_, err := ai.Agent("typed").Output[outer]().Prompt("q").Run(ctx) // want `every answer that sets Embedded\.Count is refused, since the values of an enum are strings and Count has the type float64: use min and max in place of the enum, or make Count a string`

		return err
	}},
	{[]string{`{"rows":[{"size":[1,1]}]}`}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Output[nested]().Run(ctx) // want `every answer that sets Size is refused, since the values of an enum are strings and Size has the type \[2\]int: move the enum to a type of the item's own with a Schema method`

		return err
	}},
	{[]string{`{"extra":{},"inner":{}}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[meta]("typed").Prompt("q").Run(ctx) // want `every answer that sets meta\.Extra is refused, since the values of an enum are strings and Extra has the type map\[string\]string: remove the enum` `every answer that sets meta\.Inner is refused, since the values of an enum are strings and Inner has the type struct\{\}: remove the enum`

		return err
	}},
	{[]string{`{"size":1,"width":1}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[sized]("typed").Prompt("q").Run(ctx) // want `every answer that sets sized\.Size is refused, since the values of an enum are strings and Size has the type Size: use min and max in place of the enum, or make Size a string` `every answer that sets sized\.Width is refused, since the values of an enum are strings and Width has the type Width: use min and max in place of the enum, or make Width a string`

		return err
	}},
	{[]string{`{"level":1}`, `{"level":"a"}`, `{"level":"1"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[earlier]("typed").Prompt("q").Run(ctx) // want `every answer that sets Base\.Level is refused, since the values of an enum are strings and Level has the type int$`

		return err
	}},
	{[]string{`{"price":"2.5","points":1,"lines":{},"wait":1,"rows":[["a"]],"prices":["1"],"fixed":["1"],"order":{},"branch":{}}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[read]("typed").Prompt("q").Run(ctx) // want `every answer that sets read\.Price is refused, since numeric\.Decimal is read from a string, and ai asks the model for an object: make Price a string, and parse it` `every answer that sets read\.Points is refused, since Points is read from a string, and ai asks the model for a number: give Points a Schema method that returns the schema of a string` `every answer that sets read\.Lines is refused, since the values of an enum are strings and Lines has the type map\[string\]go\.laravel\.com/numeric\.Decimal$` `every answer that sets read\.Wait is refused, since the values of an enum are strings and Wait has the type time\.Duration$` `every answer that sets read\.Rows is refused, since the values of an enum are strings and Rows has the type \[\]\[\]string$` `every answer that puts a value in read\.Prices is refused, since numeric\.Decimal is read from a string, and ai asks the model for an object` `every answer that puts a value in read\.Fixed is refused, since numeric\.Decimal is read from a string, and ai asks the model for an object` `every answer that sets read\.Order is refused, since the values of an enum are strings and Order has the type struct\{Total \*go\.laravel\.com/numeric\.Decimal "json:\\"total\\""\}$` `every answer that sets read\.Tree is refused, since the values of an enum are strings and Tree has the type branch: remove the enum`

		return err
	}},
}

// Instantiated each fill in the type of a field, which has no fix of its own.
var Instantiated = []Case{
	{[]string{`{"item":1,"items":[1],"level":1}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[Boxed[int]]("typed").Prompt("q").Run(ctx) // want `every answer that sets Boxed\.Item is refused, since the values of an enum are strings and Item has the type int$`

		return err
	}},
	{[]string{`{"item":"a"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[Labeled[string]]("typed").Prompt("q").Run(ctx) // want `the enum of Labeled\.Item allows "a ", since ai splits it at \| without trimming$`

		return err
	}},
	{[]string{`{"item":"1","items":["1"],"level":1}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[Boxed[string]]("typed").Prompt("q").Run(ctx)

		return err
	}},
}

func order(context.Context, orderInput) (string, error) { return "ok", nil }

// Tools each give an agent a tool whose input has an enum that no arguments pass. The
// answers are the arguments of the call.
var Tools = []struct {
	Answers []string
	Give    func(agent ai.Definition[string]) ai.Definition[string]
}{
	{[]string{`{"level":1}`, `{"level":"1"}`}, func(agent ai.Definition[string]) ai.Definition[string] {
		return agent.Tools(ai.Function("order", "Orders.", order)) // want `every answer that sets orderInput\.Level is refused, since the values of an enum are strings and Level has the type int: use min and max in place of the enum, or make Level a string`
	}},
	{[]string{`{"level":1}`, `{"level":"1"}`}, func(agent ai.Definition[string]) ai.Definition[string] {
		return agent.Tools(ai.Function[orderInput, string]("order", "Orders.", order)) // want `every answer that sets orderInput\.Level is refused, since the values of an enum are strings and Level has the type int: use min and max in place of the enum, or make Level a string`
	}},
}

// Color gives its own schema.
type Color int

// UnmarshalText reads a color.
func (*Color) UnmarshalText([]byte) error { return nil }

// Schema gives the schema of a color.
func (Color) Schema() ai.Schema { return ai.Schema{Raw: map[string]any{"type": "string"}} }

// Shade gives its own schema by its pointer.
type Shade []string

// UnmarshalText reads a shade.
func (*Shade) UnmarshalText([]byte) error { return nil }

// Schema gives the schema of a shade.
func (*Shade) Schema() ai.Schema { return ai.Schema{Raw: map[string]any{"type": "string"}} }

type hidden struct {
	Count int `json:"count" ai:"enum=1"`
}

// Ignored is left out of the schema where it is embedded.
type Ignored struct {
	Count int `json:"count" ai:"enum=1"`
}

type kept struct {
	Ignored `json:"-"`
	Name    string    `json:"name" ai:"enum=a|b"`
	Pointer **string  `json:"pointer" ai:"enum=a"`
	Bytes   []byte    `json:"bytes" ai:"enum=YQ=="`
	At      time.Time `json:"at" ai:"enum=2026-01-02T03:04:05Z"`
	Any     any       `json:"any" ai:"enum=a"`
	Color   *Color    `json:"color" ai:"enum=a"`
	Shade   Shade     `json:"shade" ai:"enum=a"`
	Skipped int       `json:"-" ai:"enum=1"`
	private int       `ai:"enum=1"`
	hidden
	Self  *kept            `json:"self"`
	Byte  []uint8          `json:"byte" ai:"min_len=1, max_len=9,,min=1,max=2,pattern=Y,required"`
	Empty string           `json:"empty" ai:""`
	Tree  nodes            `json:"tree"`
	By    map[string]Color `json:"by"`
}

type node struct {
	Kids nodes `json:"kids"`
}

type nodes []node

// Rank gives the values of its enum as JSON decodes them.
type Rank int

// Schema gives the schema of a rank.
func (Rank) Schema() ai.Schema {
	return ai.Schema{Raw: map[string]any{"type": "integer", "enum": []any{1.0, 2.0}}}
}

// Agreed is always true.
type Agreed bool

// Schema gives the schema of a consent.
func (Agreed) Schema() ai.Schema {
	return ai.Schema{Raw: map[string]any{"type": "boolean", "enum": []any{true}}}
}

// Label is one of two words.
type Label string

// Schema gives the schema of a label.
func (Label) Schema() ai.Schema {
	return ai.Schema{Raw: map[string]any{"type": "string", "enum": []any{"a", "b"}}}
}

// fixed has each fix that the reports give.
type fixed struct {
	Ranks  []Rank            `json:"ranks"`
	Agreed []Agreed          `json:"agreed"`
	Labels [1]Label          `json:"labels"`
	Level  int               `json:"level" ai:"min=1,max=3"`
	Text   string            `json:"text" ai:"enum=1|2|3"`
	Ok     bool              `json:"ok"`
	Extra  map[string]string `json:"extra"`
	Status string            `json:"status" ai:"enum=open|closed"`
}

// Passing have enums that an answer can pass.
var Passing = []Case{
	{[]string{`{"name":"a","pointer":"a","bytes":"YQ==","at":"2026-01-02T03:04:05Z","any":"a","color":"a","shade":"a","byte":"YQ==","empty":"","tree":[],"by":{}}`}, func(ctx context.Context) error {
		return run[kept](ctx)
	}},
	{[]string{`{"name":"a","pointer":"a","bytes":"YQ==","at":"2026-01-02T03:04:05Z","any":"a","color":"a","shade":"a","byte":"YQ==","empty":"","tree":[],"by":{}}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[kept]("typed").Prompt("q").Run(ctx)

		return err
	}},
	{[]string{`{"ranks":[1,2],"agreed":[true],"labels":["a"],"level":2,"text":"1","ok":false,"extra":{"a":"b"},"status":"open"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[fixed]("typed").Prompt("q").Run(ctx)

		return err
	}},
	// The later field of a name takes the place of the earlier one.
	{[]string{`{"level":"a"}`, `{"level":"b"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[later]("typed").Prompt("q").Run(ctx)

		return err
	}},
	{[]string{`{"level":"a"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[laterPlain]("typed").Prompt("q").Run(ctx)

		return err
	}},
}

type wrong struct {
	Level int `ai:"enum=1"`
	Bad   int `ai:"nope"`
}

type badEnum struct {
	Level int `ai:"enum="`
}

type badPattern struct {
	Level int    `ai:"enum=1"`
	Name  string `ai:"pattern=("`
}

type badMin struct {
	Level int `ai:"enum=1,min=a"`
}

type badLen struct {
	Level int `ai:"enum=1,max_len=-1"`
}

type channel struct {
	Level int `ai:"enum=1"`
	C     chan int
}

type keyed struct {
	Level int `ai:"enum=1"`
	M     map[int]string
}

type ring []ring

type endless struct {
	Level int `ai:"enum=1"`
	Ring  ring
}

type self struct {
	*Self
	Level int `ai:"enum=1"`
}

// Self holds itself.
type Self struct{ *Self }

type box[T any] struct {
	Item  T   `json:"item"`
	Level int `json:"level" ai:"enum=1"`
}

type nilColors struct {
	Level  int      `ai:"enum=1"`
	Colors []*Color `json:"colors"`
}

// Panicking have a tag or a type that the framework panics on when it makes the agent,
// which is a clear report already. A type that holds a type parameter isn't known.
func Panicking[T any]() {
	_ = ai.AgentOf[wrong]
	_ = func() { ai.AgentOf[wrong]("typed") }
	_ = func() { ai.AgentOf[badEnum]("typed") }
	_ = func() { ai.AgentOf[badPattern]("typed") }
	_ = func() { ai.AgentOf[badMin]("typed") }
	_ = func() { ai.AgentOf[badLen]("typed") }
	_ = func() { ai.AgentOf[channel]("typed") }
	_ = func() { ai.AgentOf[keyed]("typed") }
	_ = func() { ai.AgentOf[endless]("typed") }
	_ = func() { ai.AgentOf[self]("typed") }
	_ = func() { ai.AgentOf[uintptr]("typed") }
	_ = func(made func()) { made() }
	_ = func() { ai.AgentOf[nilColors]("typed") }
	_ = func() { ai.AgentOf[[]chan int]("typed") }
	ai.AgentOf[T]("typed")
	ai.AgentOf[box[T]]("typed")
	ai.AgentOf[[]T]("typed")
	// SchemaOf only makes the schema, which the caller may change.
	_, _ = ai.SchemaOf[number]()
}
