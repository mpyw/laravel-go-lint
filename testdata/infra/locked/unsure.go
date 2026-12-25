package locked

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

type importer struct{ lock *cache.AtomicLock }

// shared is one lock for every call, and another package can take it too.
var shared = cache.Lock(Name, time.Minute)

// unsure has mistakes that aren't seen, or that may be none, so the oracle doesn't run
// them.
func unsure(ctx context.Context, i importer, later func(func(context.Context) (bool, error))) error {
	// Another function may have taken the lock, or read the result.
	shared.Release(ctx)
	i.lock.Release(ctx)
	_, _ = i.lock.Acquire(ctx)
	defer i.lock.Release(ctx)
	again := cache.Lock(Name, time.Minute)
	release := again.Release
	_, _ = release(ctx)
	handed := cache.Lock(Name, time.Minute)
	later(handed.Release)
	replaced := cache.Lock(Name, time.Minute)
	replaced = i.lock
	replaced.Release(ctx)

	// The lock is a mark that ends by itself, so nothing depends on who holds it.
	mark := cache.Lock("seen", time.Minute)
	mark.Acquire(ctx)

	// Acquire of a restored lock always fails.
	restored := cache.RestoreLock(Name, "")
	if _, err := restored.Acquire(ctx); err != nil {
		return err
	}
	defer restored.Release(ctx)

	// The results are dropped on purpose.
	dropped := cache.Lock(Name, time.Minute)
	_, _ = dropped.Acquire(ctx)
	defer dropped.Release(ctx)
	lock := cache.Lock(Name, time.Minute)
	_ = lock.Block(ctx, time.Second)
	defer lock.Release(ctx)

	// Each of two may be the one that took it.
	twice := cache.Lock(Name, time.Minute)
	if ok, err := twice.Acquire(ctx); err != nil || !ok {
		return err
	}
	_, _ = twice.Acquire(ctx)
	defer twice.Release(ctx)

	return nil
}

// free releases a lock that its caller took.
func free(ctx context.Context, lock *cache.AtomicLock) { lock.Release(ctx) }

var _, _ = unsure, free
