package oracle_test

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"example.com/app/model/absent"
	absentfixed "example.com/app/model/absent/fixed"
)

// TestAnOmittedValueIsWritten runs each case of package absent with a request that sends
// nothing, on a row with a title and a vote. A case with a want must empty one of them,
// and the call that the report names, which package fixed has at the same place, neither.
//
// absent.Silent isn't here: the analyzer is silent on it.
func TestAnOmittedValueIsWritten(t *testing.T) {
	if len(absent.Cases) != len(absentfixed.Cases) {
		t.Fatal("a case has no call that follows its report")
	}
	kept := func(t *testing.T, store func(r *web.Request) error) bool {
		conn := transactionConn(t)
		ctx := conn.Context(t.Context())
		for _, statement := range []string{
			"create table posts (id integer primary key, title text not null, votes integer not null)",
			"insert into posts (title, votes) values ('Three', 1)",
		} {
			if _, err := conn.Exec(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
		request := httptest.NewRequestWithContext(ctx, "POST", "/", strings.NewReader("{}"))
		request.Header.Set("Content-Type", "application/json")
		if err := store(web.NewRequest(request)); err != nil {
			t.Fatal(err)
		}
		count, err := db.Table("posts").Where("title", "=", "Three").Where("votes", "=", 1).Count(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return count == 1
	}
	for _, c := range absent.Times {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("Times:%d", line), func(t *testing.T) {
			// The database refuses the zero value of some types.
			var refused error
			same := kept(t, func(r *web.Request) error {
				refused = c(r)

				return nil
			})
			if len(wantsWithin(t, file, line)) == 0 || same && refused == nil {
				t.Error("the case has no want, or the row is as it was")
			}
		})
	}
	for i, c := range absent.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			if len(wantsWithin(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			if kept(t, c) {
				t.Error("an analyzer says that the case writes a zero value, but the row is as it was")
			}
			if !kept(t, absentfixed.Cases[i]) {
				t.Error("the call that the report names changes the row")
			}
		})
	}
}
