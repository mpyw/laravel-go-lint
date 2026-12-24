// Package shapes holds the types that TestFindAgreesWithJSON gives to both sides. A
// type called Missed, with a number, fails to encode for a tag or an embedded type
// that Find doesn't read, before it comes to a field that Find knows. Find is silent
// on it.
package shapes

import (
	"encoding/json/jsontext"
	"sync"
	"time"
	"unsafe"
)

type (
	Text       string
	Flags      []bool
	Pair       [2]int
	Bytes      [4]byte
	Seconds    time.Duration
	Then       func()
	Pipe       chan int
	Empty      struct{}
	Hidden     struct{ id int }
	Lock       struct{ Mu sync.Mutex }
	Wait       struct{ For time.Duration }
	Alias      = Wait
	Memory     struct{ At unsafe.Pointer }
	Wave       struct{ Height complex64 }
	Box[T any] struct{ Value T }
	Boxed      struct{ Box Box[time.Duration] }
	Waits      [2]time.Duration
	Rows       [2][3]Wait
	None       [0]time.Duration
	Stamped    struct{ At time.Time }
	Raw        struct{ Value jsontext.Value }
	Anonymous  struct {
		Inner struct{ hidden func() }
	}

	Maybe struct {
		Pointer *time.Duration
		List    []func()
		Map     map[string]chan int
		Any     any
		Error   error
	}
	Zero struct {
		Wait time.Duration `json:",omitzero"`
	}
	String struct {
		Wait time.Duration `json:"wait,string"`
	}
	StringThen struct {
		Then func() `json:",string"`
	}
	StringBool struct {
		A    bool `json:"a,string"`
		Then func()
	}
	StringTime struct {
		A    time.Time `json:",omitempty,string"`
		Then func()
	}
	StringBoolZero struct {
		A    bool `json:",omitzero,string"`
		Then func()
	}
	StringBoolEmpty struct {
		A    bool `json:",omitempty,string"`
		Then func()
	}
	StringText struct {
		A    Text `json:",string"`
		Then func()
	}
	StringTextEmpty struct {
		A    string `json:",omitempty,string"`
		Then func()
	}
	StringStruct struct {
		A    Wait `json:",omitempty,string"`
		Then func()
	}
	StringRow struct {
		A    [1]func() `json:",omitempty,string"`
		Then func()
	}
	StringNone struct {
		A    [0]int `json:",string"`
		Then func()
	}
	StringNoneEmpty struct {
		A    [0]int `json:",omitempty,string"`
		Then func()
	}
	StringList struct {
		A    []int `json:",string"`
		Then func()
	}
	StringListEmpty struct {
		A    []int `json:",omitempty,string"`
		Then func()
	}
	StringMap struct {
		A    map[string]int `json:",string"`
		Then func()
	}
	StringAny struct {
		A    any `json:",string"`
		Then func()
	}
	StringAnyEmpty struct {
		A    any `json:",omitempty,string"`
		Then func()
	}
	StringNumber struct {
		A    float64 `json:",string"`
		Then func()
	}
	StringPointer struct {
		A    *bool `json:",string"`
		Then func()
	}
	StringItself struct {
		A    ByText `json:",string"`
		Then func()
	}
	StringInside struct {
		In  Quoted[bool]
		For time.Duration
	}
	Quoted[T any] struct {
		Value T `json:",string"`
	}
	StringZero struct {
		Wait time.Duration `json:",omitzero,string"`
	}
	Omitted struct {
		Wait time.Duration `json:",omitempty"`
	}
	OmittedRow struct {
		Waits [1]time.Duration `json:",omitempty"`
	}
	OmittedNone struct {
		Waits [0]time.Duration `json:",omitempty"`
	}
	Dash struct {
		ID   int
		Then func() `json:"-"`
	}
	OnlyDash struct {
		id   int
		Then func() `json:"-"`
	}
	Inline struct {
		Base `json:",inline"`
		Wait Wait `json:"wait,inline"`
	}

	Base  struct{ Name string }
	Bases struct {
		Base
		ID int
	}
	EmbedWait    struct{ Wait }
	EmbedPointer struct{ *Wait }
	EmbedHidden  struct{ *Hidden }
	EmbedNamed   struct {
		Wait `json:"wait"`
	}
	EmbedTag struct {
		Base `json:",embed"`
	}
	EmbedOption struct {
		Base `json:",omitempty"`
	}
	EmbedText struct{ Text }
	EmbedAny  struct{ error }
	EmbedDash struct {
		Text `json:"-"`
	}
	EmbedNamedText struct {
		Text `json:"text"`
	}
	EmbedLower      struct{ lower }
	EmbedLowerNamed struct {
		lower `json:"b"`
	}
	EmbedLowerPointer struct {
		*lower `json:"b"`
	}
	EmbedLowerZero struct {
		lower `json:"b,omitzero"`
	}
	EmbedLowerText struct {
		lower2 `json:"b"`
	}
	lower2    int
	lower     struct{ Wait time.Duration }
	EmbedSelf struct {
		*EmbedSelf
		For time.Duration
	}

	// An embedded struct may embed another, whose fields count too.
	EmbedDeep        struct{ Left }
	EmbedDeepPointer struct{ *Left }
	// Its fields come before the later ones of the struct around it.
	EmbedFirst struct {
		Wait
		Then func()
	}

	// The fields of a deeper struct give way.
	Hides struct {
		Wait
		For int
	}
	// The one that a tag names stays, and the other gives way.
	HidesUntagged struct {
		Wait
		Tagged
	}
	Tagged struct {
		Name string `json:"For"`
	}
	KeepsTagged struct {
		Base
		WaitNamed
	}
	WaitNamed struct {
		Wait time.Duration `json:"Name"`
	}
	// Two of one depth hide each other.
	Both struct {
		Wait
		Other
	}
	Other struct{ For time.Duration }
	// A struct that is embedded twice hides its own fields.
	Diamond struct {
		Left
		Right
	}
	Left  struct{ Wait }
	Right struct{ Wait }
	// Three of one name, of which none is alone.
	Third struct {
		WaitNamed
		AlsoNamed
		Base
	}
	AlsoNamed struct {
		Wait time.Duration `json:"Name"`
	}

	Twice struct {
		A int `json:"x"`
		B int `json:"x"`
	}
	TwiceByName struct {
		A int
		B int `json:"A"`
	}
	TwiceWithWait struct {
		Wait time.Duration
		A    int
		B    int `json:"A"`
	}
	Unexported struct {
		ID    int
		token string `json:"token"`
	}
	UnexportedEmpty struct {
		ID    int
		token string `json:""`
	}
	UnexportedDash struct {
		ID    int
		token string `json:"-"`
	}
	Format struct {
		At time.Time `json:"at,format:RFC3339"`
	}
	FormatQuoted struct {
		At time.Time `json:",omitzero,format:'2006-01-02'"`
	}
	FormatWait struct {
		Wait time.Duration `json:",format:nano"`
	}
	FormatLater struct {
		First Format2
		Wait  time.Duration
	}
	Format2 struct {
		One time.Time `json:",format:RFC3339"`
		Two time.Time `json:",format:RFC1123"`
	}
	FormatDeep struct {
		Name string
		*FormatInner
	}
	FormatInner struct {
		At time.Time `json:",format:RFC3339"`
	}
	FormatAndTwice struct {
		At time.Time `json:"x,format:RFC3339"`
		B  int       `json:"x"`
	}
	Case struct {
		ID int `json:"id,case:ignore,string,somebody_elses"`
	}
	Strict struct {
		ID int `json:",case:strict"`
	}
	NoTag struct {
		ID int `db:"id"`
	}

	ByText    struct{ wait time.Duration }
	ByJSON    struct{ Then func() }
	ByTo      struct{ Then func() }
	ByAppend  struct{ Then func() }
	ByPointer struct{ Then func() }
	Marshals  struct {
		A ByText
		B ByJSON
		C ByTo
		D ByAppend
		E ByPointer
		F [2]ByPointer
	}
	Promoted struct {
		time.Time
		Then func()
	}
	ReadsOnly struct{ Name string }
)

