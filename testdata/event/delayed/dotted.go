package delayed

import (
	"context"

	. "go.laravel.com/notification"
)

func dotted(ctx context.Context) error {
	return OnQueue("low").Send(ctx, Welcome{}, customer) // want `^Send sends the notification at once, since only Queue reads what OnQueue sets`
}
