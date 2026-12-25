// Package shared has a seeder that another package lists.
package shared

import "context"

// Users does nothing.
func Users(context.Context) error { return nil }
