package authorized

import (
	"testing"

	"go.laravel.com"
	"go.laravel.com/routing"

	"example.com/app/event/subscribed"
)

// The report is where the program gives the function to an application, and not here.
func TestOrders(*testing.T) {
	subscribed.Orders(&routing.Channels{})
	_ = laravel.Routes{Channels: subscribed.Orders}
}
