package oracle_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"

	"example.com/app/infra/locked"
	"example.com/app/infra/unitless"
)

// The locks aren't an area of the oracle: cachelock reports in words of ours, since the
// framework says nothing.

// eachLock runs each of cases on an application of its own, whose cache is in memory, and
// says whether it has a want.
func eachLock[F any](t *testing.T, name string, cases []F, run func(t *testing.T, ctx context.Context, c F, reported bool)) {
	t.Helper()
	for _, c := range cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			app, err := queueApp(laravel.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			run(t, app.Context(t.Context()), c, len(wantsAt(t, file, line)) > 0)
		})
	}
}

// acquired tells whether another owner can take the lock now.
func acquired(t *testing.T, ctx context.Context) bool {
	t.Helper()
	ok, err := cache.Lock(locked.Name, time.Minute).Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return ok
}

// TestALockWithoutAUnitKeepsNobodyOut takes the lock as each case does. Another must be
// able to take it right after one with a want, and after no other.
func TestALockWithoutAUnitKeepsNobodyOut(t *testing.T) {
	eachLock(t, "Lifetimes", unitless.Lifetimes, func(t *testing.T, ctx context.Context, take func(context.Context) error, reported bool) {
		if err := take(ctx); err != nil {
			t.Fatal(err)
		}
		// The clock may not tell two moments apart that are this close.
		time.Sleep(time.Millisecond)
		if free := acquired(t, ctx); free != reported {
			t.Errorf("another takes the lock: %t, and an analyzer says that it can: %t", free, reported)
		}
	})
}

// TestAWaitWithoutAUnitFails waits for a lock that is free after a tenth of a second. A
// case with a want must fail, and any other must take the lock.
func TestAWaitWithoutAUnitFails(t *testing.T) {
	eachLock(t, "Waits", unitless.Waits, func(t *testing.T, ctx context.Context, wait func(context.Context) error, reported bool) {
		other := cache.Lock(locked.Name, time.Minute)
		if err := other.Block(ctx, time.Second); err != nil {
			t.Fatal(err)
		}
		done := make(chan error)
		go func() {
			time.Sleep(100 * time.Millisecond)
			_, err := other.Release(ctx)
			done <- err
		}()
		got := wait(ctx)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if (got != nil) != reported {
			t.Errorf("the wait gives %v, and an analyzer says that it fails: %t", got, reported)
		}
	})
}

// TestAValueWithoutAUnitIsGone stores a value as each case does. It must be there after
// that, but for a case with a want.
func TestAValueWithoutAUnitIsGone(t *testing.T) {
	eachLock(t, "Values", unitless.Values, func(t *testing.T, ctx context.Context, store func(context.Context) error, reported bool) {
		if err := store(ctx); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
		if there, err := cache.Has(ctx, unitless.Name); err != nil || there == reported {
			t.Errorf("the value is there: %t, %v, and an analyzer says that its lifetime has no unit: %t", there, err, reported)
		}
	})
}

// TestAReleaseByAnotherLockFreesNothing takes and releases the lock as each case does.
// It must be free after that, but for one with a want.
func TestAReleaseByAnotherLockFreesNothing(t *testing.T) {
	eachLock(t, "Releases", locked.Releases, func(t *testing.T, ctx context.Context, release func(context.Context) error, reported bool) {
		if err := release(ctx); err != nil {
			t.Fatal(err)
		}
		if free := acquired(t, ctx); free == reported {
			t.Errorf("the lock is free: %t, and an analyzer says that it never is: %t", free, reported)
		}
	})
}

// TestWorkRunsWithoutTheLock runs each case while another holds the lock. Its work must
// run when it has a want, and never otherwise. The lock must stay the other's.
func TestWorkRunsWithoutTheLock(t *testing.T) {
	eachLock(t, "Guards", locked.Guards, func(t *testing.T, ctx context.Context, guard func(context.Context, func()) error, reported bool) {
		other := cache.Lock(locked.Name, time.Minute)
		if err := other.Block(ctx, time.Second); err != nil {
			t.Fatal(err)
		}
		worked := false
		if err := guard(ctx, func() { worked = true }); err != nil {
			t.Fatal(err)
		}
		if worked != reported {
			t.Errorf("the work runs: %t, and an analyzer says that it does: %t", worked, reported)
		}
		if owned, err := other.IsOwned(ctx); err != nil || !owned {
			t.Errorf("the other holds the lock: %t, %v", owned, err)
		}
	})
}
