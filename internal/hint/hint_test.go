package hint_test

import (
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/hint"
)

func TestAdd(t *testing.T) {
	for _, c := range []struct {
		words string
		hints []string
		want  string
	}{
		{"no channel sends it", nil, "no channel sends it"},
		{"no channel sends it", []string{""}, "no channel sends it"},
		{"no channel sends it", []string{"remove the &"}, "no channel sends it (remove the &)"},
		{"no channel sends it", []string{"", "a", "b"}, "no channel sends it (a) (b)"},
		{"", []string{"remove the &"}, ""},
	} {
		if got := hint.Add(c.words, c.hints...); got != c.want {
			t.Errorf("Add(%q, %q) = %q, want %q", c.words, c.hints, got, c.want)
		}
	}
}
