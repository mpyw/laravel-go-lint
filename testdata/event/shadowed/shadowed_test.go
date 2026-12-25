package shadowed

import (
	"testing"

	"go.laravel.com/routing"

	"example.com/app/event/billing"
)

// A test may show which pattern counts.
func TestTheFirstPatternCounts(*testing.T) {
	channel := &routing.Channels{}
	channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
	channel.PrivateRequest("orders.latest", billing.Asks("orders.latest"))
}
