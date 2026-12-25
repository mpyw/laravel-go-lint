package unread

import (
	"time"

	"go.laravel.com/queue"
)

// A tested has a wait for a test to see what that does.
type tested struct{ Failing }

// JobOptions gives the job a wait.
func (tested) JobOptions() queue.Options {
	return queue.Options{Backoff: []time.Duration{time.Second}}
}

var _ = tested{}
