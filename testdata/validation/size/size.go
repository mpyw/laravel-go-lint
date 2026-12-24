// Package size holds the cases of the rules that check a field's size, such as
// rule.Max and rule.GT, on a field that has none, or on two fields that are
// measured by different things, which they fail for every value. The framework
// says that the field must be greater or less, not that the rule can't work, so
// the wants are in our words. The oracle runs each case with a value of the
// size 1, 2, and 3: a rule with a want must fail all three, and one without
// must pass one and fail another.
package size

import (
	"errors"
	"io"
	"math/big"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// A Case validates a form with a rule on one field, whose value has the size n
// when it has one.
type Case = func(r *web.Request, n int) (validation.Errors, error)

// yes is a condition that the analyzer can't read.
var yes = true

type flag bool

type label string

// money reads text, so the framework takes it as one value.
type money struct{ Cents int }

// UnmarshalText reads an amount.
func (*money) UnmarshalText([]byte) error { return nil }

// cost reads text as the decimal that it embeds does, but isn't one.
type cost struct{ numeric.Decimal }

// letter reads text, and is a validation.File itself.
type letter struct{ kilobytes int }

func (*letter) UnmarshalText([]byte) error { return nil }

func (letter) Name() string { return "a.txt" }

func (l letter) Size() int64 { return int64(l.kilobytes) * 1024 }

func (letter) ContentType() string { return "text/plain" }

func (letter) Extension() string { return "txt" }

func (letter) Open() (io.ReadCloser, error) { return nil, io.EOF }

type parcel struct {
	A string `json:"a"`
	B string `json:"b"`
	C string `json:"c"`
}

// post has fields whose values made and sent fill with a size, and those that
// they compare with, whose size is 2.
type post struct {
	Active   bool      `json:"active"`
	Hidden   *bool     `json:"hidden"`
	StartsAt time.Time `json:"starts_at"`
	Due      date.Date `json:"due"`
	Title    string    `json:"title"`
	Copies   int       `json:"copies"`
	Tags     []string  `json:"tags"`
	Shipping parcel    `json:"shipping"`
	Extra    any       `json:"extra"`

	Short   string    `json:"short"`
	Least   int       `json:"least"`
	Pair    []string  `json:"pair"`
	Opens   time.Time `json:"opens"`
	Day     date.Date `json:"day"`
	Visible bool      `json:"visible"`

	Pinned  validation.Sometimes[bool]
	Flag    flag
	Address netip.Addr
	Fee     money
	Cost    cost
	EndsAt  *time.Time
	Until   validation.Sometimes[date.Date]
	Letter  letter
	Label   *label
	Rating  float32
	Count   uint8
	Price   numeric.Decimal
	Total   *numeric.Decimal
	Big     big.Int
	Bigger  *big.Int
	ID      uuid.UUID
	Slots   [2]int
	Meta    map[string]int
	Late    validation.Sometimes[*int]

	Flags  []bool
	Grid   [][]bool
	Dates  map[string]date.Date
	Words  []string
	Counts []int
	Any    []any

	Limits map[string]int
	Most   *int
	Ends   *time.Time
}

// visit has a text in a struct of another module.
type visit struct {
	Copies int
	Site   url.URL
}

// leave has a date in a text, of the day n.
type leave struct {
	From time.Time
	Till string
}

func left(n int) leave {
	return leave{From: made(2).StartsAt, Till: made(n).StartsAt.Format(time.RFC3339)}
}

// made returns a form whose values have the size n.
func made(n int) post {
	two := 2
	day := func(n int) time.Time { return time.Date(2026, time.January, n, 0, 0, 0, 0, time.UTC) }
	text := strings.Repeat("a", n)
	title, starts, opens, on := label(text), day(n), day(2), n > 1
	price := numeric.FromInt(int64(n))
	meta := map[string]int{}
	for i := range n {
		meta[strings.Repeat("a", i+1)] = i
	}

	return post{
		Active: on, Hidden: &on, StartsAt: starts, Due: date.Of(starts),
		Title: text, Copies: n, Tags: strings.Split(text, ""), Extra: n,

		Short: "aa", Least: 2, Pair: []string{"a", "a"}, Opens: opens, Day: date.Of(opens), Visible: true,

		Pinned: validation.Sometimes[bool]{Value: on, Present: true}, Flag: flag(on),
		Address: netip.MustParseAddr("::1"), Fee: money{n}, Cost: cost{price},
		EndsAt: &starts, Until: validation.Sometimes[date.Date]{Value: date.Of(starts), Present: true},
		Letter: letter{n}, Label: &title, Rating: float32(n), Count: uint8(n), Price: price, Total: &price,
		Big: *big.NewInt(int64(n)), Bigger: big.NewInt(int64(n)), ID: uuid.UUID{1}, Slots: [2]int{1, 1},
		Meta: meta, Late: validation.Sometimes[*int]{Value: &n, Present: true},

		Flags: []bool{on}, Grid: [][]bool{{on}}, Dates: map[string]date.Date{"a": date.Of(starts)},
		Words: []string{text}, Counts: []int{n}, Any: []any{n},

		Limits: map[string]int{"a": 1, "b": 2}, Most: &two, Ends: &opens,
	}
}

// sent returns the errors that a request's input has.
func sent(err error) (validation.Errors, error) {
	var input *web.InputError
	if errors.As(err, &input) {
		return input.Fields, nil
	}

	return nil, err
}

// Rules are the rules, and the ways to write one.
var Rules = []Case{
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Min(1))) // want `rule\.Min on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Max(1))) // want `rule\.Max on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Between(0, 1))) // want `rule\.Between on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Size(1))) // want `rule\.Size on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.GT(&f.Visible))) // want `rule\.GT on size\.post\.active fails for every value: it needs a size, and bool has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.GTE(&f.Visible))) // want `rule\.GTE on size\.post\.active fails for every value: it needs a size, and bool has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.LT(&f.Visible))) // want `rule\.LT on size\.post\.active fails for every value: it needs a size, and bool has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.LTE(&f.Visible))) // want `rule\.LTE on size\.post\.active fails for every value: it needs a size, and bool has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, Max(1))) // want `rule\.Max on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Max[float64](1).Message("Wrong."))) // want `rule\.Max on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Message(rule.Max(1), "Wrong."))) // want `rule\.Max on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.When(yes, rule.Max(1)))) // want `rule\.Max on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	// Another rule on the field doesn't change what the field is measured by.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Required, rule.Boolean, rule.Max(1))) // want `rule\.Max on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Copies, rule.Min(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Title, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Tags, rule.Between(1, 2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Copies, rule.GT(&f.Least)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Title, rule.GTE(&f.Short)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Tags, rule.LT(&f.Pair)))
	},
}

