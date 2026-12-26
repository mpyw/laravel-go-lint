package typed

import (
	"context"
	"strconv"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/ai"
	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Stars is a number that is read from text.
type Stars int

// UnmarshalText reads the stars.
func (s *Stars) UnmarshalText(text []byte) error {
	n, err := strconv.Atoi(string(text))
	*s = Stars(n)

	return err
}

// Switch is a bool that is read from text.
type Switch bool

// UnmarshalText reads the switch.
func (s *Switch) UnmarshalText(text []byte) error {
	*s = string(text) == "on"

	return nil
}

// Path is a list that is read from text.
type Path []string

// UnmarshalText splits the path.
func (p *Path) UnmarshalText(text []byte) error {
	*p = strings.Split(string(text), "/")

	return nil
}

// Raw is a list of bytes, which the schema asks for as a string.
type Raw []byte

// UnmarshalText takes the text.
func (r *Raw) UnmarshalText(text []byte) error {
	*r = append((*r)[:0], text...)

	return nil
}

// Code is a text that reads itself.
type Code string

// UnmarshalText takes the text.
func (c *Code) UnmarshalText(text []byte) error {
	*c = Code(text)

	return nil
}

// Loose reads any JSON.
type Loose struct{ Text string }

// UnmarshalJSON takes anything.
func (*Loose) UnmarshalJSON([]byte) error { return nil }

// UnmarshalText takes the text.
func (l *Loose) UnmarshalText(text []byte) error {
	l.Text = string(text)

	return nil
}

// Money gives the schema of a string.
type Money struct{ Cents int64 }

// UnmarshalText reads the money.
func (m *Money) UnmarshalText(text []byte) (err error) {
	m.Cents, err = strconv.ParseInt(string(text), 10, 64)

	return err
}

// Schema asks for a string.
func (Money) Schema() ai.Schema { return ai.Schema{Raw: map[string]any{"type": "string"}} }

type invoice struct {
	Total numeric.Decimal `json:"total"`
}

type due struct {
	On date.Date `json:"on"`
}

type owned struct {
	Owner uuid.UUID `json:"owner"`
}

type review struct {
	Stars Stars `json:"stars"`
}

type setting struct {
	On Switch `json:"on"`
}

type page struct {
	Path Path `json:"path"`
}

type insisted struct {
	Total *numeric.Decimal `json:"total" ai:"required"`
}

type lines struct {
	Prices []*numeric.Decimal `json:"prices"`
}

type spread struct {
	Days [][1]date.Date `json:"days"`
}

type orderTotal struct {
	Total numeric.Decimal `json:"total"`
}

func pay(context.Context, orderTotal) (string, error) { return "ok", nil }

// Read have a field that no answer sets.
var Read = []Case{
	{[]string{`{"total":"1.5"}`, `{"total":{}}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[invoice]("typed").Prompt("q").Run(ctx) // want `every answer that sets invoice\.Total is refused, since ai asks the model for an object, which numeric\.Decimal can't read: make Total a string, and parse it`

		return err
	}},
	{[]string{`{"on":"2026-01-02"}`, `{"on":{"Year":2026,"Month":1,"Day":2}}`}, func(ctx context.Context) error {
		_, err := ai.Structured[due]("q").Run(ctx) // want `every answer that sets due\.On is refused, since ai asks the model for an object, which date\.Date can't read: make On a string, and parse it`

		return err
	}},
	{[]string{`{"owner":"0190b5a0-0000-7000-8000-000000000000"}`, `{"owner":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]}`}, func(ctx context.Context) error {
		_, err := ai.Output[owned](ai.Prompt("q")).Run(ctx) // want `every answer that sets owned\.Owner is refused, since ai asks the model for a list, which uuid\.UUID can't read: make Owner a string, and parse it`

		return err
	}},
	{[]string{`{"stars":1}`, `{"stars":"1"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[review]("typed").Prompt("q").Run(ctx) // want `every answer that sets review\.Stars is refused, since ai asks the model for a number, which Stars can't read: give Stars a Schema method that returns the schema of a string`

		return err
	}},
	{[]string{`{"on":true}`, `{"on":"on"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[setting]("typed").Prompt("q").Run(ctx) // want `every answer that sets setting\.On is refused, since ai asks the model for a boolean, which Switch can't read: give Switch a Schema method that returns the schema of a string`

		return err
	}},
	{[]string{`{"path":[]}`, `{"path":"a/b"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[page]("typed").Prompt("q").Run(ctx) // want `every answer that sets page\.Path is refused, since ai asks the model for a list, which Path can't read: give Path a Schema method that returns the schema of a string`

		return err
	}},
	{[]string{`{"total":"1"}`, `{"total":{}}`, `{"total":null}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[insisted]("typed").Prompt("q").Run(ctx) // want `every answer that sets insisted\.Total is refused, since ai asks the model for an object, which numeric\.Decimal can't read$`

		return err
	}},
	{[]string{`{"prices":["1"]}`, `{"prices":[{}]}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[lines]("typed").Prompt("q").Run(ctx) // want `every answer that puts a value in lines\.Prices is refused, since ai asks the model for an object, which numeric\.Decimal can't read`

		return err
	}},
	{[]string{`{"days":[["2026-01-02"]]}`, `{"days":[[{}]]}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[spread]("typed").Prompt("q").Run(ctx) // want `every answer that puts a value in spread\.Days is refused, since ai asks the model for an object, which date\.Date can't read`

		return err
	}},
}

// ReadTools are tools whose input no arguments set.
var ReadTools = []struct {
	Answers []string
	Give    func(agent ai.Definition[string]) ai.Definition[string]
}{
	{[]string{`{"total":"1.5"}`, `{"total":{}}`}, func(agent ai.Definition[string]) ai.Definition[string] {
		return agent.Tools(ai.Function("order", "Orders.", pay)) // want `every answer that sets orderTotal\.Total is refused, since ai asks the model for an object, which numeric\.Decimal can't read: make Total a string, and parse it`
	}},
}

type readable struct {
	Price    *numeric.Decimal `json:"price"`
	Quoted   numeric.Decimal  `json:"quoted,omitempty"`
	Zeroed   numeric.Decimal  `json:"zeroed,omitzero"`
	Optional numeric.Decimal  `json:"optional" ai:"optional"`
	At       time.Time        `json:"at"`
	Code     Code             `json:"code"`
	Raw      Raw              `json:"raw"`
	Loose    Loose            `json:"loose"`
	Money    Money            `json:"money"`
	Skipped  numeric.Decimal  `json:"-"`
}

type mapped struct {
	Totals map[string]numeric.Decimal `json:"totals"`
	Levels map[string]leveled         `json:"levels"`
	Lists  []map[string]leveled       `json:"lists"`
}

type leveled struct {
	Level int `json:"level" ai:"enum=1"`
}

// Readable have a field of a type that is read from text, which an answer sets or
// leaves out.
var Readable = []Case{
	{[]string{`{"at":"2026-01-02T03:04:05Z","code":"a","raw":"a","loose":{"Text":"a"},"money":"1"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[readable]("typed").Prompt("q").Run(ctx)

		return err
	}},
	// No value of a map is checked.
	{[]string{`{"totals":{"a":"1"},"levels":{"a":{"level":2}},"lists":[{"a":{"level":2}}]}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[mapped]("typed").Prompt("q").Run(ctx)

		return err
	}},
}
