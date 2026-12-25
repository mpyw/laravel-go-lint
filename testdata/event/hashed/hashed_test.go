package hashed

import (
	"context"

	"go.laravel.com/slack"
)

// scripted is an action of a test.
type scripted struct{}

func (scripted) ActionName() string { return "scripted#1" }

func (scripted) Handle(context.Context, *slack.Interaction) error { return nil }

var _ slack.Action = scripted{}
