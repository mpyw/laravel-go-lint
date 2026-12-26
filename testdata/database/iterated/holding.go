package iterated

import (
	"context"

	"go.laravel.com/db"
)

// Holding has two mistakes in one loop, and a report of each: it drops the error, and it
// queries in the transaction that its cursor holds.
func Holding(ctx context.Context) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		for range db.Cursor[row](tx, "select title from posts") { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of Cursor: write for _, err := range, and return err when it isn't nil`
			for i := range 2 {
				_, err := db.Table("posts").WhereEq("id", i).Delete(tx) // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
				return err
			}
		}
		return nil
	})
}
