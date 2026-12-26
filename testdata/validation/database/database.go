// Package database holds the cases of a database rule, such as rule.Exists, on
// a field whose value it can't compare with a column. The framework fails the
// field with its usual message, so the wants are in our words. The oracle runs
// each case without a database: a rule with a want must fail all the same, and
// one without must ask for the database.
package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"math/big"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// A Case validates a form with a rule on one field.
type Case = func(ctx context.Context) (validation.Errors, error)

// yes is a condition that the analyzer can't read.
var yes = true

// Tag is a model with a column of the name of a field of the form.
type Tag struct {
	ID    int64
	Name  string
	Names string
}

type author struct {
	Name string
}

// crew has no field that the rule compares.
type crew struct{ Names []string }

// stamp is a time without the methods of time.Time.
type stamp time.Time

// moment has those methods.
type moment struct{ time.Time }

// level is a number of its own type.
type level int

// levels has a text form, which its pointer reads.
type levels []int

func (levels) MarshalText() ([]byte, error) { return []byte("1"), nil }

func (*levels) UnmarshalText([]byte) error { return nil }

// written has a text form that nothing reads.
type written []int

func (written) MarshalText() ([]byte, error) { return []byte("1"), nil }

// scanned has a text form too, but reads a column, and gives no value for one.
type scanned []int

func (scanned) MarshalText() ([]byte, error) { return []byte("1"), nil }

func (*scanned) UnmarshalText([]byte) error { return nil }

func (*scanned) Scan(any) error { return nil }

// valued gives a value for a column.
type valued []int

func (valued) Value() (driver.Value, error) { return "1", nil }

// pointed does so by its pointer alone, which the framework never has.
type pointed []int

func (*pointed) Value() (driver.Value, error) { return "1", nil }

// strange has a method that has only the name of driver.Valuer's.
type strange []int

func (strange) Value() string { return "1" }

type post struct {
	TagIDs   []int64  `json:"tag_ids"`
	Names    []string `json:"names"`
	Codes    [2]int
	Raw      []byte
	Digest   [32]byte
	Lists    *[]string
	Labels   validation.Sometimes[*[]string]
	Meta     map[string]string
	Scores   map[int]int
	Lines    [][]string
	Any      []any
	Author   author `json:"author"`
	Editor   *author
	Late     validation.Sometimes[author]
	Crew     crew
	Authors  []author
	Pointeds []pointed
	Odds     []strange
	Keys     []uuid.UUID
	Stamp    stamp
	Total    *big.Int
	Ratio    complex128
	Written  written
	Scanned  scanned

	TagID    int64
	Name     string
	Level    level
	Weight   *float64
	Open     validation.Sometimes[bool]
	Key      uuid.UUID
	Price    numeric.Decimal
	Due      date.Date
	PostedAt time.Time
	Moment   moment
	Address  netip.Addr
	Levels   levels
	Valued   valued
	Note     sql.NullString
	Extra    any
}

func open(q *db.Query) *db.Query { return q.WhereNull("closed_at") }

func named(q *model.Builder[Tag]) *model.Builder[Tag] { return q.Where("name", "=", "a") }

// Rules are the database rules, and the ways to write one.
var Rules = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Unique("tags", "id"))) // want `rule\.Unique on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, model.Exists[Tag]())) // want `model\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, model.Exists[Tag]("id"))) // want `model\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, model.Unique[Tag]("id"))) // want `model\.Unique on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, rule.Unique("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, model.Exists[Tag]()))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, model.Exists[Tag]("id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, model.Unique[Tag]("id")))
	},
	// The rule takes the column from the field's name, and an element has none.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Names: []string{"a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Names, model.Unique[Tag]())) // want `model\.Unique on database\.post\.names fails for every value, without a query: it can't compare \[\]string with a column; use rule\.Each to check each element, and name the column$`
	},

	// Each method of a rule returns a copy that compares the same value.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Unique("tags", "id").Ignore(1).IgnoreCase().Where("team_id", 1).WhereGroup(open).Message("Wrong."))) // want `rule\.Unique on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Exists("tags", "id").Where("team_id", 1).WhereGroup(open).Message("Wrong."))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, model.Unique[Tag]("id").Ignore(1).IgnoreCase().Where("name", "a").WhereGroup(named).Message("Wrong."))) // want `model\.Unique on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, model.Exists[Tag]().Where("name", "a").WhereGroup(named).Message("Wrong."))) // want `model\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, rule.Unique("tags", "id").Ignore(1).IgnoreCase().Where("team_id", 1).WhereGroup(open).Message("Wrong.")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, rule.Exists("tags", "id").Where("team_id", 1).WhereGroup(open).Message("Wrong.")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, model.Unique[Tag]("id").Ignore(1).IgnoreCase().Where("name", "a").WhereGroup(named).Message("Wrong.")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagID: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.TagID, model.Exists[Tag]().Where("name", "a").WhereGroup(named).Message("Wrong.")))
	},

	// The rules around it.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Required, rule.Max(3), rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.When(yes, rule.Exists("tags", "id")))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Message(rule.Exists("tags", "id"), "Wrong."))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Lines: [][]string{{"a"}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Lines, rule.Each(rule.Exists("tags", "id")))) // want `rule\.Exists on database\.post\.Lines\.\* fails for every value, without a query: it can't compare \[\]string with a column; use rule\.Each to check each element$`
	},
}

