package unitless

import "go.laravel.com/queue"

// A test may want no wait to speak of.
var _ = queue.Release(1)
