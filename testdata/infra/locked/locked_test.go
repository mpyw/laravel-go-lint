package locked

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

// released tells whether another owner than the lock's can release it. A test may ask
// for that on purpose.
func released(ctx context.Context) (bool, error) {
	return cache.Lock(Name, time.Minute).Release(ctx)
}

var _ = released
