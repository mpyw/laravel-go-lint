package unitless

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/httpclient"
	"go.laravel.com/middleware"
	"go.laravel.com/queue"
	"go.laravel.com/urls"
	"go.laravel.com/workflow"

	"example.com/app/infra/unitless/periods"
)

const (
	typed  time.Duration = 60
	twice                = 2 * typed
	micros               = int64(50 * time.Microsecond)
	first  time.Duration = iota + 1
	second
)

// given gives other parts of the framework durations.
func given(ctx context.Context, cfg *config.Config, run *workflow.Run, store cache.Store, pair func() (int, time.Duration)) []any {
	cfg.Session.Lifetime, cfg.Session.Driver = 120, "file"                // want `^Lifetime gets 120 nanoseconds, since the number has no unit: write its unit, as in 120\*time\.Second`
	cfg.Session.Lifetime += 30                                            // want `^Lifetime gets 30 nanoseconds, since the number has no unit: write its unit, as in 30\*time\.Second`
	(cfg.Session.Lifetime) -= 15                                          // want `^Lifetime gets 15 nanoseconds, since the number has no unit: write its unit, as in 15\*time\.Second`
	_ = cache.Put(ctx, Name, 1, typed)                                    // want `^cache\.Put gets 60 nanoseconds, since the number has no unit: write its unit, as in typed\*time\.Second`
	_ = cache.Put(ctx, Name, 1, twice)                                    // want `^cache\.Put gets 120 nanoseconds, since the number has no unit: write its unit, as in twice\*time\.Second`
	_ = cache.Put(ctx, Name, 1, periods.Bare)                             // want `^cache\.Put gets 60 nanoseconds, since the number has no unit: write its unit, as in periods\.Bare\*time\.Second`
	link, err := urls.TemporarySignedRoute(ctx, "invoice", 3600, "id", 1) // want `^urls\.TemporarySignedRoute gets 3600 nanoseconds, since the number has no unit: write its unit, as in 3600\*time\.Second`
	_ = store.Put(ctx, Name, nil, 60)                                     // want `^Put gets 60 nanoseconds, since the number has no unit: write its unit, as in 60\*time\.Second`
	_ = run.Sleep(30)                                                     // want `^Sleep gets 30 nanoseconds, since the number has no unit: write its unit, as in 30\*time\.Second`
	client := httpclient.Retry(3, 100, 5*time.Second).Timeout(30)         // want `^httpclient\.Retry gets 100 nanoseconds, since the number has no unit: write its unit, as in 100\*time\.Second` `^Timeout gets 30 nanoseconds, since the number has no unit: write its unit, as in 30\*time\.Second`

	return []any{
		link, err, client,
		cookie.New("seen", "1", 31536000), // want `^cookie\.New gets 31536000 nanoseconds, since the number has no unit: write its unit, as in 31536000\*time\.Second`
		queue.Options{
			Tries:     3,
			UniqueFor: 3600,                                       // want `^UniqueFor gets 3600 nanoseconds, since the number has no unit: write its unit, as in 3600\*time\.Second`
			Timeout:   (120),                                      // want `^Timeout gets 120 nanoseconds, since the number has no unit: write its unit, as in 120\*time\.Second`
			Backoff:   []time.Duration{10, 1: 60, 2: time.Minute}, // want `^Backoff gets 10 nanoseconds, since the number has no unit: write its unit, as in 10\*time\.Second` `^Backoff gets 60 nanoseconds, since the number has no unit: write its unit, as in 60\*time\.Second`
		},
		cookie.New("seen", "1", 60),                                    // want `^cookie\.New gets 60 nanoseconds, since the number has no unit: write its unit, as in 60\*time\.Second`
		middleware.CacheHeaders{MaxAge: 3600, SharedMaxAge: time.Hour}, // want `^MaxAge gets 3600 nanoseconds, since the number has no unit: write its unit, as in 3600\*time\.Second`
		queue.Release(10),                                              // want `^queue\.Release gets 10 nanoseconds, since the number has no unit: write its unit, as in 10\*time\.Second`
		queue.Release(time.Duration(seconds)),                          // want `^queue\.Release gets 10 nanoseconds, since the number has no unit: write its unit, as in time\.Duration\(seconds\)\*time\.Second`

		// These have a unit, or may have, or are meant in nanoseconds.
		queue.Release(time.Duration(micros)),
		queue.Release(second),
		queue.Release(periods.Short),
		queue.Release(time.Duration(periods.Micros)),
		queue.Release(0),
		queue.Release(-1),
		queue.Release(time.Nanosecond),
		queue.Release(5_000_000),
		queue.Release(100 * 86400 * 1000),
		config.Database{TimePrecision: 1},
	}
}

type options struct{ Timeout time.Duration }

// unsure has mistakes that aren't seen, or that may be none.
func unsure(ctx context.Context, wait func(time.Duration), waits ...time.Duration) []any {
	// These are numbers of times, and a map's keys are no fields.
	job := queue.Options{Timeout: time.Minute, Backoff: waits}
	job.Timeout *= 2
	job.Timeout /= 2
	job.Timeout %= 1000
	job.Timeout <<= 3
	limits := map[time.Duration]int{job.Timeout: 60, typed: 60}

	job.Backoff[0] = 10
	short := 60 * time.Nanosecond
	wait(60)
	time.Sleep(60)
	own := options{Timeout: 60}
	own.Timeout = 90
	unread := cache.Lock(Name, 1)
	_ = unread.Owner()
	_, _ = cache.Lock(Name, 1).IsLocked(ctx)
	release := queue.Release

	return []any{limits, job, own, httpclient.Timeout(short), httpclient.Retry(3, waits...), release(60)}
}

var _, _ = given, unsure
