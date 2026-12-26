// Package unitless gives the framework durations without a unit.
package unitless

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

// Name is the name of the lock, and the key of the value, of each case.
const Name = "reports"

const (
	seconds               = 10
	brief                 = 10 * time.Second
	named   time.Duration = 5000000000
)

// Lifetimes take the lock, and leave it. One with a want leaves it free for others.
var Lifetimes = []func(ctx context.Context) error{
	func(ctx context.Context) error { return cache.Lock(Name, 10).Block(ctx, time.Second) },              // want `^cache\.Lock gets 10 nanoseconds, since the number has no unit: write its unit, as in 10\*time\.Second$`
	func(ctx context.Context) error { return cache.Use("memory").Lock(Name, 1).Block(ctx, time.Second) }, // want `^Lock gets 1 nanosecond, since the number has no unit: write its unit, as in 1\*time\.Second$`
	func(ctx context.Context) error { return cache.Lock(Name, seconds*6).Block(ctx, time.Second) },       // want `^cache\.Lock gets 60 nanoseconds, since the number has no unit: write its unit, as in \(seconds \* 6\)\*time\.Second$`
	func(ctx context.Context) error {
		return (cache.Lock(Name, time.Duration(seconds))).Block(ctx, time.Second) // want `^cache\.Lock gets 10 nanoseconds, since the number has no unit: write its unit, as in time\.Duration\(seconds\)\*time\.Second$`
	},
	func(ctx context.Context) error {
		lock := cache.Lock(Name, 10) // want `^cache\.Lock gets 10 nanoseconds, since the number has no unit: write its unit, as in 10\*time\.Second$`

		return lock.Block(ctx, time.Second)
	},
	func(ctx context.Context) error {
		return take(ctx, cache.Lock(Name, 10)) // want `^cache\.Lock gets 10 nanoseconds, since the number has no unit: write its unit, as in 10\*time\.Second$`
	},
	func(ctx context.Context) error {
		lock := cache.Lock(Name, time.Minute)
		if err := lock.Block(ctx, time.Second); err != nil {
			return err
		}
		_, err := lock.RefreshFor(ctx, 60) // want `^RefreshFor gets 60 nanoseconds, since the number has no unit: write its unit, as in 60\*time\.Second$`

		return err
	},

	func(ctx context.Context) error { return cache.Lock(Name, seconds*time.Second).Block(ctx, time.Second) },
	func(ctx context.Context) error { return cache.Lock(Name, brief).Block(ctx, time.Second) },
	func(ctx context.Context) error { return cache.Lock(Name, named).Block(ctx, time.Second) },
	func(ctx context.Context) error { return cache.Lock(Name, 60_000_000_000).Block(ctx, time.Second) },
	// The lifetime of the lock is that of RefreshFor.
	func(ctx context.Context) error {
		_, err := cache.Lock(Name, 1).RefreshFor(ctx, time.Minute)

		return err
	},
}

// Waits wait for the lock, which another holds and soon releases. One with a want fails.
var Waits = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		return cache.Lock(Name, time.Minute).Block(ctx, 5) // want `^Block gets 5 nanoseconds, since the number has no unit: write its unit, as in 5\*time\.Second$`
	},
	func(ctx context.Context) error {
		return (cache.Lock(Name, time.Minute).BlockRun)(ctx, 5, idle) // want `^BlockRun gets 5 nanoseconds, since the number has no unit: write its unit, as in 5\*time\.Second$`
	},

	func(ctx context.Context) error { return cache.Lock(Name, time.Minute).Block(ctx, 5*time.Second) },
	func(ctx context.Context) error {
		return cache.Lock(Name, time.Minute).BlockRun(ctx, 5*time.Second, idle)
	},
}

// Values store a value. One with a want is gone at once.
var Values = []func(ctx context.Context) error{
	func(ctx context.Context) error { return cache.Put(ctx, Name, 1, 60) }, // want `^cache\.Put gets 60 nanoseconds, since the number has no unit: write its unit, as in 60\*time\.Second$`
	func(ctx context.Context) error {
		// This is a month in seconds, and more than a millisecond in nanoseconds.
		_, err := cache.Use("memory").Remember(ctx, Name, 2592000, count) // want `^Remember gets 2592000 nanoseconds, since the number has no unit: write its unit, as in 2592000\*time\.Second$`

		return err
	},
	func(ctx context.Context) error {
		_, err := cache.Flexible(ctx, Name, 60, 5*60, count) // want `^cache\.Flexible gets 60 nanoseconds, since the number has no unit: write its unit, as in 60\*time\.Second` `^cache\.Flexible gets 300 nanoseconds, since the number has no unit: write its unit, as in \(5 \* 60\)\*time\.Second`

		return err
	},

	func(ctx context.Context) error { return cache.Put(ctx, Name, 1, 60*time.Second) },
	func(ctx context.Context) error {
		_, err := cache.Remember(ctx, Name, time.Hour, count)

		return err
	},
}

func count(context.Context) (int, error) { return 1, nil }

func idle(context.Context) error { return nil }

// take takes a lock that another function made.
func take(ctx context.Context, lock *cache.AtomicLock) error { return lock.Block(ctx, time.Second) }
