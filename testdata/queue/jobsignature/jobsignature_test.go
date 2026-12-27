package jobsignature

import "testing"

// TestRetried calls a JobOptions method itself, which gives the method no purpose of its own.
func TestRetried(t *testing.T) {
	if got := (Retried{}).JobOptions(t.Context()); got.Tries != 5 {
		t.Errorf("the job has %d tries", got.Tries)
	}
}
