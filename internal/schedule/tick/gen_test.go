//go:build leanmodel || scheduleoracle

// The generator serves the tick tests alone, so it joins tick.go's
// namespace.
//
//declscope:namespace tick

package tick

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mpyw/laravel-go-lint/internal/random"
)

// The generator of tick lists that TestTicksAgreeWithLean and
// TestLeanTicksAgreeWithTheFramework share. A list is Go source, one tick
// on each line, and the Lean model's ticks: each field as its value, or
// null for one the analyzer can't read.

// genVars declares what the generated ticks use. The variables are values
// the analyzer can't read.
const genVars = `
type service struct{}

func (service) Flush(context.Context) error { return nil }

func flush(context.Context) error { return nil }

func pick() func(context.Context) error { return flush }

var (
	svc   service
	vname = "unread"
	vrun  = flush
	vd    = time.Second
	vtick = laravel.Tick{Name: "tick", Every: time.Second, Run: flush}
	_     = []any{svc, vname, vrun, vd, vtick, pick}
)
`

// A genValue is a field's source, "" to leave the field out, and its
// value, nil for one the analyzer can't read.
type genValue struct {
	code string
	v    any
}

// The values of each field. A value repeats to come up more often, so that
// the problems after it in checkTicks's order are reached.
var (
	genNames = []genValue{{"", ""}, {`""`, ""}, {`"a"`, "a"}, {`"b"`, "b"}, {`"c" + "d"`, "cd"}, {`"e\tf"`, "e\tf"},
		{`"say \"é\""`, `say "é"`}, {`"g"`, "g"}, {`"h"`, "h"}, {`"A"`, "A"}, {"vname", nil}, {`"\xff"`, nil}}
	genRuns = []genValue{{"flush", true}, {"flush", true}, {"flush", true}, {"svc.Flush", true}, {"(flush)", true},
		{"func(context.Context) error { return nil }", true}, {"", false}, {"nil", false}, {"(nil)", false}, {"vrun", nil}, {"pick()", nil}}
	genEverys = []genValue{{"time.Second", int64(time.Second)}, {"time.Second", int64(time.Second)}, {"1.5 * 1e9", int64(1500000000)},
		{"1", int64(1)}, {"", int64(0)}, {"0", int64(0)}, {"-time.Second", -int64(time.Second)}, {"vd", nil}}
	genJitters = []genValue{{"", int64(0)}, {"0", int64(0)}, {"999999999", int64(999999999)}, {"time.Second", int64(time.Second)},
		{"1", int64(1)}, {"2 * time.Minute", int64(2 * time.Minute)}, {"-1", int64(-1)}, {"vd", nil}}
)

type gen struct {
	random.Rand
	// known leaves out the values the analyzer can't read, for the runtime
	// oracle, which needs the value of each.
	known bool
}

func (g gen) pick(vs []genValue) genValue {
	for {
		if v := random.Pick(g.Rand, vs...); v.v != nil || !g.known {
			return v
		}
	}
}

// tick is one tick of a list, and the Lean model's Literal of it.
func (g gen) tick() (string, map[string]any) {
	if !g.known && g.OneIn(12) {
		return "vtick", map[string]any{"name": nil, "run": nil, "every": nil, "jitter": nil}
	}
	name, run, every, jitter := g.pick(genNames), g.pick(genRuns), g.pick(genEverys), g.pick(genJitters)
	or := func(code, zero string) string {
		if code == "" {
			return zero
		}
		return code
	}
	var code string
	if g.OneIn(5) {
		code = fmt.Sprintf("%s, %s, %s, false, false, nil, %s", or(name.code, `""`), or(every.code, "0"), or(jitter.code, "0"), or(run.code, "nil"))
	} else {
		var parts []string
		for _, f := range []struct{ name, code string }{{"Jitter", jitter.code}, {"Name", name.code}, {"Every", every.code}, {"Run", run.code}} {
			if f.code != "" {
				parts = append(parts, f.name+": "+f.code)
			}
		}
		code = strings.Join(parts, ", ")
	}

	return "laravel.Tick{" + code + "}", map[string]any{"name": name.v, "run": run.v, "every": every.v, "jitter": jitter.v}
}

// A genList is a list of up to 5 ticks, and how an application gets it.
type genList struct {
	form  [2]string
	lines []string
	ticks []map[string]any
}

// genForms are the ends of the options of an application that a list goes
// between: its ticks are Options.Ticks, or are given to Registrar.Ticks one by
// one or as a slice.
var genForms = [][2]string{
	{"Ticks: []laravel.Tick{", "}"},
	{genRegister, ")\nreturn nil\n}"},
	{genRegister + "[]laravel.Tick{", "}...)\nreturn nil\n}"},
}

const genRegister = "Register: func(app *laravel.Registrar) error {\napp.Ticks("

func (g gen) list() genList {
	l := genList{form: random.Pick(g.Rand, genForms...), ticks: []map[string]any{}}
	for range g.IntN(6) {
		line, tick := g.tick()
		l.lines, l.ticks = append(l.lines, line), append(l.ticks, tick)
	}

	return l
}

// genSource is the package of the lists: Cases returns each as the options of
// an application. The ticks of a list are the lines of a file called list.
func genSource(lists ...genList) string {
	var b strings.Builder
	b.WriteString("package w0\n\nimport (\n\t\"context\"\n\t\"time\"\n\n\t\"go.laravel.com\"\n)\n" + genVars + "\nvar Cases = []func() laravel.Options{\n")
	for _, l := range lists {
		b.WriteString("func() laravel.Options {\nreturn laravel.Options{" + l.form[0] + "\n//line list:1\n")
		for _, line := range l.lines {
			b.WriteString(line + ",\n")
		}
		b.WriteString(l.form[1] + "}\n},\n")
	}
	b.WriteString("}\n")

	return b.String()
}

// A leanError is what the Lean model says of a tick, tickErrors in
// proof/Main.lean.
type leanError struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Jitter int64  `json:"jitter"`
	Every  int64  `json:"every"`
}

// message is e in the framework's words, which
// TestTickMessagesAreTheFrameworks holds the analyzer's to.
func (e leanError) message() string {
	problem, ok := map[string]string{"noName": noName, "sameName": sameName, "noRun": noRun, "noEvery": noEvery}[e.Kind]
	if !ok {
		problem = fmt.Sprintf(jitterFormat, time.Duration(e.Jitter), time.Duration(e.Every))
	}

	return fmt.Sprintf(format, e.Name, problem)
}

// requireEveryOutcome fails when the lists never reached an outcome, so
// that the comparison covers less than it claims.
func requireEveryOutcome(t *testing.T, all []*leanError) {
	t.Helper()
	counts := map[string]int{}
	for _, e := range all {
		switch {
		case e == nil:
			counts["none"]++
		case e.Kind == "jitter" && e.Jitter < 0:
			counts["jitter below zero"]++
		default:
			counts[e.Kind]++
		}
	}
	t.Logf("outcomes: %v", counts)
	for _, k := range []string{"none", "noName", "sameName", "noRun", "noEvery", "jitter", "jitter below zero"} {
		if counts[k] == 0 {
			t.Errorf("no generated tick has the outcome %s: %v", k, counts)
		}
	}
}
