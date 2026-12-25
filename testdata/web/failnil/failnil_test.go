package failnil

import (
	"testing"

	"go.laravel.com/web"
)

// A test may give Fail nil to see what it answers.
func TestFailNil(t *testing.T) {
	if res := web.Fail(nil); res.Status != 500 {
		t.Fatal(res.Status)
	}
}
