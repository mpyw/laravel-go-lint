package setup_test

import (
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/auth/setup"
)

// The drivers never call AFact.
func TestFact(*testing.T) { new(setup.Fact).AFact() }
