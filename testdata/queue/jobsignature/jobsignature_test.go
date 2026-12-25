package jobsignature

import (
	"context"
	"testing"

	"go.laravel.com/queue"
)

type fake struct{ Based }

func (fake) Handle(context.Context) error { return nil }

type tested struct{}

func (tested) Handle(context.Context) error { return nil }

func (tested) JobOptions(context.Context) queue.Options { // want `the queue never calls the JobOptions method of jobsignature\.tested, since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions\(\) queue\.Options$`
	return queue.Options{Tries: 5}
}

// TestRetried calls a JobOptions method itself, which keeps its report.
func TestRetried(t *testing.T) {
	if got := (Retried{}).JobOptions(t.Context()); got.Tries != 5 {
		t.Errorf("the job has %d tries", got.Tries)
	}
	_, _ = fake{}, tested{}
}
