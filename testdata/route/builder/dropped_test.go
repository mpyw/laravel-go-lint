package builder

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queue"
)

// refused calls builders to see them panic.
func refused(t *testing.T, q *model.Builder[Post]) {
	for _, call := range []func(){
		func() { q.Where("titel", "=", "Hello") },
		func() { q.Where("titel", "=", "Hello").Limit(1) },
		func() { reassigned(q) },
		func() { numeric.FromInt(1).Div(numeric.MustParse("0.00"), 2) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			call()
		}()
	}
}

func reassigned(q *model.Builder[Post]) { q = q.Where("titel", "=", "Hello") }

// unchanged sees that a query stays as it was.
func unchanged(q *db.Query) {
	_ = q.Where("status", "=", "live")
}

func release() error {
	queue.Release(60) // want "this Release does nothing, since its error isn't returned: return it"

	return nil
}

// guest forgets the client that acts as the member.
func guest(client *laraveltest.Client, q *db.Query) {
	client.ActingAs(&Member{ID: "1"}) // want "this ActingAs changes nothing, since it returns a new client, which is dropped: use the client it returns"
	q.Limit(3)                        // want "this Limit changes nothing, since it returns a new query, which is dropped: use the query it returns"
}
