package oracle_test

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/console"

	"example.com/app/app/copied"
	"example.com/app/app/ignored"
	"example.com/app/app/misdeclared"
)

// commandMethods are the optional methods of a command.
var commandMethods = []string{"Flags", "Arguments", "Isolation", "Signals", "Aliases", "LongRunning", "WithTicks"}

// misdeclared.Applications and Packages aren't an area of the oracle, since one boot has
// an error for each method of a command, and the wants are at the methods.

// refusal matches a line of the error of a boot that an optional method of a command stops.
var refusal = regexp.MustCompile(`^laravel: (?:the (\w+) method of )?command \S+ \(\*?([^ ]+)\) from (?:Options\.Commands|a package) (?:has|defines (WithTicks)) `)

// refusals returns the lines of the error with which the options stop the boot, by the type
// and the method that each names. Any other error fails the test.
func refusals(t *testing.T, options laravel.Options) map[string]string {
	t.Helper()
	app, err := queueApp(options)
	if err == nil {
		_ = app.Close()

		return nil
	}
	lines := map[string]string{}
	for line := range strings.SplitSeq(err.Error(), "\n") {
		m := refusal.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("the boot stops with %q", line)
		}
		lines[m[2]+"."+m[1]+m[3]] = strings.TrimPrefix(line, "laravel: ")
	}

	return lines
}

// TestAnOptionalMethodOfACommandStopsTheBoot builds each application of package
// misdeclared. Each line of its error must be a want of the file, and each want a line.
func TestAnOptionalMethodOfACommandStopsTheBoot(t *testing.T) {
	var all []laravel.Options
	all = append(all, misdeclared.Applications...)
	for _, register := range misdeclared.Packages {
		all = append(all, laravel.Options{Register: func(app *laravel.Registrar) error {
			register(app)

			return nil
		}})
	}
	file, _ := placeOf(misdeclared.Packages[0])
	wantsAt(t, file, 0)
	var wants []*regexp.Regexp
	for line := range fileWants[file] {
		wants = append(wants, wantsAt(t, file, line)...)
	}
	seen := map[*regexp.Regexp]bool{}
	for _, options := range all {
		for method, line := range refusals(t, options) {
			want := matching(wants, line)
			if want == nil {
				t.Errorf("%s stops the boot with %q, but no analyzer reports it", method, line)
			}
			seen[want] = true
		}
	}
	for _, want := range wants {
		if !seen[want] {
			t.Errorf("an analyzer reports %q, but no boot stops with it", want)
		}
	}
}

// ourRefusal finds the type and the method in a want of ours on a command.
var ourRefusal = regexp.MustCompile(`^an application with the command (.+) doesn't start, since (?:its )?(\w+) (?:method|needs) `)

// TestACommandThatIsListedElsewhereStopsTheBoot boots an application with each command of
// package ignored. The boot must stop for the methods that the wants name, and for no
// other. A pointer has the methods that a value lacks.
func TestACommandThatIsListedElsewhereStopsTheBoot(t *testing.T) {
	file, _ := placeOf(ignored.Named)
	wantsAt(t, file, 0)
	values, methods, unseen := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for line := range fileWants[file] {
		for _, want := range wantsAt(t, file, line) {
			text := strings.ReplaceAll(want.String(), `\`, "")
			m := ourRefusal.FindStringSubmatch(text)
			if m == nil {
				t.Fatalf("the want %q names no method", text)
			}
			if name := strings.NewReplacer("[T]", "[int]").Replace(m[1]) + "." + m[2]; strings.Contains(text, "pointer receiver") {
				values[name], unseen[name+" of a value"] = true, true
			} else {
				methods[name], unseen[name] = true, true
			}
		}
	}
	all := ignored.Named()
	for _, command := range ignored.All {
		all = append(all, laravel.Options{Commands: []laravel.Command{command}})
	}
	for _, options := range all {
		typ := fmt.Sprintf("%T", options.Commands[0])
		// Only the reflect name of a local type has a number.
		name := strings.ReplaceAll(strings.TrimPrefix(typ, "*"), "example.com/app/app/", "")
		if i := strings.Index(name, "·"); i >= 0 {
			name = name[:i] + "]"
		}
		stops := refusals(t, options)
		for _, method := range commandMethods {
			stopped := stops[strings.TrimPrefix(typ, "*")+"."+method] != ""
			at, reported := name+"."+method, false
			if values[at] && !strings.HasPrefix(typ, "*") {
				reported = true
				delete(unseen, at+" of a value")
			} else if methods[at] {
				reported = true
				delete(unseen, at)
			}
			if stopped != reported {
				t.Errorf("%s of %s stops the boot: %t, and an analyzer says so: %t", method, typ, stopped, reported)
			}
		}
	}
	for name := range unseen {
		t.Errorf("an analyzer reports %s, but no command here has it", name)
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
