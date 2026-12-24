package tag

import (
	"context"

	"go.laravel.com/model"
)

// BasedPost embeds the framework's base struct, model.Model, which adds no
// column, so its owner relationship's default key reads a field it lacks.
type BasedPost struct {
	model.Model
	ID    int64
	Owner *Owner `model:"belongs_to"` // want `the owner relationship reads BasedPost's owner_id column, but BasedPost has no field for it(?<hint> \(add the field OwnerID to BasedPost, or name its column with foreign_key\))$`
}

// BasedPlain embeds model.Model and has no tagged field of its own, so it
// has no field to report on. The framework reads it.
type BasedPlain struct {
	*model.Model
	ID   int64
	Name string
}

func init() {
	Triggers["BasedPost"] = func(context.Context) { model.Related[Owner](&BasedPost{ID: 1}, "owner") }
	Triggers["BasedPlain"] = func(context.Context) { model.Query[BasedPlain]().Where("name", "=", "x") }
}
