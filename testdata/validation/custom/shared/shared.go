// Package shared holds a rule that the forms of package custom are given.
package shared

import (
	"context"

	"go.laravel.com/validation"
)

// Accepted is a rule that always fails, and whose Implicit has a pointer receiver.
type Accepted struct{}

// Validate fails.
func (Accepted) Validate(_ context.Context, f validation.Field) error { return f.Fail("No.") }

// Implicit asks for the rule on a blank field.
func (*Accepted) Implicit() bool { return true }
