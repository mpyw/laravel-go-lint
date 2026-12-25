package oracle_test

import (
	"io"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/app/listed"
)

// TestArgumentsAreReadOtherwiseExactlyWhereTheyAreReported runs each command
// of listed.Cases. A command with a want rejects what its list allows, or runs
// without an argument that it requires.
func TestArgumentsAreReadOtherwiseExactlyWhereTheyAreReported(t *testing.T) {
	for _, c := range listed.Cases {
		typ := reflect.TypeOf(c.Command)
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		t.Run(typ.Name(), func(t *testing.T) {
			file, line := declOf(t, c.Method)
			app, err := laravel.New(laravel.Options{Config: appConfig(), Commands: []laravel.Command{c.Command}, Drivers: []db.Driver{sqlite.Driver}})
			if err != nil {
				t.Fatal(err)
			}
			listed.Ran = nil
			got := ""
			if err := app.Call(t.Context(), console.New(nil, io.Discard, io.Discard), append([]string{c.Command.Name()}, c.Args...)...); err != nil {
				got, _, _ = strings.Cut(err.Error(), "\n")
			}
			if got != c.Fails {
				t.Errorf("fails with %q, not %q", got, c.Fails)
			}
			// A want says that the command takes what its list doesn't: it
			// rejects a third value, or runs with too few.
			wanted := len(wantsAt(t, file, line)) > 0
			if odd := c.Fails != "" || typ.Name() != "Ordered"; wanted != odd {
				t.Errorf("reported is %t, and %v ran with %v", wanted, listed.Ran, c.Args)
			}
		})
	}
}