// Fields are the fields that a rule is given to.
var Fields = []Case{
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Hidden, rule.Max(2))) // want `rule\.Max on size\.post\.hidden fails for every value, since it needs a size, and \*bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Pinned, rule.Max(2))) // want `rule\.Max on size\.post\.Pinned fails for every value, since it needs a size, and validation\.Sometimes\[bool\] has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Flag, rule.Max(2))) // want `rule\.Max on size\.post\.Flag fails for every value, since it needs a size, and size\.flag has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.StartsAt, rule.Max(2))) // want `rule\.Max on size\.post\.starts_at fails for every value, since it needs a size, and time\.Time has none: remove the rule, or compare the date with a rule such as rule\.After$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Due, rule.Max(2))) // want `rule\.Max on size\.post\.due fails for every value, since it needs a size, and date\.Date has none: remove the rule, or compare the date with a rule such as rule\.After$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Address, rule.Max(2))) // want `rule\.Max on size\.post\.Address fails for every value: it needs a size, and netip\.Addr has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Fee, rule.Max(2))) // want `rule\.Max on size\.post\.Fee fails for every value: it needs a size, and size\.money has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Cost, rule.Max(2))) // want `rule\.Max on size\.post\.Cost fails for every value: it needs a size, and size\.cost has none$`
	},

	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Tags, rule.GT(&f.Visible))) // want `rule\.GT on size\.post\.tags fails for every value, since it compares two sizes, and bool, the type of size\.post\.visible, has none: give it a field that holds a list or a map$`
	},
	// The rules that the reports name read a bool.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Accepted))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Flag, rule.Accepted))
	},

	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.Declined))
	},
	// These have a size.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Label, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Rating, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Count, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Price, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Total, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Big, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Bigger, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Late, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Meta, rule.Max(2)))
	},
	// A UUID has 16 items, its bytes, and an array as many as its type says.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.ID, rule.Max(n*8)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Slots, rule.Max(n)))
	},
	// The value has one, though the type doesn't tell.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Extra, rule.Max(2)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Letter, rule.Max(2)))
	},
}

