package expired

import (
	"testing"

	"go.laravel.com/workflow"
)

// A test may make a link that has expired.
func TestExpired(t *testing.T) { workflow.WebhookURL(t.Context(), token, workflow.Expires(0)) }
