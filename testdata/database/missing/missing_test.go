package missing

import (
	"database/sql"
	"testing"
)

// A test may show that the two differ.
func TestDiffer(t *testing.T) {
	_, err := users().First[User](t.Context())
	if err == sql.ErrNoRows {
		t.Fatal("the same")
	}
}
