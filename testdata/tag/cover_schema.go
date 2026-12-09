package tag

import (
	"context"

	"go.laravel.com/model"
)

type MorphSum struct {
	ID            int64
	ImageableType string
	ImageableID   int64
	Imageable     Imageable `model:"morph_to"`
	Votes         *int64    `model:"sum=imageable.votes"` // want `MorphSum\.Votes aggregates a morph_to relationship, which refers to one model: filter with Has instead`
}

// MaxOfTitle's max takes a field of any type.
type MaxOfTitle struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Top   string `model:"max=posts.title"`
}

func init() {
	Triggers["MorphSum"] = func(context.Context) { model.Query[MorphSum]() }
	Triggers["MaxOfTitle"] = func(context.Context) { model.Query[MaxOfTitle]() }
}
