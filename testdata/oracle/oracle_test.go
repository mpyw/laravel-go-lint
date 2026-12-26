// Package oracle_test runs every case of the analyzers' tests against the
// framework itself. A case with a want comment must make the framework
// panic, or return a fixed error, with a message the comment matches, and a
// case without one must not make it fail with one of the messages its area
// reports. So the analyzers report a call exactly when the framework would
// fail on it, and say why in its words.
package oracle_test

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

// An area is the cases of one area's fixtures, by group, and what readies
// them to run. Each area declares its own in a file of its own.
type area struct {
	groups map[string][]func()
	// origins holds, for a group whose cases each call a fixture's
	// function, those functions in the group's order. A function's
	// position holds its want comments, so it names the case. A group
	// without origins names each case by the case itself.
	origins map[string][]any
	// use gives the cases the context they run with, which holds a
	// connection to an empty in-memory database.
	use func(ctx context.Context)
	// outcome runs a case and returns the framework's message without its
	// package's prefix, or "" when it doesn't fail, and whether the message
	// is one the area's analyzers report. A message they don't report is
	// the framework's failure for a reason the analyzers don't cover.
	outcome func(run func()) (message string, own bool)
}

// areas is every area whose cases the oracle runs.
var areas = []area{modelArea, factoryArea, scheduleArea, taskArea, authArea, validationArea, databaseArea, routeArea, routeParamsArea, routeNamedArea, webArea, workflowArea, repeatedArea, concurrentArea, callbackArea, enclosedArea, renderArea, promptArea, servicesArea, broadcastArea, infraArea}

// panicOutcome is the outcome of a case of go.laravel.com/model: its
// panic, which is the model's or the database's when it has their prefix.
func panicOutcome(run func()) (string, bool) {
	got := panicOf(run)
	for _, prefix := range []string{"model: ", "db: "} {
		if rest, ok := strings.CutPrefix(got, prefix); ok {
			return rest, true
		}
	}

	return got, false
}

func TestFrameworkPanicsExactlyWhereTheAnalyzersReport(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := conn.Context(context.Background())
	groups := map[string][]func(){}
	origins := map[string][]any{}
	outcomes := map[string]func(func()) (string, bool){}
	for _, a := range areas {
		for name, cases := range a.groups {
			if _, ok := groups[name]; ok {
				t.Fatalf("two areas name a group %s", name)
			}
			groups[name], origins[name], outcomes[name] = cases, a.origins[name], a.outcome
		}
		a.use(ctx)
	}

	// A case with several wants makes the framework fail with only one of
	// them. Each of the others must be the failure of some other case.
	attested := map[string]bool{}
	type pending struct {
		at   string
		want *regexp.Regexp
	}
	var all []pending
	for name, cases := range groups {
		for i, run := range cases {
			var origin any = run
			if o := origins[name]; o != nil {
				origin = o[i]
			}
			fn := runtime.FuncForPC(reflect.ValueOf(origin).Pointer())
			file, line := fn.FileLine(fn.Entry())
			t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
				got, own := outcomes[name](run)
				want := wantsAt(t, file, line)
				for _, w := range want {
					all = append(all, pending{fmt.Sprintf("%s:%d", file, line), w})
				}
				if p := matching(want, got); p != nil {
					attested[p.String()] = true
				}
				switch {
				case len(want) == 0 && own:
					t.Errorf("the framework fails with %q, but no analyzer reports the call", got)
				case len(want) == 0 && got != "":
					t.Logf("fails for a reason the analyzers don't cover: %s", got)
				case len(want) > 0 && got == "":
					t.Errorf("an analyzer reports the call, but the framework doesn't fail on it")
				case len(want) > 0 && matching(want, got) == nil:
					t.Errorf("the framework fails with %q, which isn't what the analyzer says, %v", got, want)
				}
			})
		}
	}
	for _, p := range all {
		if !attested[p.want.String()] {
			t.Errorf("%s: no case makes the framework fail with %q; give it a case of its own", p.at, p.want)
		}
	}
}

func panicOf(run func()) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	run()

	return ""
}

// matching returns the one of patterns that matches all of s, or nil. A
// want that matched only a part of the framework's message would let the
// analyzer's message differ from it in the rest.
func matching(patterns []*regexp.Regexp, s string) *regexp.Regexp {
	for _, p := range patterns {
		if regexp.MustCompile(`^(?:` + p.String() + `)$`).MatchString(s) {
			return p
		}
	}

	return nil
}

var wantComment = regexp.MustCompile("// want (.*)$")

// otherWant is a want that analysistest reads and wantComment doesn't.
var otherWant = regexp.MustCompile(`(//|/\*)\s*want\b`)

// hintOf has the group that readWants took off each want, or "", for a test that also
// checks what a hint says.
var hintOf = map[*regexp.Regexp]string{}

// readWants reads the want comments of file by the line that the case
// holding each, the innermost function around it, starts on. The analyzer's
// hint after the framework's words is its own, so the patterns drop it.
func readWants(file string) (map[int][]*regexp.Regexp, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		return nil, err
	}
	caseOf := map[int]int{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			start, end := fset.Position(n.Pos()).Line, fset.Position(n.End()).Line
			for line := start; line <= end; line++ {
				caseOf[line] = start
			}
		}
		return true
	})
	wants := map[int][]*regexp.Regexp{}
	for i, line := range strings.Split(string(src), "\n") {
		m := wantComment.FindStringSubmatch(line)
		if m == nil && otherWant.MatchString(line) {
			return nil, fmt.Errorf("%s:%d: write the want as \"// want \" and its patterns", file, i+1)
		}
		if m == nil {
			continue
		}
		rest := strings.TrimSpace(m[1])
		for rest != "" {
			quoted, err := strconv.QuotedPrefix(rest)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", file, i+1, err)
			}
			pattern, _ := strconv.Unquote(quoted)
			words, err := Hintless(pattern)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", file, i+1, err)
			}
			start, inCase := caseOf[i+1]
			if !inCase {
				start = i + 1
			}
			want := regexp.MustCompile(words)
			hintOf[want] = strings.TrimPrefix(pattern, words)
			wants[start] = append(wants[start], want)
			rest = strings.TrimSpace(rest[len(quoted):])
		}
	}

	return wants, nil
}
