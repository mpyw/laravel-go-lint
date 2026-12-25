package delayed

import (
	"context"

	"go.laravel.com/mail"
)

// inTest sends a delayed email at once, as a test may on purpose.
func inTest(ctx context.Context) error { return mail.To(customer).Delay(soon).Send(ctx, welcome) }

var _ = inTest
