package oracle_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/queue"
	"go.laravel.com/session"

	"example.com/app/queue/unread"
	"example.com/app/web/remembered"
)

// notePanic fails a case that panics, so that the cases after it run.
func notePanic(t *testing.T) {
	if p := recover(); p != nil {
		t.Errorf("the case panics: %v", p)
	}
}

// failing are the jobs of package unread, each with its JobOptions method, which has the
// want, if any. They are here, since a package that names the method itself has no report.
var failing = []struct{ job, at any }{
	{unread.Waiting{}, unread.Waiting.JobOptions},
	{&unread.Single{}, (*unread.Single).JobOptions},
	{unread.Counting{}, unread.Counting.JobOptions},
	{unread.Zero{}, unread.Zero.JobOptions},
	{unread.Either{}, unread.Either.JobOptions},
	{unread.Named{Seconds: 1}, unread.Named.JobOptions},
	{unread.Tried{}, unread.Tried.JobOptions},
	{unread.Windowed{}, unread.Windowed.JobOptions},
	{unread.Chosen{Tries: 2}, unread.Chosen.JobOptions},
	{unread.Lasting{}, unread.Lasting.JobOptions},
	{unread.Changed{}, unread.Changed.JobOptions},
}

// TestAJobWithASingleTryIgnoresTheseOptions runs each of failing on a worker. One with a
// want must run once, so that there is no wait and no second error. One without must run
// again.
func TestAJobWithASingleTryIgnoresTheseOptions(t *testing.T) {
	for _, c := range failing {
		t.Run(fmt.Sprintf("%T", c.job), func(t *testing.T) {
			defer notePanic(t)
			file, line := placeOf(c.at)
			reported := len(wantsAt(t, file, line)) > 0
			unread.Runs = 0
			if err := workOn(t, c.job.(queue.Job)); err == nil {
				t.Error("the job doesn't fail")
			}
			if once := unread.Runs == 1; once != reported {
				t.Errorf("the job runs %d times, and an analyzer reports its options: %t", unread.Runs, reported)
			}
		})
	}
}

// TestASessionHoldsOnlyWhatJSONGives puts each value of package remembered in a session, and
// reads it in the request that put it, and in a later one. A read with a want must not
// hold in either, and one without must hold in both. A session must refuse each value of
// remembered.Refused.
func TestASessionHoldsOnlyWhatJSONGives(t *testing.T) {
	for _, c := range remembered.Refused {
		file, line := placeOf(c.Read)
		t.Run(fmt.Sprintf("Refused:%d", line), func(t *testing.T) {
			defer notePanic(t)
			s := session.New("", nil)
			if refused := panicOf(func() { s.Put("v", c.Put) }); !strings.Contains(refused, "can't be stored") {
				t.Errorf("a session takes %#v, or panics with %q", c.Put, refused)
			}
			if len(wantsAt(t, file, line)) == 0 || c.Read(s) {
				t.Error("no analyzer reports the read, or it holds")
			}
		})
	}
	for _, c := range remembered.Reads {
		file, line := placeOf(c.Read)
		t.Run(fmt.Sprintf("Reads:%d", line), func(t *testing.T) {
			defer notePanic(t)
			reported := len(wantsAt(t, file, line)) > 0
			now := session.New("", nil)
			now.Put("v", c.Put)
			for request, s := range map[string]*session.Session{"same": now, "next": session.New(now.ID(), now.Encode())} {
				if holds := c.Read(s); holds == reported {
					t.Errorf("in the %s request, the read of %#v holds: %t, and an analyzer reports it: %t", request, c.Put, holds, reported)
				}
			}
		})
	}
}
