package acted

import (
	"go.laravel.com/slack"
)

// Unsure are elements whose action isn't known.
func Unsure(action slack.Action) []slack.Element {
	return []slack.Element{
		slack.Button{Label: "a", Action: action},
		slack.Button{Label: "a", URL: "https://example.com"},
		&slack.UsersSelect{Placeholder: "a", Action: Snooze{}}, // want `every message with the action acted\.Snooze fails, since`
	}
}