// Pairs are the fields that a rule compares.
var Pairs = []Case{
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Copies, rule.GT(&f.Short))) // want `rule\.GT on size\.post\.copies fails for every value, since it can't compare the value of int with the length of string, which size\.post\.short holds: make size\.post\.short a number, such as int, if it holds one$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Title, rule.LT(&f.Least))) // want `rule\.LT on size\.post\.title fails for every value, since it can't compare the length of string with the value of int, which size\.post\.least holds: make size\.post\.title a number, such as int, if it holds one$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Tags, rule.GTE(&f.Least))) // want `rule\.GTE on size\.post\.tags fails for every value, since it can't compare the item count of \[\]string with the value of int, which size\.post\.least holds$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Label, rule.LTE(&f.Pair))) // want `rule\.LTE on size\.post\.Label fails for every value, since it can't compare the length of \*size\.label with the item count of \[\]string, which size\.post\.pair holds$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Copies, rule.GT(&f.Visible))) // want `rule\.GT on size\.post\.copies fails for every value, since it compares two sizes, and bool, the type of size\.post\.visible, has none: give it a field that holds a number$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Title, rule.LT(&f.Opens))) // want `rule\.LT on size\.post\.title fails for every value, since it compares two sizes, and time\.Time, the type of size\.post\.opens, has none: use rule\.Before to compare dates$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Rating, rule.GT(&f.Short))) // want `rule\.GT on size\.post\.Rating fails for every value, since it can't compare the value of float32 with the length of string, which size\.post\.short holds: make size\.post\.short a number, such as int, if it holds one$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Price, rule.GT(&f.Short))) // want `rule\.GT on size\.post\.Price fails for every value, since it can't compare the value of numeric\.Decimal with the length of string, which size\.post\.short holds: make size\.post\.short a number, such as int, if it holds one$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Slots, rule.LTE(&f.Least))) // want `rule\.LTE on size\.post\.Slots fails for every value, since it can't compare the item count of \[2\]int with the value of int, which size\.post\.least holds$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Meta, rule.GT(&f.Least))) // want `rule\.GT on size\.post\.Meta fails for every value, since it can't compare the item count of map\[string\]int with the value of int, which size\.post\.least holds$`
	},
	// A rule of dates reads text. What the others mean isn't known.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := left(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Till, rule.GTE(&f.From))) // want `rule\.GTE on size\.leave\.Till fails for every value, since it compares two sizes, and time\.Time, the type of size\.leave\.From, has none: use rule\.AfterOrEqual to compare dates$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := left(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Till, rule.AfterOrEqual(&f.From)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Copies, rule.GT(&f.Opens))) // want `rule\.GT on size\.post\.copies fails for every value, since it compares two sizes, and time\.Time, the type of size\.post\.opens, has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Extra, rule.GT(&f.Day))) // want `rule\.GT on size\.post\.extra fails for every value, since it compares two sizes, and date\.Date, the type of size\.post\.day, has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Copies, rule.GT(&f.Fee))) // want `rule\.GT on size\.post\.copies fails for every value, since it compares two sizes, and size\.money, the type of size\.post\.Fee, has none$`
	},
	// The user can't make the text a number.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := visit{Copies: n, Site: url.URL{Host: "aa"}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Copies, rule.GT(&f.Site.Host))) // want `rule\.GT on size\.visit\.Copies fails for every value, since it can't compare the value of int with the length of string, which size\.visit\.Site\.Host holds$`
	},
	// The other field has no size, whatever this one is.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Extra, rule.GT(&f.Visible))) // want `rule\.GT on size\.post\.extra fails for every value, since it compares two sizes, and bool, the type of size\.post\.visible, has none: give it a field that has a size$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Active, rule.GT(&f.Least))) // want `rule\.GT on size\.post\.active fails for every value: it needs a size, and bool has none$`
	},

	// The two are measured by one thing, though their types differ.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Price, rule.GT(&f.Least)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Bigger, rule.LTE(&f.Most)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Label, rule.LT(&f.Short)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Tags, rule.LTE(&f.Limits)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Extra, rule.GT(&f.Least)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Least, rule.GT(&f.Extra)))
	},
}

