package oracle_test

import (
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/schedule/tick"
)

// TestNewRejectsExactlyTheTicksTheAnalyzerReports builds an application of
// each case of package tick, and holds the errors that laravel.New gives
// its ticks to the case's wants: as many, in order, and each the whole of
// its want. The ticks aren't an area, whose cases fail with one message
// each: laravel.New lists every tick it rejects.
//
// tick.Main, which ends the process, isn't here, and neither are
// tick.Unsure and tick.UnsureRegisters: the analyzer is silent on them, and
// the framework rejects most (see their comments).
func TestNewRejectsExactlyTheTicksTheAnalyzerReports(t *testing.T) {
	t.Chdir(t.TempDir())
	check := func(origin any, build func() (*laravel.App, error)) {
		fn := runtime.FuncForPC(reflect.ValueOf(origin).Pointer())
		file, line := fn.FileLine(fn.Entry())
		t.Run(fmt.Sprintf("%s:%d", filepath.Base(file), line), func(t *testing.T) {
			got, want := tickErrors(build()), readWants(t, file)[line]
			if len(got) != len(want) {
				t.Fatalf("laravel.New rejects the ticks with %q, but the wants are %v", got, want)
			}
			for i, w := range want {
				if matching(want[i:i+1], got[i]) == nil {
					t.Errorf("laravel.New rejects a tick with %q, which isn't what the analyzer says, %q", got[i], w)
				}
			}
		})
	}
	with := func(options laravel.Options) func() (*laravel.App, error) {
		options.Config = config.Default()

		return func() (*laravel.App, error) { return laravel.New(options) }
	}
	for _, c := range tick.Options {
		check(c, with(c()))
	}
	for _, c := range tick.Registers {
		check(c, with(laravel.Options{Register: c}))
	}
	check(tick.Package.Register, with(laravel.Options{Packages: []laravel.Package{tick.Package{}}}))
	check(tick.New, tick.New)
}

// tickErrors returns the errors that laravel.New gives the ticks of an
// application, without "laravel: ", in order.
func tickErrors(app *laravel.App, err error) []string {
	if err == nil {
		_ = app.Close()

		return nil
	}
	var errs []string
	for line := range strings.SplitSeq(err.Error(), "\n") {
		if strings.HasPrefix(line, "laravel: the tick ") {
			errs = append(errs, strings.TrimPrefix(line, "laravel: "))
		}
	}

	return errs
}
