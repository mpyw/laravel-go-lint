package oracle_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/numeric"
	"go.laravel.com/session"

	"example.com/app/infra/equality"
	"example.com/app/queue/unread"
	"example.com/app/web/held"
)

// notePanic fails a case that panics, so that the cases after it run.
func notePanic(t *testing.T) {
	if p := recover(); p != nil {
		t.Errorf("the case panics: %v", p)
	}
}

// amounts are the ways to get 12.50 from the framework, each with a number of its own.
var amounts = map[string]func(t *testing.T) numeric.Decimal{
	"Parse":     func(*testing.T) numeric.Decimal { return numeric.MustParse("12.50") },
	"New":       func(*testing.T) numeric.Decimal { return numeric.New(1250, 2) },
	"Add":       func(*testing.T) numeric.Decimal { return numeric.MustParse("12.00").Add(numeric.New(50, 2)) },
	"Mul":       func(*testing.T) numeric.Decimal { return numeric.MustParse("6.25").Mul(numeric.FromInt(2)) },
	"few zeros": func(*testing.T) numeric.Decimal { return numeric.MustParse("12.5") },
	"Scan": func(t *testing.T) (d numeric.Decimal) {
		if err := d.Scan("12.50"); err != nil {
			t.Fatal(err)
		}

		return d
	},
	"UnmarshalJSON": func(t *testing.T) (d numeric.Decimal) {
		if err := d.UnmarshalJSON([]byte(`"12.50"`)); err != nil {
			t.Fatal(err)
		}

		return d
	},
}

// TestEqualAmountsAreDifferentForGo gives each case of package equality two equal
// amounts, made in each way. The framework gives no message, so the cases aren't an area:
// these wants are in our words. A case with one must take the amounts for different ones,
// and a copy for the same. A case without one must find them equal.
func TestEqualAmountsAreDifferentForGo(t *testing.T) {
	for _, compare := range equality.Comparisons {
		file, line := placeOf(compare)
		t.Run(fmt.Sprintf("Comparisons:%d", line), func(t *testing.T) {
			defer notePanic(t)
			reported := len(wantsAt(t, file, line)) > 0
			for one, a := range amounts {
				for other, b := range amounts {
					if equal := compare(a(t), b(t)); equal == reported {
						t.Errorf("12.50 of %s and of %s are equal: %t, and an analyzer reports the comparison: %t", one, other, equal, reported)
					}
				}
				if d := a(t); !compare(d, d) {
					t.Errorf("12.50 of %s isn't equal to its copy", one)
				}
			}
		})
	}
	for _, isZero := range equality.Zeros {
		file, line := placeOf(isZero)
		t.Run(fmt.Sprintf("Zeros:%d", line), func(t *testing.T) {
			defer notePanic(t)
			reported := len(wantsAt(t, file, line)) > 0
			if !isZero(numeric.Decimal{}) || isZero(numeric.MustParse("12.50")) {
				t.Error("the comparison doesn't tell the zero value from 12.50")
			}
			for _, zero := range []numeric.Decimal{numeric.FromInt(0), numeric.MustParse("0.00"), numeric.FromInt(1).Sub(numeric.FromInt(1))} {
				if equal := isZero(zero); equal == reported {
					t.Errorf("%s is the zero value: %t, and an analyzer reports the comparison: %t", zero, equal, reported)
				}
			}
		})
	}
	for _, unset := range equality.Unset {
		file, line := placeOf(unset)
		t.Run(fmt.Sprintf("Unset:%d", line), func(t *testing.T) {
			defer notePanic(t)
			if len(wantsAt(t, file, line)) > 0 {
				t.Error("an analyzer reports the comparison")
			}
			if !unset(numeric.Decimal{}) || unset(numeric.FromInt(0)) || unset(numeric.MustParse("12.50")) {
				t.Error("the comparison doesn't tell an amount that was set from one that wasn't")
			}
		})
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
			if err := workOn(t, c.job); err == nil {
				t.Error("the job doesn't fail")
			}
			if once := unread.Runs == 1; once != reported {
				t.Errorf("the job runs %d times, and an analyzer reports its options: %t", unread.Runs, reported)
			}
		})
	}
}

// TestASessionHoldsOnlyWhatJSONGives puts each value of package held in a session, and
// reads it in the request that put it, and in a later one. A read with a want must not
// hold in either, and one without must hold in both. A session must refuse each value of
// held.Refused.
func TestASessionHoldsOnlyWhatJSONGives(t *testing.T) {
	for _, c := range held.Refused {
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
	for _, c := range held.Reads {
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
