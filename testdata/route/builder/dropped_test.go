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
	queue.Release(60) // want "Release only returns an error, so this call has no effect, and the code after it runs: return the error"

	return nil
}

// guest forgets the client that acts as the member.
func guest(client *laraveltest.Client, q *db.Query) {
	client.ActingAs(&Member{ID: "1"}) // want "ActingAs returns a new client and leaves the old one as it was, so this call has no effect: use the client it returns"
	q.Limit(3)                        // want "Limit returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"
}