// Fields are the fields that a rule is given to.
var Fields = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Codes, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Codes fails for every value, without a query: it can't compare \[2\]int with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Lists: &[]string{"a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Lists, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Lists fails for every value, without a query: it can't compare \*\[\]string with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Labels: validation.Sometimes[*[]string]{Value: &[]string{"a"}, Present: true}}
		return validation.Validate(ctx, &f, rule.Field(&f.Labels, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Labels fails for every value, without a query: it can't compare validation\.Sometimes\[\*\[\]string\] with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Meta: map[string]string{"a": "b"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Meta, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Meta fails for every value, without a query: it can't compare map\[string\]string with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Keys: []uuid.UUID{{}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Keys, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Keys fails for every value, without a query: it can't compare \[\]uuid\.UUID with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Written: written{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Written, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Written fails for every value, without a query: it can't compare database\.written with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Scanned: scanned{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Scanned, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Scanned fails for every value, without a query: it can't compare database\.scanned with a column; use rule\.Each to check each element$`
	},
	// An empty list is a value.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},

	// The rule can't compare an element either, or isn't known to, or rule.Each
	// takes no field of the type.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Scores: map[int]int{1: 1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Scores, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Scores fails for every value, without a query: it can't compare map\[int\]int with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Lines: [][]string{{"a"}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Lines, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Lines fails for every value, without a query: it can't compare \[\]\[\]string with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Any: []any{"a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Any, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Any fails for every value, without a query: it can't compare \[\]interface \{\} with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Authors: []author{{}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Authors, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Authors fails for every value, without a query: it can't compare \[\]database\.author with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Pointeds: []pointed{{}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Pointeds, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Pointeds fails for every value, without a query: it can't compare \[\]database\.pointed with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Odds: []strange{{1}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Odds, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Odds fails for every value, without a query: it can't compare \[\]database\.strange with a column$`
	},
	// Bytes are one value, though the rule compares a byte.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Raw: []byte("a")}
		return validation.Validate(ctx, &f, rule.Field(&f.Raw, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Raw fails for every value, without a query: it can't compare \[\]uint8 with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Digest, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Digest fails for every value, without a query: it can't compare \[32\]uint8 with a column$`
	},

	// A struct is a value even when nothing in it is set.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Author, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.author fails for every value, without a query, since it can't compare a struct with a column: give the rule to the field of database\.author whose value the column holds$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Editor: &author{}}
		return validation.Validate(ctx, &f, rule.Field(&f.Editor, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Editor fails for every value, without a query: it can't compare \*database\.author with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Late: validation.Sometimes[author]{Present: true}}
		return validation.Validate(ctx, &f, rule.Field(&f.Late, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Late fails for every value, without a query: it can't compare validation\.Sometimes\[example\.com/app/validation/database\.author\] with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Crew, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Crew fails for every value, without a query: it can't compare database\.crew with a column$`
	},
	// No pointer leads to a field of an element.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Authors: []author{{}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Authors, rule.Each(rule.Exists("tags", "id")))) // want `rule\.Exists on database\.post\.Authors\.\* fails for every value, without a query: it can't compare database\.author with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Stamp: stamp(time.Now())}
		return validation.Validate(ctx, &f, rule.Field(&f.Stamp, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Stamp fails for every value, without a query: it can't compare database\.stamp with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Total: big.NewInt(1)}
		return validation.Validate(ctx, &f, rule.Field(&f.Total, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Total fails for every value, without a query: it can't compare \*big\.Int with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Ratio: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.Ratio, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Ratio fails for every value, without a query: it can't compare complex128 with a column$`
	},

	// These have a value to compare.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Author: author{Name: "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Author.Name, rule.Exists("tags", "name")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Name: "a"}
		return validation.Validate(ctx, &f, rule.Field(&f.Name, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Level: 1}
		return validation.Validate(ctx, &f, rule.Field(&f.Level, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Weight: new(1.5)}
		return validation.Validate(ctx, &f, rule.Field(&f.Weight, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Open: validation.Sometimes[bool]{Value: true, Present: true}}
		return validation.Validate(ctx, &f, rule.Field(&f.Open, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Key, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Price: numeric.MustParse("1.5")}
		return validation.Validate(ctx, &f, rule.Field(&f.Price, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Due: date.Date{Year: 2026, Month: 1, Day: 2}}
		return validation.Validate(ctx, &f, rule.Field(&f.Due, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{PostedAt: time.Now()}
		return validation.Validate(ctx, &f, rule.Field(&f.PostedAt, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Moment: moment{time.Now()}}
		return validation.Validate(ctx, &f, rule.Field(&f.Moment, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Address: netip.MustParseAddr("192.0.2.1")}
		return validation.Validate(ctx, &f, rule.Field(&f.Address, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Levels: levels{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Levels, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Valued: valued{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Valued, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Note: sql.NullString{String: "a", Valid: true}}
		return validation.Validate(ctx, &f, rule.Field(&f.Note, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Extra: "a"}
		return validation.Validate(ctx, &f, rule.Field(&f.Extra, rule.Exists("tags", "id")))
	},
}

// Elements are the fix that a report gives, the rule in a rule.Each, which asks
// the database about an element.
var Elements = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Each(model.Exists[Tag]())))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Names: []string{"a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Names, rule.Each(model.Unique[Tag]("name"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Codes, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Lists: &[]string{"a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Lists, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Labels: validation.Sometimes[*[]string]{Value: &[]string{"a"}, Present: true}}
		return validation.Validate(ctx, &f, rule.Field(&f.Labels, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Meta: map[string]string{"a": "b"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Meta, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Keys: []uuid.UUID{{}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Keys, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Written: written{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Written, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Scanned: scanned{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Scanned, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Any: []any{"a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Any, rule.Each(rule.Exists("tags", "id"))))
	},
}

// Inputs are forms with the input that they were bound from.
var Inputs = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		rules := validation.For(&f, rule.Field(&f.TagIDs, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
		return validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: &f, Data: map[string]any{"tag_ids": []any{1.0}}})
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{}}
		rules := validation.For(&f, rule.Field(&f.TagIDs, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
		return validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: &f, Data: map[string]any{"tag_ids": []any{}}})
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Author: author{Name: "a"}}
		rules := validation.For(&f, rule.Field(&f.Author, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.author fails for every value, without a query, since it can't compare a struct with a column: give the rule to the field of database\.author whose value the column holds$`
		return validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: &f, Data: map[string]any{"author": map[string]any{"Name": "a"}}})
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		rules := validation.For(&f, rule.Field(&f.TagIDs, rule.Each(rule.Exists("tags", "id"))))
		return validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: &f, Data: map[string]any{"tag_ids": []any{1.0}}})
	},
}

// Skipped are reported fields without a value, for which the framework runs no
// database rule. A report is of the values that a field may get.
var Skipped = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Editor, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Editor fails for every value, without a query: it can't compare \*database\.author with a column$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		return validation.Validate(ctx, &f, rule.Field(&f.Labels, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.Labels fails for every value, without a query: it can't compare validation\.Sometimes\[\*\[\]string\] with a column; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{}
		rules := validation.For(&f, rule.Field(&f.TagIDs, rule.Exists("tags", "id"))) // want `rule\.Exists on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element$`
		return validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: &f, Data: map[string]any{"tag_ids": nil}})
	},
}

// later has a rule that takes a column that the model doesn't have, from the
// field's name, so the framework panics first (model/rule.go:327). Once the rule
// names a column, it fails.
func later(ctx context.Context) (validation.Errors, error) {
	f := post{TagIDs: []int64{1}}

	return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, model.Unique[Tag]())) // want `model\.Unique on database\.post\.tag_ids fails for every value, without a query: it can't compare \[\]int64 with a column; use rule\.Each to check each element, and name the column$`
}
