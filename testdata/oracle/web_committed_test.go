package oracle_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"example.com/app/web/committed"
)

// TestAFailedResponseIsCommitted runs each case of package committed on tables whose items
// have one number already, so that the write of the item fails. A case with a want must
// answer with a failure and keep its order. The database is SQLite. PostgreSQL refuses to
// commit a transaction after a failed statement, so no order is kept there, and the response
// is lost.
//
// committed.Silent isn't here: the analyzer is silent on it.
func TestAFailedResponseIsCommitted(t *testing.T) {
	for _, c := range committed.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			if len(wantsWithin(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			conn := transactionConn(t)
			ctx := conn.Context(t.Context())
			for _, statement := range []string{
				"create table orders (id integer primary key, number text)",
				"create table items (id integer primary key, number text unique)",
				"insert into items (number) values ('taken')",
			} {
				if _, err := conn.Exec(ctx, statement); err != nil {
					t.Fatal(err)
				}
			}
			response := c(web.NewRequest(httptest.NewRequestWithContext(ctx, "POST", "/", nil)))
			if response.Status < http.StatusBadRequest {
				t.Errorf("the case answers %d", response.Status)
			}
			if orders, err := db.Table("orders").Count(ctx); orders != 1 || err != nil {
				t.Errorf("an analyzer says that the order is committed, but %d are, %v", orders, err)
			}
		})
	}
}
