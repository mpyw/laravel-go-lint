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
func unsure(ctx context.Context, i importer, lifetime time.Duration, arguments func() (string, time.Duration), waits func() (context.Context, time.Duration)) error {
	// The lifetime is known only when the program runs, or one call gives it.
	if err := cache.Lock(Name, lifetime).Block(ctx, lifetime); err != nil {
		return err
	}
	if err := cache.Lock(arguments()).Block(waits()); err != nil {
		return err
	}
	block := cache.Lock(Name, time.Minute).Block
	if err := block(ctx, 5); err != nil {
		return err
	}

	// Another function may have taken the lock, or read the result.
	shared.Release(ctx)
	i.lock.Release(ctx)
	_, _ = i.lock.Acquire(ctx)
	defer i.lock.Release(ctx)
	again := cache.Lock(Name, time.Minute)
	release := again.Release
	_, _ = release(ctx)
	replaced := cache.Lock(Name, time.Minute)
	replaced = i.lock
	replaced.Release(ctx)

	// The lock is a mark that ends by itself, so nothing depends on who holds it.
	mark := cache.Lock("seen", time.Minute)
	_, _ = mark.Acquire(ctx)

	// The error is dropped on purpose.
	lock := cache.Lock(Name, time.Minute)
	_ = lock.Block(ctx, time.Second)
	defer lock.Release(ctx)

	// A lock that nobody takes needs no lifetime.
	_, _ = cache.Lock(Name, 1).IsLocked(ctx)
	unused := cache.Lock(Name, 1)
	_ = unused.Owner()

	// Each of two may be the one that took it.
	twice := cache.Lock(Name, time.Minute)
	if ok, err := twice.Acquire(ctx); err != nil || !ok {
		return err
	}
	_, _ = twice.Acquire(ctx)
	defer twice.Release(ctx)

	return nil
}

var _ = unsure
