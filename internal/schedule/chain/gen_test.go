//go:build leanmodel || scheduleoracle

// The generator serves the chain tests alone, so it joins chain.go's
// namespace.
//
//declscope:namespace chain

package chain

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/schedule/cron"
)

// The generator of task chains that TestScheduleAgreesWithLean and
// TestLeanRuntimeAgreesWithTheFramework share. A chain is Go source, one
// call on each line, and the Lean model's request for it: each argument as
// its value, or null for one the analyzer can't read. The generator varies
// every input the analyzer and the framework branch on: each constructor
// and method, cron items of every shape in every field, every rune
// unicode.IsSpace holds and three that look like spaces, leading and
// trailing spaces, case folds, a bare sign, numbers past the largest int,
// a step that passes the largest int, times, numbers in and out of range,
// empty lists, task names, quoted command lines, and the options that
// check reads before the fields. seen counts the rare shapes, which each
// test holds to a floor.

// genVars declares the values a chain uses where the analyzer can't read
// an argument. They hold values the framework accepts.
const genVars = `
type Digest struct{}

type Job interface{ Handle() }

func run(context.Context) error { return nil }

var (
	vs   = "08:00"
	vi   = 5
	vss  = []string{"--force"}
	vds  = []time.Weekday{time.Monday}
	vis  = []int{1}
	vd   = time.Minute
	vjob Job
)
`

// genCommands are the commands the runtime oracle's application registers.
var genCommands = []string{"emails:send", "reports:build"}

type gen struct {
	r *rand.Rand
	// known makes every argument a constant, for the runtime oracle,
	// which needs the value of each.
	known bool
	// jobPkg is the generated package's name, which %T of Digest holds.
	jobPkg string
	// seen counts each rare shape the generator writes, by genFloors' keys.
	seen map[string]int
}

func (g gen) pick(xs []string) string { return xs[g.r.IntN(len(xs))] }

// unknown reports whether this argument is one the analyzer can't read.
func (g gen) unknown() bool { return !g.known && g.r.IntN(12) == 0 }

// str is a string argument from pool, or the variable vs.
func (g gen) str(pool []string) (string, any) {
	if g.unknown() {
		return "vs", nil
	}
	s := g.pick(pool)

	return strconv.Quote(s), s
}

var genInts = []int64{-1, 0, 1, 2, 5, 7, 9, 12, 13, 23, 24, 28, 29, 30, 31, 32, 59, 60, 75, 9223372036854775807}

func (g gen) int() (string, any) { return g.intOf("vi") }

// intOf is int, with v for the variable, such as time.Weekday(vi) where
// the parameter's type isn't int.
func (g gen) intOf(v string) (string, any) {
	if g.unknown() {
		return v, nil
	}
	n := genInts[g.r.IntN(len(genInts))]

	return strconv.FormatInt(n, 10), n
}

// ints is a variadic list of ints, possibly empty, or a spread of vis or
// vds, which the analyzer can't read.
func (g gen) ints(spread string) (string, any) {
	if g.unknown() {
		return spread + "...", nil
	}
	var code []string
	vals := []int64{}
	for range g.r.IntN(4) {
		n := genInts[g.r.IntN(10)]
		code = append(code, strconv.FormatInt(n, 10))
		vals = append(vals, n)
	}

	return strings.Join(code, ", "), vals
}

// strs is a variadic list of strings from pool, or a spread of vss.
func (g gen) strs(pool []string) (string, any) {
	if g.unknown() {
		return "vss...", nil
	}
	var code []string
	vals := []string{}
	for range g.r.IntN(3) {
		s := g.pick(pool)
		code = append(code, strconv.Quote(s))
		vals = append(vals, s)
	}

	return strings.Join(code, ", "), vals
}

