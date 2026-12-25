package oracle_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/json/fetched"
)

// TestAModelFromTheCacheLosesItsHiddenColumns calls each case of package fetched twice, so
// that the second call finds the model in the cache. One with a want then reads an empty
// password, or empties it in the row.
func TestAModelFromTheCacheLosesItsHiddenColumns(t *testing.T) {
	app, err := queueApp(laravel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	ctx := app.Context(t.Context())
	if _, err := db.Exec(ctx, "create table users (id integer primary key, name text not null, password text not null)"); err != nil {
		t.Fatal(err)
	}
	for _, c := range slices.Concat(fetched.Cases, []func(context.Context) error{fetched.Declared}, fetched.Right) {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("cached:%d", line), func(t *testing.T) {
			for _, statement := range []string{"delete from users", "insert into users (id, name, password) values (1, 'one', 'hash')"} {
				if _, err := db.Exec(ctx, statement); err != nil {
					t.Fatal(err)
				}
			}
			if err := c(ctx); err != nil {
				t.Fatal(err)
			}
			fetched.Read = nil
			if err := c(ctx); err != nil {
				t.Fatal(err)
			}
			row, err := model.Find[fetched.User](ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			lost := row.Password == "" || slices.Contains(fetched.Read, "")
			if reported := len(wantsWithin(t, file, line)) > 0; reported != lost {
				t.Errorf("an analyzer reports the case: %t, and the second call reads %q and leaves the password %q", reported, fetched.Read, row.Password)
			}
		})
	}
}
