package oracle_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schedule"

	"example.com/app/schedule/due"
)

// dueRuns are the runs of each case of package due from Sunday, June 28, 2026, to Saturday,
// July 4: none, so many of each minute, or the day and time of each.
var dueRuns = map[string]struct {
	count int
	at    []string
}{
	"a": {}, "b": {}, "c": {}, "d": {}, "e": {}, "f": {}, "g": {}, "g2": {},
	"h":  {at: []string{"Sun 00:00"}},
	"i":  {at: []string{"Sun 00:00"}},
	"j":  {at: []string{"Sun 00:00"}},
	"k":  {count: 7 * 24},
	"l":  {at: []string{"Mon 00:00"}},
	"m":  {at: []string{"Wed 00:00"}},
	"n":  {},
	"o":  {count: 7 * 12},
	"p":  {at: []string{"Mon 00:00", "Wed 00:00"}},
	"q":  {at: []string{"Tue 15:00", "Fri 15:00"}},
	"r":  {at: []string{"Sun 00:00", "Wed 00:00"}},
	"s":  {at: []string{"Wed 14:00", "Sat 14:00"}},
	"s2": {at: []string{"Mon 00:00", "Wed 00:00"}},
	"s3": {at: []string{"Wed 00:00", "Fri 00:00"}},
	"s4": {},
	"s5": {at: []string{"Sun 00:00", "Wed 00:00"}},
	// The next Sunday of July is after the week.
	"s6":  {at: []string{"Wed 00:00"}},
	"s7":  {at: []string{"Wed 00:00"}},
	"s8":  {at: []string{"Sun 00:00", "Tue 00:00"}},
	"s9":  {at: []string{"Sun 00:00", "Wed 00:00"}},
	"s10": {count: 7},
	"s11": {at: []string{"Sun 00:00"}},
	"t":   {count: 24 * 60},
	"u":   {count: 24 * 60},
	"v":   {count: 24 * 60},
}

// TestATaskIsDueWhenTheReportSays runs each case of package due for a week. A case with a
// want is due at other times than its chain reads.
func TestATaskIsDueWhenTheReportSays(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	start := time.Date(2026, 6, 28, 0, 0, 0, 0, time.UTC)
	seen := map[string]bool{}
	for _, c := range due.Cases {
		file, line := placeOf(c)
		s := schedule.New(schedule.Config{Cache: cache.New(cache.NewMemoryStore(), "")})
		c(context.Background(), s)
		if err := s.Check(); err != nil {
			t.Fatal(err)
		}
		name := s.Tasks()[0].Name
		seen[name] = true
		want, ok := dueRuns[name]
		if !ok {
			t.Errorf("no runs are listed for the case %s", name)
			continue
		}
		if len(wantsWithin(t, file, line)) == 0 {
			t.Errorf("the case %s has no want", name)
		}
		var ran []string
		for i := range 7 * 24 * 60 {
			now := start.Add(time.Duration(i) * time.Minute)
			client.TravelTo(now)
			if _, err := s.Run(client.Context(), func(schedule.Result) { ran = append(ran, now.Format("Mon 15:04")) }); err != nil {
				t.Fatal(err)
			}
		}
		switch {
		case want.count > 0:
			if len(ran) != want.count {
				t.Errorf("the case %s runs %d times, not %d", name, len(ran), want.count)
			}
		case !slices.Equal(ran, want.at):
			t.Errorf("the case %s runs at %v, not %v", name, ran, want.at)
		}
	}
	if len(seen) != len(dueRuns) {
		t.Errorf("%d cases, and %d lists of runs", len(seen), len(dueRuns))
	}
}
