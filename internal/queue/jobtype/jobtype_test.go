package jobtype_test

import (
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// A type of another module has no fix at its method, which leaves one fix, without an "or".
func TestOrJoinsOnlyTheFixesThatThereAre(t *testing.T) {
	for _, tt := range []struct{ fix, other, want string }{
		{"list it", "declare it", "list it, or declare it"},
		{"list it", "", "list it"},
		{"", "declare it", "declare it"},
	} {
		if got := jobtype.Or(tt.fix, tt.other); got != tt.want {
			t.Errorf("Or(%q, %q) = %q, not %q", tt.fix, tt.other, got, tt.want)
		}
	}
}