// Dates are pairs of dates, and the rules that the reports on them name.
var Dates = []Case{
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.StartsAt, rule.GT(&f.Opens))) // want `rule\.GT on size\.post\.starts_at fails for every value: it needs a size, and time\.Time has none; use rule\.After to compare dates$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.StartsAt, rule.After(&f.Opens)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Due, rule.GTE(&f.Day))) // want `rule\.GTE on size\.post\.due fails for every value: it needs a size, and date\.Date has none; use rule\.AfterOrEqual to compare dates$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Due, rule.AfterOrEqual(&f.Day)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.EndsAt, rule.LT(&f.Ends))) // want `rule\.LT on size\.post\.EndsAt fails for every value: it needs a size, and \*time\.Time has none; use rule\.Before to compare dates$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.EndsAt, rule.Before(&f.Ends)))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Until, rule.LTE(&f.Day))) // want `rule\.LTE on size\.post\.Until fails for every value: it needs a size, and validation\.Sometimes\[go\.laravel\.com/date\.Date\] has none; use rule\.BeforeOrEqual to compare dates$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Until, rule.BeforeOrEqual(&f.Day)))
	},
	// No rule compares a time with a date, or two amounts.
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.StartsAt, rule.GT(&f.Day))) // want `rule\.GT on size\.post\.starts_at fails for every value: it needs a size, and time\.Time has none$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Fee, rule.GT(&f.Fee))) // want `rule\.GT on size\.post\.Fee fails for every value: it needs a size, and size\.money has none$`
	},
}

// Elements are the rules in a rule.Each.
var Elements = []Case{
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Flags, rule.Max(2), rule.Each(rule.Max(2)))) // want `rule\.Max on size\.post\.Flags\.\* fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Grid, rule.Each(rule.Max(2), rule.Each(rule.Max(2))))) // want `rule\.Max on size\.post\.Grid\.\*\.\* fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Dates, rule.Each(rule.GT(&f.Day)))) // want `rule\.GT on size\.post\.Dates\.\* fails for every value: it needs a size, and date\.Date has none; use rule\.After to compare dates$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Dates, rule.Each(rule.After(&f.Day))))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Words, rule.Each(rule.GT(&f.Least)))) // want `rule\.GT on size\.post\.Words\.\* fails for every value, since it can't compare the length of string with the value of int, which size\.post\.least holds: make size\.post\.Words\.\* a number, such as int, if it holds one$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Any, rule.Each(rule.GT(&f.Visible)))) // want `rule\.GT on size\.post\.Any\.\* fails for every value, since it compares two sizes, and bool, the type of size\.post\.visible, has none: give it a field that has a size$`
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Counts, rule.Each(rule.GT(&f.Least))))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Words, rule.Each(rule.Max(2))))
	},
	func(r *web.Request, n int) (validation.Errors, error) {
		f := made(n)
		return validation.Validate(r.Context(), &f, rule.Field(&f.Any, rule.Each(rule.Max(2))))
	},
}

// Inputs are forms that a request fills, whose values the framework reads from
// the form too.
var Inputs = []Case{
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Active, rule.Max(2)))) // want `rule\.Max on size\.post\.active fails for every value, since it needs a size, and bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Hidden, rule.Max(5)))) // want `rule\.Max on size\.post\.hidden fails for every value, since it needs a size, and \*bool has none: remove the rule, or use rule\.Accepted or rule\.Declined if one value is wrong$`
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.StartsAt, rule.Max(50)))) // want `rule\.Max on size\.post\.starts_at fails for every value, since it needs a size, and time\.Time has none: remove the rule, or compare the date with a rule such as rule\.After$`
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Due, rule.GT(&f.Day)))) // want `rule\.GT on size\.post\.due fails for every value: it needs a size, and date\.Date has none; use rule\.After to compare dates$`
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Due, rule.After(&f.Day))))
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Copies, rule.GT(&f.Short)))) // want `rule\.GT on size\.post\.copies fails for every value, since it can't compare the value of int with the length of string, which size\.post\.short holds: make size\.post\.short a number, such as int, if it holds one$`
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Title, rule.GT(&f.Visible)))) // want `rule\.GT on size\.post\.title fails for every value, since it compares two sizes, and bool, the type of size\.post\.visible, has none: give it a field that holds text, whose length it compares$`
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Title, rule.Max(2))))
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Copies, rule.GT(&f.Least))))
	},
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Extra, rule.Max(2))))
	},
	// The rule gets a struct as the map that the request has.
	func(r *web.Request, _ int) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Shipping, rule.Max(2))))
	},
}
