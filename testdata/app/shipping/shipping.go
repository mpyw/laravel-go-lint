// Package shipping holds a function of an application that reaches an HTTP request
// through another package. It imports no package of the framework.
package shipping

import (
	"context"

	"example.com/app/app/webhooks"
)

// Announce tells url of a shipped order.
func Announce(ctx context.Context, url string) error { return webhooks.Send(ctx, url) }
