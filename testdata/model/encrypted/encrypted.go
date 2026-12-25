// Package encrypted holds conditions on columns that are stored encrypted, and on
// others.
package encrypted

import (
	"context"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// User holds tokens that are stored encrypted.
type User struct {
	ID       int64
	Token    crypt.Encrypted[string]  `db:"github_token"`
	Recovery *crypt.Encrypted[string] `db:"recovery"`
	Hash     string
}

// TableName is the table of the oracle.
func (User) TableName() string { return "encrypted_users" }

const token = "secret"

// A Case runs a condition, and gives what it counts, which is Right when the
// database compares the values.
type Case struct {
	Run   func(context.Context) (int, error)
	Right int
}

type form struct{ Token string }

// failures counts the fields of a form with the stored token that fail rule.
func failures(ctx context.Context, check validation.Rule) (int, error) {
	f := &form{token}
	errs, err := validation.Validate(ctx, f, rule.Field(&f.Token, check))

	return len(errs), err
}

// Cases have a report.
var Cases = []Case{
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("github_token", "secret").Count(ctx) // want `no row matches this, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("github_token", crypt.NewEncrypted("secret")).Count(ctx) // want `no row matches this, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("recovery", "secret").Count(ctx) // want `no row matches this, since recovery is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().OrWhereEq("github_token", "secret").Count(ctx) // want `no row matches this, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEqIf(true, "github_token", "secret").Count(ctx) // want `no row matches this, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().Where("github_token", "=", token).Count(ctx) // want `no row matches this, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereIn("github_token", []string{"secret", "other"}).Count(ctx) // want `no row matches this, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereNe("github_token", "secret").Count(ctx) // want `every row that holds github_token matches this, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().OrWhereNe("github_token", "secret").Count(ctx) // want `every row that holds github_token matches this, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereNotIn("github_token", []string{"secret"}).Count(ctx) // want `every row that holds github_token matches this, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().Where("github_token", "!=", "secret").Count(ctx) // want `every row that holds github_token matches this, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().OrWhere("github_token", "<>", "secret").Count(ctx) // want `every row that holds github_token matches this, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereLt("github_token", "f").Count(ctx) // want `this compares the stored text of github_token, not its value, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereGt("github_token", "f").Count(ctx) // want `this compares the stored text of github_token, not its value, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().Where("github_token", "<", "f").Count(ctx) // want `this compares the stored text of github_token, not its value, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		_, _, err := model.FirstOrCreate[User](ctx, db.Values{"github_token": token}, db.Values{"hash": "h2"}) // want `FirstOrCreate finds no row, so it tries to create one on each call, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: look the row up by a hash of the value, kept in a column of its own`
		if err != nil {
			return 0, err
		}

		return model.Query[User]().Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		_, _, err := model.UpdateOrCreate[User](ctx, db.Values{"github_token": token}, db.Values{"hash": "h2"}) // want `UpdateOrCreate finds no row, so it tries to create one on each call, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: look the row up by a hash of the value, kept in a column of its own`
		if err != nil {
			return 0, err
		}

		return model.Query[User]().Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		_, err := model.Upsert(ctx, []User{{Token: crypt.NewEncrypted(token), Hash: "h"}}, []string{"github_token"}) // want `model.Upsert never updates a row for a conflict of github_token, since it is a crypt.Encrypted, which is stored as another text each time it is encrypted: name columns that are not encrypted`
		if err != nil {
			return 0, err
		}

		return model.Query[User]().Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return failures(ctx, model.Unique[User]("github_token")) // want `model.Unique lets through a value that a row already holds, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return failures(ctx, model.Exists[User]("github_token")) // want `model.Exists refuses every value, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a hash of the value, kept in a column of its own`
	}},
}

// Clean have none.
var Clean = []Case{
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("hash", "h").Count(ctx)
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereNull("github_token").Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereNotNull("github_token").Count(ctx)
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("github_token", "").Count(ctx)
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("github_token", nil).Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("github_token", db.Raw("github_token")).Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().Where("github_token", "not like", "secret").Count(ctx)
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return failures(ctx, model.Unique[User]("hash"))
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		_, _, err := model.FirstOrCreate[User](ctx, db.Values{"hash": "h"}, db.Values{"github_token": "other"})
		if err != nil {
			return 0, err
		}

		return model.Query[User]().Count(ctx)
	}},
}

type box[T any] struct {
	ID    int64
	Token crypt.Encrypted[T]
}

type plain struct {
	ID          int64
	GithubToken string
}

// Unsure aren't read.
func Unsure[T any](ctx context.Context, column, operator, value string, values db.Values, unique []string, any any, pointer *string) {
	users := model.Query[User]
	_, _ = users().Where(condition()).Count(ctx)
	_, _, _ = model.FirstOrCreate[User](attributes(ctx))
	_, _ = model.Query[User]().WhereNull("github_token").Count(ctx)
	_, _ = users().WhereEq(column, value).Count(ctx)
	_, _ = users().Where("github_token", operator, value).Count(ctx)
	_, _ = users().WhereEq("github_token", any).Count(ctx)
	_, _ = users().WhereEq("github_token", pointer).Count(ctx)
	_, _ = users().WhereEq("users.github_token", value).Count(ctx)
	_, _ = users().OrderBy("github_token").Count(ctx)
	_, _ = users().WhereBetween("github_token", value, value).Count(ctx)
	_, _ = model.Query[plain]().WhereEq("github_token", value).Count(ctx)
	_, _ = model.Query[box[T]]().WhereEq("token", value).Count(ctx)
	_, _, _ = model.FirstOrCreate[User](ctx, values, nil)
	_, _ = model.Upsert(ctx, []User{}, unique)
	_ = model.Unique[User]()
	_ = model.Exists[User]()
	_ = model.Exists[plain]("github_token")
}

func condition() (string, string, any) { return "github_token", "=", token }

func attributes(ctx context.Context) (context.Context, db.Values, db.Values) {
	return ctx, db.Values{"github_token": token}, nil
}
