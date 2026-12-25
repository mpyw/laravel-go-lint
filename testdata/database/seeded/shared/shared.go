// Package shared has a seeder that another package lists.
package shared

import "context"

// Ran counts the runs of each function.
var Ran = map[string]int{}

// Users only counts its runs.
func Users(context.Context) error { Ran["shared"]++; return nil }
