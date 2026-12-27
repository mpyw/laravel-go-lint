package delayed

import (
	"context"

	"go.laravel.com/mail"
)

// inTest sends a delayed email at once, as a test may on purpose.
func inTest(ctx context.Context) error { return mail.To(customer).Delay(soon).Send(ctx, welcome) }

var _ = inTest

// onceInTest gives a wait that no try needs, as a test may.
func onceInTest(ctx context.Context) error {
	return mail.To(customer).Tries(1).Backoff(soon).Queue(ctx, welcome)
}

var _ = onceInTest
