// Package locked takes and releases the locks of go.laravel.com/cache.
package locked

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

// Name is the name of the lock that each case takes.
const Name = "reports"

// Releases take the lock and release it. One with a want leaves it held.
var Releases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		if err := cache.Lock(Name, time.Minute).Block(ctx, time.Second); err != nil {
			return err
		}
		defer cache.Lock(Name, time.Minute).Release(ctx) // want `^this Release never frees the lock, since this is another cache\.Lock than the one that acquired it: call Release on that one, or, in another process, on cache\.RestoreLock with its Owner$`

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
		_, err := lock.Acquire(ctx) // want `^two processes can run this work at once, since the first result of Acquire is dropped: go on only when it is true$`
		if err != nil {
			return err
		}
		defer lock.Release(ctx)
		work()

		return nil
	},
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		if _, err := (lock.Acquire(ctx)); err != nil { // want `^two processes can run this work at once, since the first result of Acquire is dropped: go on only when it is true`
			return err
		}
		defer func() { _, _ = lock.Release(ctx) }()
		work()

		return nil
	},
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		lock.Acquire(ctx) // want `^two processes can run this work at once, since the first result of Acquire is dropped: go on only when it is true`
		defer lock.Release(ctx)
		work()

		return nil
	},
	guarded,
	func(ctx context.Context, work func()) error {
		lock := cache.Lock(Name, time.Minute)
		lock.Block(ctx, time.Millisecond) // want `^two processes can run this work at once, since the error of Block is dropped: go on only when it is nil$`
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
	common.Acquire(ctx) // want `^two processes can run this work at once, since the first result of Acquire is dropped: go on only when it is true`
	defer common.Release(ctx)
	work()

	return nil
}

func taken(ok bool, err error) bool { return ok && err == nil }

func idle(context.Context) error { return nil }

// take takes a lock that another function made.
func take(ctx context.Context, lock *cache.AtomicLock) error { return lock.Block(ctx, time.Second) }
