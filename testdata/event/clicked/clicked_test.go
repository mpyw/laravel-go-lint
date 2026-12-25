package clicked

import (
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
)

type fake struct{ actions.Approve }

// A test may have a button of its own, which nobody clicks.
var _ = slack.Button{Label: "Fake", Action: fake{}}
