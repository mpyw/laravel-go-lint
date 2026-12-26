package example1340

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/schedule"
	"go.laravel.com/task"
)

type Package struct{}

type SendEmails struct{}

func (SendEmails) Handle(context.Context) error { return nil }

func flush(context.Context) error { return nil }

func double(_ context.Context, n int) (int, error) { return 2 * n, nil }

func show(context.Context, int) error { return nil }

func fromCache(context.Context) (int, error) { return 1, nil }

func fromDisk(context.Context) (int, error) { return 1, nil }

var (
	run   func(context.Context) error
	expr  string
	name  string
	at    string
	every time.Duration
	more  []laravel.Tick
	items []int
	limit int
	fns   []func(context.Context) (int, error)
	_     = time.February
	_     *schedule.Schedule
	_     laravel.Tick
	_     task.TimeoutError
)

func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{
				Name:   "a",
				Every:  time.Second,
				Jitter: time.Second / 10,
				Run:    flush,
			},
		},
	}
}
