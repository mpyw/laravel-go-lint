// Package members holds the model of package cursor, and a function of another
// package that queries with the context that it is given.
package members

import (
	"context"

	"go.laravel.com/db"
)

// A Member is a row of the table members.
type Member struct {
	ID   int64
	Name string
}

// Forget deletes a member.
func Forget(ctx context.Context, id int64) error {
	_, err := db.Table("members").WhereEq("id", id).Delete(ctx)
	return err
}
