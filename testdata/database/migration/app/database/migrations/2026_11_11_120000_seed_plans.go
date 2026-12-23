package migrations

import "context"

func init() { register(seedPlans) }

// The program runs it from what init registers.
func seedPlans(context.Context) error { return nil }