func (ByText) MarshalText() ([]byte, error)          { return nil, nil }
func (ByJSON) MarshalJSON() ([]byte, error)          { return []byte("1"), nil }
func (ByTo) MarshalJSONTo(e *jsontext.Encoder) error { return e.WriteToken(jsontext.Int(1)) }
func (ByAppend) AppendText(b []byte) ([]byte, error) { return b, nil }
func (*ByPointer) MarshalJSON() ([]byte, error)      { return []byte("1"), nil }
func (*ReadsOnly) UnmarshalText([]byte) error        { return nil }

type (
	Missed1 struct {
		A    int `json:"a, omitempty"`
		Then func()
	}
	Missed2 struct {
		A int `json:"a,"`
	}
	Missed3 struct {
		A    int `json:"a,omitEmpty"`
		Then func()
	}
	Missed4 struct {
		A    int `json:"'a'"`
		Then func()
	}
	Missed5 struct {
		A    int `json:",omitzero,omitzero"`
		Then func()
	}
	Missed6 struct {
		A int `json:",case:ignore,case:strict"`
	}
	Missed7 struct {
		At time.Time `json:",format:RFC3339,omitzero"`
	}
	Missed8 struct {
		A int `json:",case"`
	}
	Missed10 struct {
		A    int `json:"a\xff"`
		Then func()
	}
	Missed11 struct {
		A    int `json:",embed"`
		Then func()
	}
	Missed12 struct {
		ReadsOnly
		A    int
		Then func()
	}
	Missed13 struct {
		byText  `json:"x"`
		ByText2 `json:"y"`
		Then    func()
	}
	byText   struct{ Name string }
	Missed17 struct {
		readsOnly `json:"x"`
		Then      func()
	}
	readsOnly struct{ Name string }
	Missed18  struct {
		zeroer `json:"x,omitzero"`
		Then   func()
	}
	zeroer struct{ Name string }
	// The method is of no matter without the option.
	Zeroer struct {
		zeroer `json:"x"`
		Then   func()
	}
	Missed14 struct {
		ByText
		ByText2
	}
	ByText2  struct{ wait time.Duration }
	Missed15 struct {
		Base `json:"base,embed"`
		Then func()
	}
)

func (ByText2) MarshalText() ([]byte, error)  { return nil, nil }
func (byText) MarshalText() ([]byte, error)   { return nil, nil }
func (*readsOnly) UnmarshalText([]byte) error { return nil }
func (zeroer) IsZero() bool                   { return true }
