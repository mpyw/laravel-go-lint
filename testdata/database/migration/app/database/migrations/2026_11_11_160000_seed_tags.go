package migrations

import (
	"context"
	"encoding/gob"
)

type seeder struct{}

func init() { gob.Register(seeder{}) }

// Another package may call it on a value that init gives away.
func (seeder) Seed(ctx context.Context) error { return seedTags(ctx) }

func seedTags(context.Context) error { return nil }
