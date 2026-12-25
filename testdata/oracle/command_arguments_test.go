package oracle_test

import (
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/app/arguments"
)

// TestArgumentsAreReadOtherwiseExactlyWhereTheyAreReported runs each command
// of arguments.Cases. A command with a want rejects the many values that its list
// allows, and any other reads what it is given.
func TestArgumentsAreReadOtherwiseExactlyWhereTheyAreReported(t *testing.T) {
	for _, c := range arguments.Cases {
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
			arguments.Ran = nil
			got := ""
			if err := app.Call(t.Context(), console.New(nil, io.Discard, io.Discard), append([]string{c.Command.Name()}, c.Args...)...); err != nil {
				got, _, _ = strings.Cut(err.Error(), "\n")
			}
			if got != c.Fails {
				t.Errorf("fails with %q, not %q", got, c.Fails)
			}
			if !slices.Equal(arguments.Ran, c.Reads) {
				t.Errorf("reads %v, not %v", arguments.Ran, c.Reads)
			}
			if wanted := len(wantsAt(t, file, line)) > 0; wanted != (c.Fails != "") {
				t.Errorf("reported is %t, and it fails with %q", wanted, c.Fails)
			}
		})
	}
}
