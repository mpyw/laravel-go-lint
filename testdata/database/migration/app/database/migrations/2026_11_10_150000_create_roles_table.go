package migrations

import "context"

type roles struct{}

// It runs under another name. Nothing runs down.
func (roles) up(context.Context) error { return nil }

func down(context.Context) error { return nil }
