// Package locked takes and releases the locks of go.laravel.com/cache.
package locked

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

// Name is the name of the lock that each case takes.
const Name = "reports"

const (
	seconds               = 10
	brief                 = 10 * time.Second
	named   time.Duration = 5000000000
)

// Lifetimes take the lock, and leave it. One with a want leaves it free for others.
var Lifetimes = []func(ctx context.Context) error{
	func(ctx context.Context) error { return cache.Lock(Name, 10).Block(ctx, time.Second) },              // want `^this lifetime of 10ns is over as soon as the lock is taken, so the lock keeps nobody out, since a number without a unit is in nanoseconds: multiply it by its unit, such as time\.Second$`
	func(ctx context.Context) error { return cache.Use("memory").Lock(Name, 1).Block(ctx, time.Second) }, // want `^this lifetime of 1ns is over`
	func(ctx context.Context) error { return cache.Lock(Name, seconds*6).Block(ctx, time.Second) },       // want `^this lifetime of 60ns is over`
	func(ctx context.Context) error {
		return (cache.Lock(Name, time.Duration(seconds))).Block(ctx, time.Second) // want `^this lifetime of 10ns is over`
	},
	func(ctx context.Context) error {
		lock := cache.Lock(Name, 10) // want `^this lifetime of 10ns is over`

		return lock.Block(ctx, time.Second)
	},
	func(ctx context.Context) error {
		return take(ctx, cache.Lock(Name, 10)) // want `^this lifetime of 10ns is over`
	},
	func(ctx context.Context) error {
		lock := cache.Lock(Name, time.Minute)
		if err := lock.Block(ctx, time.Second); err != nil {
			return err
		}
		_, err := lock.RefreshFor(ctx, 60) // want `^this lifetime of 60ns is over`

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
		return cache.Lock(Name, time.Minute).Block(ctx, 5) // want `^this wait of 5ns is over at once, so Block fails whenever another holds the lock, since a number without a unit is in nanoseconds: multiply it by its unit, such as time\.Second$`
	},
	func(ctx context.Context) error {
		return (cache.Lock(Name, time.Minute).BlockRun)(ctx, 5, idle) // want `^this wait of 5ns is over at once, so BlockRun fails`
	},

	func(ctx context.Context) error { return cache.Lock(Name, time.Minute).Block(ctx, 5*time.Second) },
	func(ctx context.Context) error {
		return cache.Lock(Name, time.Minute).BlockRun(ctx, 5*time.Second, idle)
	},
}

// Releases take the lock and release it. One with a want leaves it held.
var Releases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		if err := cache.Lock(Name, time.Minute).Block(ctx, time.Second); err != nil {
			return err
		}
		defer cache.Lock(Name, time.Minute).Release(ctx) // want `^this Release never frees the lock, since each cache\.Lock has an owner of its own, and only the owner that took a lock frees it: call Release on the lock that was acquired, or on one that cache\.RestoreLock makes with its Owner$`

		return idle(ctx)
	},
	func(ctx context.Context) error {
		if err := cache.Lock(Name, time.Minute).Block(ctx, time.Second); err != nil {
			return err
		}
		var lock = cache.Use("memory").Lock(Name, 1)
		if held, err := lock.IsLocked(ctx); err != nil || !held {
			return err
		}
		_, err := lock.Release(ctx) // want `^this Release never frees the lock`

		return err
	},

	func(ctx context.Context) error {
		lock := cache.Lock(Name, time.Minute)
		if err := lock.Block(ctx, time.Second); err != nil {
			return err
		}
		defer lock.Release(ctx)

		return idle(ctx)
	},
	func(ctx context.Context) error {
		lock := cache.Lock(Name, time.Minute)
		if err := take(ctx, lock); err != nil {
			return err
		}
		_, err := lock.Release(ctx)

		return err
	},
	func(ctx context.Context) error {
		lock := cache.Lock(Name, time.Minute)
		if err := lock.Block(ctx, time.Second); err != nil {
			return err
		}
		restored := cache.RestoreLock(Name, lock.Owner())
		_, err := restored.Release(ctx)

		return err
	},
	// ForceRelease frees the lock of any owner, whatever the lifetime is.
	func(ctx context.Context) error {
		if err := cache.Lock(Name, time.Minute).Block(ctx, time.Second); err != nil {
			return err
		}

		return cache.Lock(Name, 1).ForceRelease(ctx)
	},
}

// Guards do work while another holds the lock. One with a want does it all the same.
var Guards = []func(ctx context.Context, work func()) error{
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		_, err := lock.Acquire(ctx) // want `^the code after this Acquire runs while another holds the lock too, since the first result is dropped: read it, and go on only when it is true$`
		if err != nil {
			return err
		}
		defer lock.Release(ctx)
		work()

		return nil
	},
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		if _, err := (lock.Acquire(ctx)); err != nil { // want `^the code after this Acquire runs`
			return err
		}
		defer func() { _, _ = lock.Release(ctx) }()
		work()

		return nil
	},
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		lock.Acquire(ctx) // want `^the code after this Acquire runs`
		defer lock.Release(ctx)
		work()

		return nil
	},
	guarded,
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		lock.Block(ctx, time.Millisecond) // want `^the code after this Block runs while another holds the lock too, since the error is dropped: read it, and go on only when it is nil$`
		defer lock.Release(ctx)
		work()

		return nil
	},

	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		ok, err := lock.Acquire(ctx)
		if err != nil || !ok {
			return err
		}
		defer lock.Release(ctx)
		work()

		return nil
	},
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		if lock.Block(ctx, time.Millisecond) != nil {
			return nil
		}
		defer lock.Release(ctx)
		work()

		return nil
	},
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		if !taken(lock.Acquire(ctx)) {
			return nil
		}
		defer lock.Release(ctx)
		work()

		return nil
	},
	// IsOwned tells whether Acquire took the lock.
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		if _, err := lock.Acquire(ctx); err != nil {
			return err
		}
		defer lock.Release(ctx)
		if owned, err := lock.IsOwned(ctx); err != nil || !owned {
			return err
		}
		work()

		return nil
	},
	// So does a Refresh.
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		if _, err := lock.Acquire(ctx); err != nil {
			return err
		}
		defer lock.Release(ctx)
		if refreshed, err := lock.Refresh(ctx); err != nil || !refreshed {
			return err
		}
		work()

		return nil
	},
}

// common is one lock for every call.
var common = cache.Lock(Name, time.Minute)

func guarded(ctx context.Context, work func()) error {
	_, _ = common.Acquire(ctx) // want `^the code after this Acquire runs`
	defer common.Release(ctx)
	work()

	return nil
}

func taken(ok bool, err error) bool { return ok && err == nil }

func idle(context.Context) error { return nil }

// take takes a lock that another function made.
func take(ctx context.Context, lock *cache.AtomicLock) error { return lock.Block(ctx, time.Second) }