// The cron items of each field: in range, out of range, names in any
// case and with the long s that folds to S, L, steps, a step that passes
// the largest int from 1 but not from 0, backward ranges, and an empty or
// signed value.
var (
	genItems = []string{"*", "*/5", "*/0", "*/x", "0", "1", "5-3", "1-5", "1-5/2", "-1", "a-", "+5", "05", "7", "8",
		"1/9223372036854775807", "0/9223372036854775807", "", "1,,2", "2/3"}
	genFieldItems = [5][]string{
		{"59", "60", "0-59/15", "59-1", "1/0"},
		{"23", "24", "8-17", "23-1", "1/-1"},
		{"31", "32", "L", "l,1", "L,32", "L,L", "0", "31-1", "L/0"},
		{"12", "13", "jan", "DEC", "FEB-nov", "ſep", "foo", "DEC-JAN", "jan/0"},
		{"MON", "mon-fri", "ſun", "SAT-SUN", "6", "7-7", "SAT-MON", "mon/x"},
	}
	// genEdges are items whose number atoi can't read, or reads with a
	// sign: a bare sign, and numbers past the largest int, as a value or
	// a step. A span cuts at its first -, so a value never has one.
	genEdges = map[string]string{
		"+": "sign", "-": "sign", "*/+": "sign", "1/-": "sign", "*/-5": "sign",
		"9223372036854775808": "big", "*/9223372036854775808": "big", "*/-9223372036854775809": "big",
		"18446744073709551616/2": "big", "*/-9223372036854775808": "big",
	}
	genEdgeItems = slices.Sorted(maps.Keys(genEdges))
	// genSpaces are the runes unicode.IsSpace holds (unicode/graphic.go:128,
	// unicode/tables.go's White_Space), which strings.Fields splits at and
	// strings.TrimSpace trims.
	genSpaces = []string{"\t", "\n", "\v", "\f", "\r", " ", "\u0085", "\u00a0", "\u1680",
		"\u2000", "\u2001", "\u2002", "\u2003", "\u2004", "\u2005", "\u2006", "\u2007", "\u2008", "\u2009", "\u200a",
		"\u2028", "\u2029", "\u202f", "\u205f", "\u3000"}
	// genNotSpaces look like spaces, and unicode.IsSpace doesn't hold them:
	// a zero width space, the Mongolian vowel separator, and a byte order
	// mark.
	genNotSpaces = []string{"\u200b", "\u180e", "\ufeff"}
)

// genFloors are the keys of seen, each of which a test requires at least
// once: each rune of genSpaces, the runes that aren't spaces, the leading
// and trailing runs, a bare sign, and a number past the largest int.
func genFloors() []string {
	keys := []string{"not a space", "leading spaces", "trailing spaces", "sign", "big"}
	for _, sp := range genSpaces {
		keys = append(keys, "space "+strconv.QuoteToASCII(sp))
	}

	return keys
}

// space is a separator between fields: mostly one or two spaces, often
// any rune of genSpaces, and rarely one of genNotSpaces, which joins the
// fields around it.
func (g gen) space() string {
	switch n := g.r.IntN(60); {
	case n < 30:
		return " "
	case n < 33:
		return "  "
	case n < 59:
		sp := g.pick(genSpaces)
		g.seen["space "+strconv.QuoteToASCII(sp)]++
		return sp
	}
	g.seen["not a space"]++

	return g.pick(genNotSpaces)
}

// spaces is a run of one or two runes of genSpaces.
func (g gen) spaces() string {
	var b strings.Builder
	for range 1 + g.r.IntN(2) {
		sp := g.pick(genSpaces)
		g.seen["space "+strconv.QuoteToASCII(sp)]++
		b.WriteString(sp)
	}

	return b.String()
}

// cron is a cron expression of mostly five fields.
func (g gen) cron() (string, any) {
	if g.unknown() {
		return "vs", nil
	}
	n := 5
	if g.r.IntN(6) == 0 {
		n = g.r.IntN(7)
	}
	var b strings.Builder
	if g.r.IntN(10) == 0 {
		g.seen["leading spaces"]++
		b.WriteString(g.spaces())
	}
	for i := range n {
		if i > 0 {
			b.WriteString(g.space())
		}
		var items, edges []string
		for range 1 + g.r.IntN(2) {
			pool := genItems
			switch {
			case g.r.IntN(16) == 0:
				item := g.pick(genEdgeItems)
				edges = append(edges, genEdges[item])
				items = append(items, item)
				continue
			case i < 5 && g.r.IntN(2) == 0:
				pool = genFieldItems[i]
			}
			items = append(items, g.pick(pool))
		}
		if g.r.IntN(2) > 0 {
			// Most fields are * or a value that parses, so that later
			// fields are reached.
			items, edges = []string{g.pick([]string{"*", "1", "*/2", genFieldItems[min(i, 4)][0]})}, nil
		}
		// Only the items the source holds count toward the floors.
		for _, e := range edges {
			g.seen[e]++
		}
		b.WriteString(strings.Join(items, ","))
	}
	if g.r.IntN(10) == 0 {
		g.seen["trailing spaces"]++
		b.WriteString(g.spaces())
	}
	s := b.String()

	return strconv.Quote(s), s
}

