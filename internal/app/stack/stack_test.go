package stack_test

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/app/stack"
	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
)

const folder = "app/loosened/"

// source is a package that imports others and has code.
func source(name, code string, imports ...string) string {
	text := "package " + name + "\n\nimport (\n\t\"go.laravel.com\"\n\t\"go.laravel.com/config\"\n\t\"go.laravel.com/middleware\"\n\t\"go.laravel.com/web\"\n"
	for _, path := range imports {
		text += "\t_ \"example.com/app/" + folder + path + "\"\n"
	}

	return text + ")\n\nvar (\n\t_ laravel.Options\n\t_ config.Config\n\t_ middleware.TrimStrings\n\t_ web.Stack\n)\n\n" + code + "\n"
}

// others are the lines of a package that an application has below it, by whether they may
// change what its function finds, or whether it is called.
var others = map[bool][]string{
	true: {
		`func Change(m *laravel.Middleware) { m.Remove(middleware.ValidateCSRFToken{}) }`,
		`func Change(m *laravel.Middleware) { m.Web.Remove(&middleware.ValidateCSRFToken{}) }`,
		`func Change(s *web.Stack) { s.Remove(middleware.ValidateCSRFToken{}) }`,
		`func Change(m *laravel.Middleware) { m.Replace(middleware.ValidateCSRFToken{OriginOnly: true}) }`,
		`func Change(m *laravel.Middleware) { m.Web.Append(middleware.ValidateCSRFToken{OriginOnly: true}) }`,
		`func Change(m *laravel.Middleware) { m.Web.Prepend(middleware.ValidateCSRFToken{}) }`,
		`func Change(m *laravel.Middleware, all []web.Middleware) { m.Remove(all...) }`,
		`func Change(m *laravel.Middleware, one web.Middleware) { m.Remove(one) }`,
		`func Change(m *laravel.Middleware) { m.Web = web.Stack{} }`,
		`func Change(m *laravel.Middleware) { *m = laravel.Middleware{} }`,
		`func Change(m *laravel.Middleware) { m.Web[0] = nil }`,
		`func Change(s *web.Stack) { *s = nil }`,
		`func Change(s *web.Stack) { (*s)[0] = nil }`,
		`type Group = *web.Stack; func Change(s Group) { *s = web.Stack{} }`,
		`type Group web.Stack; func Change(m *laravel.Middleware) { g := (*Group)(&m.Web); *g = nil }`,
		`func Change(m *laravel.Middleware) { web := m.Web; web[0] = nil }`,
		`func Change(m *laravel.Middleware) { for _, s := range []*web.Stack{&m.Web} { println(s) } }`,
		`func Change(m *laravel.Middleware) { for i, all := 0, m.Web; i < 1; i++ { println(all) } }`,
		`func Change(m *laravel.Middleware) { copy(m.Web, m.Web[1:]) }`,
		`func Change(m *laravel.Middleware) { set(&m.Web, nil) }; func set[T any](p *T, value T) { *p = value }`,
		`func Change(m *laravel.Middleware) { remove := m.Remove; remove(middleware.ValidateCSRFToken{}) }`,
		`func Change(m *laravel.Middleware) { strip(m) }; func strip(r interface{ Remove(...web.Middleware) }) { r.Remove(middleware.ValidateCSRFToken{}) }`,
		`func Read(o laravel.Options) bool { return o.Middleware == nil }`,
		`func Read(o *laravel.Options) any { return &o.Middleware }`,
		`func Wrap(o *laravel.Options) { base := o.Middleware; o.Middleware = func(m *laravel.Middleware, c *config.Config) { base(m, c) } }`,
		`func Set(o *laravel.Options, f func(*laravel.Middleware, *config.Config)) { o.Middleware = f }`,
		`func Change(m *laravel.Middleware) { m.StatefulAPI = true }`,
	},
	false: {
		`func Change(m *laravel.Middleware) { m.Remove(middleware.TrimStrings{}) }`,
		`func Change(m *laravel.Middleware) { m.Web.Append(middleware.TrustHosts{}) }`,
		`func Change(m *laravel.Middleware) { m.TrustedProxies, m.TrustedHeaders, m.Tokens, m.TokenPrefix = nil, nil, true, "app_" }`,
		`func Read(m *laravel.Middleware) int { return len(names(m.Web, m)) }; func names(s web.Stack, _ *laravel.Middleware) []string { return s.Names() }`,
		`func Read(m *laravel.Middleware, f func(*laravel.Middleware)) { f(m); for _, one := range m.Web { println(one) } }`,
		`var Other = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Remove(middleware.ValidateCSRFToken{}) }}`,
	},
}

// TestWholePrograms runs the analyzer as go vet does, on applications whose function and
// what changes it are in packages that they import through another.
func TestWholePrograms(t *testing.T) {
	sources := map[string]string{
		folder + "options": source("options", `var Options = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"hooks/*"}})
}}`),
		folder + "above":  source("above", "", "options"),
		folder + "simple": source("main", "func main() {}", "above"),
	}
	want := []string{folder + "simple"}
	codes := map[string]string{}
	for changes, all := range others {
		for i, code := range all {
			name := map[bool]string{true: "changes", false: "keeps"}[changes] + strconv.Itoa(i)
			sources[folder+name] = source(name, code)
			sources[folder+name+"above"] = source("above", "", name)
			sources[folder+name+"main"] = source("main", "func main() {}", "above", name+"above")
			codes[folder+name+"main"] = code
			if !changes {
				want = append(want, folder+name+"main")
			}
		}
	}
	got := vetted.Messages(t, stack.Analyzer, "example.com/app", sources)
	for _, name := range want {
		if len(got[name]) != 1 || !strings.HasPrefix(got[name][0], "the Except at example.com/app/app/loosened/options/options.go:18 has no effect") {
			t.Errorf("%s has the reports %q, with this code beside it: %s", name, got[name], codes[name])
		}
		delete(got, name)
	}
	for _, name := range slices.Sorted(maps.Keys(got)) {
		t.Errorf("%s has the reports %q, with this code beside it: %s", name, got[name], codes[name])
	}
	if got := vetted.Messages(t, stack.Analyzer, "example.com/other", sources); len(got) > 0 {
		t.Errorf("the functions of another module have the reports %q", got)
	}
}

// TestAFunctionThatAnotherCalls gives the options a function by its name. It has a report
// unless other code calls it, which may take the default middleware out first.
func TestAFunctionThatAnotherCalls(t *testing.T) {
	const declared = `func Add(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"hooks/*"}})
}
`
	got := vetted.Messages(t, stack.Analyzer, "example.com/app", map[string]string{
		folder + "add":     source("add", declared+"var Options = laravel.Options{Middleware: (Add)}"),
		folder + "alone":   source("main", "func main() {}", "add"),
		folder + "calling": using(source("main", "func main() { add.Add(nil, nil) }", "add")),
		folder + "itself":  source("main", declared+"func main() { _ = laravel.Options{Middleware: Add}; Add(nil, nil) }"),
		folder + "giving":  using(source("main", "func main() { _ = laravel.Options{Middleware: add.Add} }", "add")),
	})
	if len(got) != 2 || len(got[folder+"alone"]) != 1 || len(got[folder+"giving"]) != 1 {
		t.Errorf("the reports are %q", got)
	}
}

// using gives the source with a name for its import.
func using(source string) string {
	return strings.Replace(source, "_ \"example.com", "\"example.com", 1)
}

func TestFact(*testing.T) { new(stack.Fact).AFact() }
