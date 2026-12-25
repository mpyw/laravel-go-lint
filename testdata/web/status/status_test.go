package status

import (
	"testing"

	"go.laravel.com/web"
)

// A test may give a status to see what is answered.
func TestAnyStatus(t *testing.T) {
	if web.Abort(200).Status != 500 {
		t.Fatal("the status is kept")
	}
}
