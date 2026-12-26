// Package jsoncolumn holds the cases of the columns that go.laravel.com/db writes as
// JSON.
package jsoncolumn

import (
	"errors"
	"strconv"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

// Prefs are settings.
type Prefs struct{ Every time.Duration }

// A Plain is one that encodes.
type Plain struct{ Seconds int64 }

// ErrNotFound is what a case returns when a row isn't there.
var ErrNotFound = errors.New("the row wasn't found")

// A Level encodes itself as text, and has no method to decode itself.
type Level int

// MarshalText writes the number.
func (l Level) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(int(l))), nil }

// A Text is read from a text, and can't be encoded, since it has no exported field.
type Text struct{ length time.Duration }

// UnmarshalText reads the length.
func (t *Text) UnmarshalText(text []byte) (err error) {
	t.length, err = time.ParseDuration(string(text))

	return err
}

// A Span has one.
type Span struct {
	Name   string
	Length Text
}

// A Named is a model.
type Named struct {
	ID   int64
	Name string
	Meta string
}

// TableName is the table of the cases.
func (Named) TableName() string { return "named" }

func value(v interface{ Value() (any, error) }) (*web.Response, error) {
	_, err := v.Value()

	return nil, err
}

// Cases are what the oracle runs. Their table named has the columns id, name, and
// meta.
var Cases = []cases.Case{
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		type Row struct {
			Prefs db.JSON[Prefs] // want `every write of a db\.JSON column of jsoncolumn\.Prefs fails, since its field Every, a time\.Duration, can't be written as JSON: make it an int64, such as a number of seconds$`
		}
		_, err := Row{}.Prefs.Value()

		return nil, err
	}},
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		type Row struct {
			Mixed db.JSON[Mixed] // want `every write of a db\.JSON column of jsoncolumn\.Mixed fails, since`
		}
		var row Row
		_, err := row.Mixed.Value()

		return nil, err
	}},
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		type Row struct {
			Wait *db.JSON[time.Duration] // want `every write of a db\.JSON column of time\.Duration fails, since`
		}
		var row Row
		row.Wait = &db.JSON[time.Duration]{}
		_, err := row.Wait.Value()

		return nil, err
	}},
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := db.NewJSON(Prefs{}).Value() // want `every write of a db\.JSON with jsoncolumn\.Prefs fails, since`

		return nil, err
	}},
	{Fails: "couldn't serialize the data", Run: func(r *web.Request) (*web.Response, error) {
		type Row struct {
			Token crypt.Encrypted[Prefs] // want `every write of a crypt\.Encrypted column of jsoncolumn\.Prefs fails, since`
		}
		var row Row
		_, err := row.Token.Encrypt(&crypt.Encrypter{})

		return nil, err
	}},
	{Fails: "db: the value a JSON document should contain can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := db.Table("named").WhereJSONContains("meta", Prefs{}).Exists(r) // want `every query for a JSON document with jsoncolumn\.Prefs fails, since`

		return nil, err
	}},
	{Fails: "db: the value a JSON document should contain can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := model.Query[Named]().WhereJSONDoesntContain("meta", time.Second).Get(r) // want `every query for a JSON document with time\.Duration fails, since`

		return nil, err
	}},
	{Fails: "db: a value written into a JSON column can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := db.Table("named").Where("id", "=", 1).Update(r, db.Values{"meta->wait": time.Second}) // want `every write of time\.Duration into a JSON column fails, since`

		return nil, err
	}},
	{Fails: "db: a value written into a JSON column can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := model.Query[Named]().Where("id", "=", 1).Update(r, db.Values{"meta->wait": time.Second}) // want `every write of time\.Duration into a JSON column fails, since`

		return nil, err
	}},
	{Fails: "db: a value written into a JSON column can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := db.Table("named").UpdateFrom(r, "named as other", paired, db.Values{"meta->wait": time.Second}) // want `every write of time\.Duration into a JSON column fails, since`

		return nil, err
	}},
	{Fails: "db: a value written into a JSON column can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := model.Query[Named]().UpdateFrom(r, "named as other", paired, db.Values{"meta->wait": time.Second}) // want `every write of time\.Duration into a JSON column fails, since`

		return nil, err
	}},
	{Fails: "db: a value written into a JSON column can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		return nil, model.Update(r, &Named{ID: 1}, db.Values{"meta->wait": Prefs{}}) // want `every write of jsoncolumn\.Prefs into a JSON column fails, since`
	}},
	{Fails: "db: a value written into a JSON column can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := db.Table("named").Where("id", "=", 1).UpdateReturning[Named](r, db.Values{"meta->wait": time.Second}) // want `every write of time\.Duration into a JSON column fails, since`

		return nil, err
	}},
	{Fails: "db: a value written into a JSON column can't be JSON", Run: func(r *web.Request) (*web.Response, error) {
		var named Named

		return nil, db.Table("named").Where("id", "=", 1).UpdateReturningInto(r, &named, db.Values{"meta->wait": time.Second}) // want `every write of time\.Duration into a JSON column fails, since`
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		// The attributes are a lookup, which compares a number with what the path holds.
		if err := db.Table("named").Insert(r, db.Values{"id": 2, "name": "a", "meta": `{"wait":60000000000}`}); err != nil {
			return nil, err
		}
		if err := db.Table("named").UpdateOrInsert(r, db.Values{"meta->wait": time.Minute}, db.Values{"name": "b"}); err != nil {
			return nil, err
		}
		found, err := db.Table("named").Where("name", "=", "b").Exists(r)
		if err == nil && !found {
			err = ErrNotFound
		}

		return nil, err
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		// Another program fills the columns, with numbers and a text.
		type Row struct {
			Level db.JSON[Level]
			Span  db.JSON[Span]
		}
		var row Row
		if err := row.Level.Scan("3"); err != nil {
			return nil, err
		}

		return nil, row.Span.Scan(`{"Length":"1m"}`)
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		// A field that isn't exported is no column, so a scan leaves it alone.
		type Row struct {
			ID    int64
			prefs db.JSON[Prefs]
		}
		row := Row{prefs: db.JSON[Prefs]{V: Prefs{time.Second}}}
		if err := db.Table("named").Insert(r, db.Values{"id": 3, "name": "a", "meta": "{}"}); err != nil {
			return nil, err
		}
		if err := db.Table("named").Select("id").Where("id", "=", 3).FirstInto(r, &row); err != nil {
			return nil, err
		}
		if row.ID != 3 || row.prefs.V.Every != time.Second {
			return nil, ErrNotFound
		}

		return nil, nil
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		// Structs without a name hold the value for the code here, and no row.
		type alias = struct{ F db.JSON[Prefs] }
		var later struct{ F db.JSON[Prefs] }
		later.F = (struct{ F db.JSON[Prefs] }{db.JSON[Prefs]{V: Prefs{time.Second}}}).F
		later.F = []struct{ F db.JSON[Prefs] }{later}[0].F
		later.F = func() struct{ F db.JSON[Prefs] } { return later }().F
		later.F = (struct{ F db.JSON[Prefs] })(alias(later)).F
		if later.F.V.Every != time.Second {
			return nil, ErrNotFound
		}

		return nil, nil
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		type Row struct {
			Prefs db.JSON[Plain]
			Token crypt.Encrypted[string]
		}
		var row Row
		if _, err := row.Prefs.Value(); err != nil {
			return nil, err
		}
		if _, err := db.Table("named").WhereJSONContains("meta", []int{1}).Exists(r); err != nil {
			return nil, err
		}
		_, err := db.Table("named").Where("id", "=", 1).Update(r, db.Values{"meta->wait": 1, "name": "a"})

		return nil, err
	}},
}

func paired(q *db.Query) *db.Query { return q.WhereColumn("other.id", "=", "named.id") }
