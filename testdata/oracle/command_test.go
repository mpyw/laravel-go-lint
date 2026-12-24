package oracle_test

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/console"

	"example.com/app/app/copied"
	"example.com/app/app/ignored"
	"example.com/app/app/ignored/called"
)

// The commands aren't an area of the oracle: consolecommand reports in words of ours,
// since the framework says nothing.

// commandMethods are the optional methods of a command.
var commandMethods = []string{"Flags", "Arguments", "Isolation", "Signals", "Aliases", "LongRunning", "WithTicks"}

// TestAnOptionalMethodOfACommandIsNeverCalled runs each command of package ignored from
// the arguments of the process, since App.Call asks for no Signals. The framework must
// call each optional method that the type, or its pointer, has, but for those that a
// want names.
func TestAnOptionalMethodOfACommandIsNeverCalled(t *testing.T) {
	never := neverCalledMethods(t, ignored.Commands)
	args, logger := os.Args, slog.Default()
	defer func() {
		os.Args = args
		slog.SetDefault(logger)
	}()
	for _, command := range ignored.Commands() {
		t.Run(fmt.Sprintf("%T", command), func(t *testing.T) {
			// The framework asks for some of the methods as the application boots.
			called.Names = nil
			app, err := queueApp(laravel.Options{Commands: []laravel.Command{command}})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			os.Args = []string{"app", command.Name()}
			if err := app.Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			compareCalled(t, command, commandMethods, called.Names, never)
		})
	}
}

// TestAnOptionOfACopyIsLost gives each command of package copied --days=7. Its Run must
// see another number when a want says that it never sees the option, and 7 otherwise.
func TestAnOptionOfACopyIsLost(t *testing.T) {
	lost := neverCalledMethods(t, copied.Cases)
	for _, c := range copied.Cases() {
		t.Run(fmt.Sprintf("%T", c.Command), func(t *testing.T) {
			app, err := queueApp(laravel.Options{Commands: []laravel.Command{c.Command}})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			copied.Seen = -1
			args := append([]string{c.Command.Name(), "--days=7"}, c.Args...)
			if err := app.Call(t.Context(), console.New(nil, io.Discard, io.Discard), args...); err != nil {
				t.Fatal(err)
			}
			if copied.Seen == -1 {
				t.Fatal("the command didn't run")
			}
			reported := lost[strings.TrimPrefix(fmt.Sprintf("%T", c.Command), "*")+".Flags"] != ""
			if sees := copied.Seen == 7; sees == reported {
				t.Errorf("Run sees %d, and an analyzer says that it never sees the option: %t", copied.Seen, reported)
			}
		})
	}
}
