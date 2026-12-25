package writing

import (
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// A test sets the configuration that the handler under test reads.
func TestCases(t *testing.T) {
	set := func(r *web.Request) { config.From(r).App.Name = "a" }
	_ = set
}
