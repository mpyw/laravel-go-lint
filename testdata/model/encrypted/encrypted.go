// Package encrypted holds conditions on columns that are stored encrypted, and on
// others.
package encrypted

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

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

// keyed is the hash of value that a column of its own may hold.
func keyed(value string) string {
	mac := hmac.New(sha256.New, []byte("a key of the application"))
	mac.Write([]byte(value))

	return hex.EncodeToString(mac.Sum(nil))
}

// hashed gives each row the hash of the stored token.
func hashed(ctx context.Context) error {
	_, err := model.Query[User]().Update(ctx, db.Values{"hash": keyed(token)})

	return err
}

// held counts the rows whose hash is that of the field's value.
func held(ctx context.Context, field validation.Field) (int, error) {
	return model.Query[User]().WhereEq("hash", keyed(field.String())).Count(ctx)
}

// Cases have a report.
var Cases = []Case{
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("github_token", "secret").Count(ctx) // want `no row matches this, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("github_token", crypt.NewEncrypted("secret")).Count(ctx) // want `no row matches this, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		// A value that was read from the column is encrypted again.
		user, err := model.Query[User]().First(ctx)
		if err != nil {
			return 0, err
		}

		return model.Query[User]().WhereEq("github_token", user.Token).Count(ctx) // want `no row matches this, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEq("recovery", "secret").Count(ctx) // want `no row matches this, since recovery is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().OrWhereEq("github_token", "secret").Count(ctx) // want `no row matches this, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereEqIf(true, "github_token", "secret").Count(ctx) // want `no row matches this, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().Where("github_token", "=", token).Count(ctx) // want `no row matches this, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereIn("github_token", []string{"secret", "other"}).Count(ctx) // want `no row matches this, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereNe("github_token", "secret").Count(ctx) // want `every row with a github_token matches this, since it is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().OrWhereNe("github_token", "secret").Count(ctx) // want `every row with a github_token matches this, since it is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereNotIn("github_token", []string{"secret"}).Count(ctx) // want `every row with a github_token matches this, since it is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().Where("github_token", "!=", "secret").Count(ctx) // want `every row with a github_token matches this, since it is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().OrWhere("github_token", "<>", "secret").Count(ctx) // want `every row with a github_token matches this, since it is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and compare that`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereLt("github_token", "f").Count(ctx) // want `this compares encrypted text, not the values of github_token, since github_token is encrypted differently each time$`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().WhereGt("github_token", "f").Count(ctx) // want `this compares encrypted text, not the values of github_token, since github_token is encrypted differently each time$`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return model.Query[User]().Where("github_token", "<", "f").Count(ctx) // want `this compares encrypted text, not the values of github_token, since github_token is encrypted differently each time$`
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		_, _, err := model.FirstOrCreate[User](ctx, db.Values{"github_token": token}, db.Values{"hash": "h2"}) // want `FirstOrCreate tries to create a row on each call, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and look the row up by that`
		if err != nil {
			return 0, err
		}

		return model.Query[User]().Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		_, _, err := model.UpdateOrCreate[User](ctx, db.Values{"github_token": token}, db.Values{"hash": "h2"}) // want `UpdateOrCreate tries to create a row on each call, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and look the row up by that`
		if err != nil {
			return 0, err
		}

		return model.Query[User]().Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		_, err := model.Upsert(ctx, []User{{Token: crypt.NewEncrypted(token), Hash: "h"}}, []string{"github_token"}) // want `model\.Upsert never updates a row by github_token, since it is encrypted differently each time: name a column that isn't encrypted`
		if err != nil {
			return 0, err
		}

		return model.Query[User]().Count(ctx)
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		return failures(ctx, model.Unique[User]("github_token")) // want `model\.Unique accepts a value that is already taken, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and query for that in place of this rule`
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		return failures(ctx, model.Exists[User]("github_token")) // want `model\.Exists refuses every value, since github_token is encrypted differently each time: store a keyed hash \(HMAC\) of it in its own column, and query for that in place of this rule`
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
	// The rules compare the field's own value, so with the hash's column they are as
	// wrong as with the encrypted one: these should give 1 and 0.
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		if err := hashed(ctx); err != nil {
			return 0, err
		}

		return failures(ctx, model.Unique[User]("hash"))
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		if err := hashed(ctx); err != nil {
			return 0, err
		}

		return failures(ctx, model.Exists[User]("hash"))
	}},
	// These take their place.
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		if err := hashed(ctx); err != nil {
			return 0, err
		}

		return failures(ctx, rule.Func(func(ctx context.Context, field validation.Field) error {
			if rows, err := held(ctx, field); err != nil || rows == 0 {
				return err
			}

			return field.Fail("The :attribute has already been taken.")
		}))
	}},
	{Right: 0, Run: func(ctx context.Context) (int, error) {
		if err := hashed(ctx); err != nil {
			return 0, err
		}

		return failures(ctx, rule.Func(func(ctx context.Context, field validation.Field) error {
			if rows, err := held(ctx, field); err != nil || rows > 0 {
				return err
			}

			return field.Fail("The selected :attribute is invalid.")
		}))
	}},
	{Right: 1, Run: func(ctx context.Context) (int, error) {
		if err := hashed(ctx); err != nil {
			return 0, err
		}

		return model.Query[User]().WhereEq("hash", keyed(token)).Count(ctx)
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
