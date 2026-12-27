package configured

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/configured/actions"
)

// A test may list what it wants.
var _ = laravel.Options{SlackActions: []slack.Action{actions.Refund{}}}
