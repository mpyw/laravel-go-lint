/* A comment before the clause. */ package migrations // want "The migration in `database/migrations/2026_11_11_090000_create_votes_table.go` isn't in `All`, so `migrate` doesn't run it\\.(?<hint> \\(to run it, add \\{Name: \"2026_11_11_090000_create_votes_table\", Run: createVotesTable\\} to All\\))$"

import "context"

type votes struct{}

func (votes) init() error { return createVotesTable(context.Background()) }

func createVotesTable(context.Context) error { return nil }
