package cached

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

func keep[T any](ctx context.Context, key string, value T) error {
	if err := cache.Put(ctx, key, value, time.Hour); err != nil {
		return err
	}
	_, _, err := cache.Get[T](ctx, key)

	return err
}

func arguments() (context.Context, string, any, time.Duration) {
	return context.Background(), "a", time.Second, time.Hour
}

// Unsure are calls that may store what can be read back, that fail for another reason
// first, or whose mistake isn't read.
func Unsure(ctx context.Context, c *cache.Cache, values map[string]any, reports chan *Report, ttl time.Duration) {
	_ = keep(ctx, "report", Report{})
	_ = cache.Put(ctx, "report", <-reports, time.Hour)
	_ = cache.PutMany(ctx, values, time.Hour)
	_ = cache.PutMany(ctx, map[string]any{"wait": time.Second}, -1)
	_ = cache.Put(arguments())
	_, _ = cache.Remember(ctx, "report", 0, report)
	_, _, _ = cache.Get[any](ctx, "a")
	_, _, _ = cache.Get[Report](ctx, "a")
	_, _, _ = cache.Get[*time.Duration](ctx, "a")
	// A key that isn't constant may be that of a later value, and one with a dot
	// can't be named.
	key := "a"
	_ = cache.Put(ctx, "a", map[string]any{key: time.Second, "b": 1}, time.Hour)
	_ = cache.Put(ctx, "a", map[string]any{"a.b": time.Second}, time.Hour)

	put := cache.Put
	_ = put(ctx, "a", Report{}, time.Hour)

	_ = (*cache.Cache).Put(c, ctx, "a", time.Second, time.Hour) // want `every caching of time\.Duration fails, since`
	_ = c.Put(ctx, "a", time.Second, ttl)                       // want `every caching of time\.Duration fails, since`
	_, _, _ = (*cache.Cache).Get[Level](c, ctx, "a")            // want `every read of a stored cached\.Level fails, since encoding/json/v2 can't decode it from the text that its own method writes: give cached\.Level an UnmarshalText method$`
}