var genTimes = []string{"08:00", "08:00", "17:30", "17:30", "8:00", "23:59", "00:00", "0:00", "24:00", "8am", "nine", "", "13:60", "1300",
	" 8:00", "12:00:00", "9:5", "٠٨:٠٠", "08:00 "}

func (g gen) time() (string, any) { return g.str(genTimes) }

// quotable keeps the arguments the framework quotes to name a task.
// The runtime oracle's keep to ASCII: the Lean runtime takes ASCII's
// letters and digits for unicode.IsLetter and IsDigit, which agree there.
func (g gen) quotable(pool []string) []string {
	if !g.known {
		return pool
	}
	var out []string
	for _, s := range pool {
		if s != "é" {
			out = append(out, s)
		}
	}

	return out
}

// ctor is a constructor call, and its request.
func (g gen) ctor() (string, map[string]any) {
	var code string
	var args []any
	switch g.r.IntN(5) {
	case 0:
		c, v := g.str([]string{"report", "report", "", "é", "a b"})
		code, args = "s.Call("+c+", run)", []any{v}
		return code, map[string]any{"name": "Call", "args": args}
	case 1:
		c, v := g.str([]string{"emails:send", "emails:send", "reports:build --x", "  emails:send  ", "schedule:run",
			"'schedule:run'", "emails:send 'unclosed", `emails:send "a \"b\" \d" e\ f # c`, "   ", "# c", "missing:cmd",
			"\u00a0emails:send\u2003", "emails:send\n", "\u200bemails:send", `emails:send \`, `"schedule:x" y`})
		rc, rv := g.strs(g.quotable([]string{"--force", "it's", "a b", "", "é", "x=1"}))
		if rc != "" {
			c += ", " + rc
		}
		code, args = "s.Command("+c+")", []any{v, rv}
		return code, map[string]any{"name": "Command", "args": args}
	case 2:
		c, v := g.str([]string{"node", "my prog"})
		rc, rv := g.strs(g.quotable([]string{"scripts/report.js", "a b", "é", ""}))
		if rc != "" {
			c += ", " + rc
		}
		code, args = "s.Exec("+c+")", []any{v, rv}
		return code, map[string]any{"name": "Exec", "args": args}
	case 3:
		c, v := g.str([]string{"node a.js | gzip", ""})
		return "s.Shell(" + c + ")", map[string]any{"name": "Shell", "args": []any{v}}
	}
	jobs := []struct {
		code string
		name any
	}{{"Digest{}", g.jobPkg + ".Digest"}, {"&Digest{}", "*" + g.jobPkg + ".Digest"}, {"42", "int"}}
	if !g.known {
		// The analyzer names an int's task, which fmt calls int, only
		// from a defined type, and an interface's never.
		jobs = append(jobs, struct {
			code string
			name any
		}{"vjob", nil})
		jobs[2].name = nil
	}
	j := jobs[g.r.IntN(len(jobs))]

	return "s.Job(" + j.code + ")", map[string]any{"name": "Job", "args": []any{j.name}}
}

// genPlain are the methods without arguments, and those whose arguments
// check doesn't read, with the code of the arguments.
var genPlain = []string{"EveryMinute()", "EverySecond()", "EveryTwoSeconds()", "EveryFiveSeconds()", "EveryTenSeconds()",
	"EveryFifteenSeconds()", "EveryTwentySeconds()", "EveryThirtySeconds()", "EveryTwoMinutes()", "EveryThreeMinutes()",
	"EveryFourMinutes()", "EveryFiveMinutes()", "EveryTenMinutes()", "EveryFifteenMinutes()", "EveryThirtyMinutes()",
	"Hourly()", "EveryTwoHours()", "EveryThreeHours()", "EveryFourHours()", "EverySixHours()", "Daily()", "Weekly()",
	"Weekdays()", "Weekends()", "Mondays()", "Tuesdays()", "Wednesdays()", "Thursdays()", "Fridays()", "Saturdays()",
	"Sundays()", "Monthly()", "Quarterly()", "Yearly()", "WithoutOverlapping()", "Blocking()", "OnOneRunner()",
	`Environments("production")`, "When(nil)", "Skip(nil)", "Before(nil)", "After(nil)", "OnSuccess(nil)", "OnFailure(nil)"}

// method is a method call, and its request.
func (g gen) method() (string, map[string]any) {
	call := func(name string, parts ...[2]any) (string, map[string]any) {
		var code []string
		args := []any{}
		for _, p := range parts {
			code = append(code, p[0].(string))
			args = append(args, p[1])
		}
		return name + "(" + strings.Join(code, ", ") + ")", map[string]any{"name": name, "args": args}
	}
	a := func(c string, v any) [2]any { return [2]any{c, v} }
	opt := func() [2]any { return a(g.str([]string{"", "", "x"})) }
	switch g.r.IntN(36) {
	case 0:
		return call("Name", a(g.str([]string{"renamed", "", "é"})))
	case 1:
		return call("OnQueue", opt())
	case 2:
		return call("OnConnection", opt())
	case 3:
		return call("SendOutputTo", opt())
	case 4:
		return call("AppendOutputTo", opt())
	case 5:
		if g.unknown() {
			return call("WithoutOverlappingFor", a("vd", nil))
		}
		d := []int64{0, -1, -90000000000, 60000000000}[g.r.IntN(4)]
		return call("WithoutOverlappingFor", a(strconv.FormatInt(d, 10), d))
	case 6:
		return call("Between", a(g.time()), a(g.time()))
	case 7:
		return call("UnlessBetween", a(g.time()), a(g.time()))
	case 8, 9, 10, 11, 30, 31, 32, 33, 34, 35:
		return call("Cron", a(g.cron()))
	case 12:
		return call("At", a(g.time()))
	case 13:
		return call("DailyAt", a(g.time()))
	case 14:
		return call("HourlyAt", a(g.int()))
	case 15:
		return call("TwiceDaily", a(g.int()), a(g.int()))
	case 16:
		return call("TwiceDailyAt", a(g.int()), a(g.int()), a(g.int()))
	case 17:
		return call("WeeklyOn", a(g.intOf("time.Weekday(vi)")), a(g.time()))
	case 18:
		c, v := g.ints("vds")
		return "Days(" + c + ")", map[string]any{"name": "Days", "args": []any{v}}
	case 19:
		return call("MonthlyOn", a(g.int()), a(g.time()))
	case 20:
		c, v := g.ints("vis")
		return "DaysOfMonth(" + c + ")", map[string]any{"name": "DaysOfMonth", "args": []any{v}}
	case 21:
		return call("TwiceMonthly", a(g.int()), a(g.int()), a(g.time()))
	case 22:
		return call("LastDayOfMonth", a(g.time()))
	case 23:
		return call("QuarterlyOn", a(g.int()), a(g.time()))
	case 24:
		return call("YearlyOn", a(g.intOf("time.Month(vi)")), a(g.int()), a(g.time()))
	}
	p := g.pick(genPlain)
	name, _, _ := strings.Cut(p, "(")

	return p, map[string]any{"name": name, "args": []any{}}
}

// chain is a chain of up to four methods: the code of each call, on a
// line of its own, and the request. One in 15 is a function's task with an
// output and a queue among its methods, which check rejects for the output
// before the queue, and which few chains reach by chance.
func (g gen) chain() ([]string, map[string]any) {
	code, ctor := g.ctor()
	var calls []string
	methods := []map[string]any{}
	for range g.r.IntN(5) {
		c, m := g.method()
		calls = append(calls, c)
		methods = append(methods, m)
	}
	if g.r.IntN(15) == 0 {
		code, ctor = `s.Call("report", run)`, map[string]any{"name": "Call", "args": []any{"report"}}
		for _, m := range []string{g.pick([]string{"SendOutputTo", "AppendOutputTo"}), g.pick([]string{"OnQueue", "OnConnection"})} {
			at := g.r.IntN(len(calls) + 1)
			calls = slices.Insert(calls, at, m+`("x")`)
			methods = slices.Insert(methods, at, map[string]any{"name": m, "args": []any{"x"}})
		}
	}

	return append([]string{code}, calls...), map[string]any{"ctor": ctor, "methods": methods}
}

// outputAndQueue reports whether a chain's request leaves a function's
// task with an output and a queue or a connection, each the last value
// its methods set.
func outputAndQueue(request map[string]any) bool {
	if request["ctor"].(map[string]any)["name"] != "Call" {
		return false
	}
	last := map[string]any{}
	for _, m := range request["methods"].([]map[string]any) {
		switch name := m["name"].(string); name {
		case "SendOutputTo", "AppendOutputTo":
			last["output"] = m["args"].([]any)[0]
		case "OnQueue", "OnConnection":
			last[name] = m["args"].([]any)[0]
		}
	}
	set := func(k string) bool { v, ok := last[k].(string); return ok && v != "" }

	return set("output") && (set("OnQueue") || set("OnConnection"))
}

// genSource writes chains as statements in a schedule function, which
// receives s, each call on its own line, with after(i, j) appended to the
// line of chain i's call j.
func genSource(pkg string, chains [][]string, after func(i, j int) string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"context\"\n\t\"time\"\n\n\t\"go.laravel.com/schedule\"\n)\n%s\n", pkg, genVars)
	b.WriteString("var _, _, _, _, _ = vs, vi, vss, vds, vis\n\nfunc Chains() []func(context.Context, *schedule.Schedule) {\n\treturn []func(context.Context, *schedule.Schedule){\n")
	for i, lines := range chains {
		b.WriteString("\t\tfunc(_ context.Context, s *schedule.Schedule) {\n")
		for j, line := range lines {
			b.WriteString("\t\t\t")
			if j > 0 {
				b.WriteString("\t")
			}
			b.WriteString(line)
			if j < len(lines)-1 {
				b.WriteString(".")
			}
			b.WriteString(after(i, j) + "\n")
		}
		b.WriteString("\t\t},\n")
	}
	b.WriteString("\t}\n}\n")

	return b.String()
}

// leanProblem is a problem of the Lean model, schedProblem in
// proof/Main.lean.
type leanProblem struct {
	Kind  string `json:"kind"`
	Expr  string `json:"expr"`
	Field int    `json:"field"`
	Text  string `json:"text"`
	D     int64  `json:"d"`
}

// leanTaskKinds are the Lean model's names of the task's own problems.
var leanTaskKinds = map[string]problemKind{
	"overlap": overlapProblem, "line": lineProblem, "emptyLine": emptyLineProblem,
	"needsName": needsNameProblem, "output": outputProblem, "queue": queueProblem, "scheduler": schedulerProblem,
}

// cronProblem is the cron package's Problem of p, a cron field's or a
// time's, which words it.
func (p leanProblem) cronProblem() cron.Problem {
	kind := map[string]cron.Kind{"fields": cron.Fields, "step": cron.Step, "value": cron.Value, "backward": cron.Backward, "time": cron.Time}[p.Kind]

	return cron.Problem{Kind: kind, Expr: p.Expr, Field: p.Field, Text: p.Text}
}

// inField reports whether p is a problem of one cron field.
func (p leanProblem) inField() bool {
	return p.Kind == "step" || p.Kind == "value" || p.Kind == "backward"
}

// problem is the analyzer's problem of p, which words it.
func (p leanProblem) problem() problem {
	if k, ok := leanTaskKinds[p.Kind]; ok {
		return problem{kind: k, line: p.Text, d: p.D}
	}

	return problem{cron: p.cronProblem()}
}
