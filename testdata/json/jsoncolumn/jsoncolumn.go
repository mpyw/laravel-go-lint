// Package jsoncolumn holds the cases of the columns that go.laravel.com/db writes as
// JSON.
package jsoncolumn

import (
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
			Prefs db.JSON[Prefs] // want `every write of a db\.JSON column of jsoncolumn\.Prefs fails, since encoding/json/v2 can't encode its field Every of type time\.Duration: use an int64 instead, such as a number of seconds$`
		}
		_, err := Row{}.Prefs.Value()

		return nil, err
	}},
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		var row struct {
			Wait *db.JSON[time.Duration] // want `every write of a db\.JSON column of time\.Duration fails, since`
		}
		row.Wait = &db.JSON[time.Duration]{}
		_, err := row.Wait.Value()

		return nil, err
	}},
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		_, err := db.NewJSON(Prefs{}).Value() // want `every write of a db\.JSON with jsoncolumn\.Prefs fails, since`

		return nil, err
	}},
	{Fails: "couldn't serialize the data", Run: func(r *web.Request) (*web.Response, error) {
		var row struct {
			Token crypt.Encrypted[Prefs] // want `every write of a crypt\.Encrypted column of jsoncolumn\.Prefs fails, since`
		}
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
	{Run: func(r *web.Request) (*web.Response, error) {
		var row struct {
			Prefs db.JSON[Plain]
			Token crypt.Encrypted[string]
		}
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
