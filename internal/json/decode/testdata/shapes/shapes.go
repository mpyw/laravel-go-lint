// Package shapes holds the types that TestFindAgreesWithJSON gives to both sides. Each
// one encodes. A type called Missed never decodes, for a method that Find doesn't read.
package shapes

import (
	"encoding/json/jsontext"
	"strconv"
	"time"
)

// These write text, and have no method to read it.
type (
	Level  int
	Rate   float64
	Sign   bool
	Place  struct{ X, Y int }
	Titles []string
	Pair   [2]int
	Names  map[string]int
	Then   func()
	// A Blank writes nothing, which omitempty leaves out.
	Blank int
	// The text of these is what json.Unmarshal takes for them.
	Word string
	Blob []byte
	Hash [2]byte
)

func (l Level) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(int(l))), nil }
func (Rate) MarshalText() ([]byte, error)    { return []byte("1.5"), nil }
func (Sign) AppendText(text []byte) ([]byte, error) {
	return append(text, "true"...), nil
}
func (*Place) MarshalText() ([]byte, error)  { return []byte("{}"), nil }
func (*Titles) MarshalText() ([]byte, error) { return []byte("[]"), nil }
func (Pair) MarshalText() ([]byte, error)    { return []byte("[1,2]"), nil }
func (Names) MarshalText() ([]byte, error)   { return []byte("{}"), nil }
func (Then) MarshalText() ([]byte, error)    { return []byte("null"), nil }
func (Blank) MarshalText() ([]byte, error)   { return nil, nil }
func (w Word) MarshalText() ([]byte, error)  { return []byte(w), nil }
func (Blob) MarshalText() ([]byte, error)    { return []byte("aGk="), nil }
func (Hash) MarshalText() ([]byte, error)    { return []byte("aGk="), nil }

// These read what they write.
type (
	ReadsText int
	ReadsJSON int
	ReadsFrom int
)

func (ReadsText) MarshalText() ([]byte, error) { return []byte("x"), nil }
func (*ReadsText) UnmarshalText([]byte) error  { return nil }
func (ReadsJSON) MarshalText() ([]byte, error) { return []byte("x"), nil }
func (*ReadsJSON) UnmarshalJSON([]byte) error  { return nil }
func (ReadsFrom) MarshalText() ([]byte, error) { return []byte("x"), nil }
func (*ReadsFrom) UnmarshalJSONFrom(d *jsontext.Decoder) error {
	return d.SkipValue()
}

// These have a method to read themselves only, which gets what their fields would.
type (
	OnlyReadsJSON struct{ Level Level }
	OnlyReadsFrom struct{ Level Level }
	MissedText    struct{ Level Level }
)

func (*OnlyReadsJSON) UnmarshalJSON([]byte) error { return nil }
func (*OnlyReadsFrom) UnmarshalJSONFrom(d *jsontext.Decoder) error {
	return d.SkipValue()
}
func (*MissedText) UnmarshalText([]byte) error { return nil }

// These write JSON, although they have a method for text.
type (
	WritesJSON int
	WritesTo   int
)

func (WritesJSON) MarshalText() ([]byte, error)          { return []byte("x"), nil }
func (WritesJSON) MarshalJSON() ([]byte, error)          { return []byte("1"), nil }
func (WritesTo) MarshalText() ([]byte, error)            { return []byte("x"), nil }
func (WritesTo) MarshalJSONTo(e *jsontext.Encoder) error { return e.WriteToken(jsontext.Int(1)) }

// The method of these has another signature, so nothing calls it.
type (
	OtherText   int
	OtherAppend int
)

func (OtherText) MarshalText() []byte           { return nil }
func (OtherAppend) AppendText() ([]byte, error) { return nil, nil }

type (
	Sender     interface{ Send() error }
	Box[T any] struct{ Value T }

	Plain struct {
		At     time.Time
		Name   string
		Sender Sender
	}
	Inside  struct{ In struct{ At Place } }
	Row     struct{ Levels [2]Level }
	NoRow   struct{ Levels [0]Level }
	Boxed   struct{ Box Box[Level] }
	Pointer struct{ Level *Level }
	Listed  struct {
		Levels []Level
		By     map[string]Level
	}
	Zero struct {
		Level Level `json:",omitzero"`
	}
	Empty struct {
		Blank Blank `json:",omitempty"`
	}
	Quoted struct {
		Level Level `json:",string"`
	}
	Dash struct {
		Level Level `json:"-"`
		ID    int
	}
	Base         struct{ Level Level }
	Embed        struct{ Base }
	EmbedPointer struct{ *Base }
	Hides        struct {
		Base
		Level int
	}
	Second struct {
		Name string
		Sign Sign
		At   Place
	}
)
