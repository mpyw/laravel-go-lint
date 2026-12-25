// Package missing compares the errors of queries with sql.ErrNoRows. The oracle
// runs each case of Cases on an empty table, and reads whether the missing row
// takes the branch.
package missing

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// User is a model of the table users.
type User struct {
	ID   int64
	Name string
}

func users() *db.Query { return db.Table("users") }

// Each case reports whether it took the missing row for one, and gives the
// error that it compared.

func equal(ctx context.Context) (bool, error) {
	_, err := users().First[User](ctx)

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since First returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func reversed(ctx context.Context) (bool, error) {
	_, err := users().Find[User](ctx, 1)

	return sql.ErrNoRows == err, err // want `this never matches a missing row, since Find returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func unequal(ctx context.Context) (bool, error) {
	_, err := users().Sole[User](ctx)
	if err != nil && err != sql.ErrNoRows { // want `this is true for a missing row too, since Sole returns a \*db.NotFoundError, not sql.ErrNoRows itself: use !errors.Is\(err, sql.ErrNoRows\)`
		return false, err
	}

	return true, err
}

func switched(ctx context.Context) (bool, error) {
	var user User
	err := users().FirstInto(ctx, &user)
	switch err {
	case sql.ErrNoRows: // want `this case never matches a missing row, since FirstInto returns a \*db.NotFoundError, not sql.ErrNoRows itself: use case errors.Is\(err, sql.ErrNoRows\) in a switch without a value`
		return true, err
	}

	return false, err
}

func valued(ctx context.Context) (bool, error) {
	_, err := users().Value[string](ctx, "name")

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since Value returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func soleInto(ctx context.Context) (bool, error) {
	var user User
	err := users().SoleInto(ctx, &user)
	taken := err == sql.ErrNoRows // want `this never matches a missing row, since SoleInto returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`

	return taken, err
}

func findInto(ctx context.Context) (bool, error) {
	var user User
	err := users().FindInto(ctx, &user, 1)

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since FindInto returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func selected(ctx context.Context) (bool, error) {
	_, err := db.SelectOne[User](ctx, "select * from users")

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since db.SelectOne returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func selectedInto(ctx context.Context) (bool, error) {
	var user User
	err := db.SelectOneInto(ctx, &user, "select * from users")

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since db.SelectOneInto returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func onConnection(ctx context.Context) (bool, error) {
	_, err := db.From(ctx).SelectOne[User](ctx, "select * from users")

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since SelectOne returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func onConnectionInto(ctx context.Context) (bool, error) {
	var user User
	err := db.From(ctx).SelectOneInto(ctx, &user, "select * from users")

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since SelectOneInto returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func found(ctx context.Context) (bool, error) {
	_, err := model.Find[User](ctx, 1)

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since model.Find returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func builderFirst(ctx context.Context) (bool, error) {
	_, err := model.Query[User]().Where("name", "=", "a").First(ctx)

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since First returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func builderFind(ctx context.Context) (bool, error) {
	_, err := model.Query[User]().Find(ctx, 1)

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since Find returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func builderSole(ctx context.Context) (bool, error) {
	_, err := model.Query[User]().Sole(ctx)

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since Sole returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func builderValue(ctx context.Context) (bool, error) {
	_, err := model.Query[User]().Value[string](ctx, "name")

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since Value returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func refreshed(ctx context.Context) (bool, error) {
	err := model.Refresh(ctx, &User{ID: 1})

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since model.Refresh returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

func fresh(ctx context.Context) (bool, error) {
	_, err := model.Fresh(ctx, &User{ID: 1})

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since model.Fresh returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

// either has the error of one query or of another, or none.
func either(ctx context.Context) (bool, error) {
	var err error
	if ctx != nil {
		_, err = users().First[User](ctx)
	}

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since First returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

// looped keeps the error of the last query of a loop.
func looped(ctx context.Context) (bool, error) {
	var err error
	for id := range 2 {
		if id == 1 {
			_, err = users().Find[User](ctx, id)
		}
	}

	return err == sql.ErrNoRows, err // want `this never matches a missing row, since Find returns a \*db.NotFoundError, not sql.ErrNoRows itself: use errors.Is\(err, sql.ErrNoRows\)`
}

// wrapped uses errors.Is, which matches.
func wrapped(ctx context.Context) (bool, error) {
	_, err := users().First[User](ctx)

	return errors.Is(err, sql.ErrNoRows), err
}

// Cases are the cases that fail to find a row.
var Cases = []func(context.Context) (bool, error){
	equal, reversed, unequal, switched, valued, soleInto, findInto, selected, selectedInto,
	onConnection, onConnectionInto, found, builderFirst, builderFind, builderSole, builderValue,
	refreshed, fresh, either, looped, wrapped,
}
