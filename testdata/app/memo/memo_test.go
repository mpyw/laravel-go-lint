package memo

import (
	"testing"

	"go.laravel.com"
)

// A test may call one where it is made, to see that it panics, say.
func TestOnce(t *testing.T) {
	if _, err := laravel.Once(count)(t.Context()); err != nil {
		t.Fatal(err)
	}
}
