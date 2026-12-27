//declscope:namespace services

package services_test

import (
	"fmt"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/app/services"
	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
)

// A shape is a program that asks for a *kit.Services, with the function that builds its
// services.
type shape struct {
	// services is the value of laravel.Options.Services, or "" for options without it.
	services string
	// kit, boot, and app are more declarations of the package of the services, of the one of
	// the options, and of package main.
	kit, boot, app string
	// ask is what a handler does, and run the body of main, when they aren't the plain ones.
	ask, run string
}

const (
	value   = `func(*config.Env, *laravel.App) any { return kit.Services{} }`
	pointer = `func(*config.Env, *laravel.App) any { return &kit.Services{} }`
)

// reported are the shapes with a report.
var reported = map[string]shape{
	"literal":     {services: value},
	"parentheses": {services: `(` + value + `)`},
	"twoplaces":   {services: `func(_ *config.Env, app *laravel.App) any { if app == nil { return kit.Services{} }; return kit.Services{} }`},
	"inner":       {services: `func(*config.Env, *laravel.App) any { _ = func() any { return nil }; return kit.Services{} }`},
	"alias":       {services: `func(*config.Env, *laravel.App) any { return Alias{} }`, boot: `type Alias = kit.Services`},
	"named":       {services: `build`, boot: `func build(*config.Env, *laravel.App) any { return kit.Services{} }`},
	"elsewhere":   {services: `kit.Build`, kit: `func Build(*config.Env, *laravel.App) any { return Services{} }`},
	"method":      {services: `builder{}.build`, boot: `type builder struct{}; func (builder) build(*config.Env, *laravel.App) any { return kit.Services{} }`},
	"generic":     {services: `build[int]`, boot: `func build[T any](*config.Env, *laravel.App) any { return kit.Services{} }`},
	"instance":    {services: `func(*config.Env, *laravel.App) any { return kit.Box[int]{} }`, ask: `laravel.ServicesOf[*kit.Box[int]](r)`},
	"wrapper":     {services: value, kit: `func Wrapped(ctx context.Context) *Services { return From(ctx) }`, ask: `kit.Wrapped(r)`},
	"askmethod":   {services: value, boot: `type job struct{}; func (job) Handle(ctx context.Context) error { laravel.ServicesOf[*kit.Services](ctx); return nil }`, ask: `_ = r`},
	"asklater":    {services: value, boot: `var ask = laravel.ServicesOf[*kit.Services]`, ask: `_ = r`},
	"assigned":    {run: `options := laravel.Options{}; options.Services = ` + value + `; laravel.Run(options)`, app: `var _ = kit.From`},
	"held":        {services: value, boot: `var all = []laravel.Options{Options()}; func Start() { laravel.Run(all[0]) }`, run: `boot.Start()`},
	// Another package's services have nothing to do with these.
	"beside": {services: value, boot: `type other struct{}; func register(app *laravel.Registrar) { app.Services(other{}); laravel.Builder[other](app) }`},
	// The probe of the pointer to the pointer has no report of its own.
	"probed": {services: value, boot: `func has(ctx context.Context) (ok bool) { defer func() { ok = recover() == nil }(); laravel.ServicesOf[**kit.Services](ctx); return true }`},
}

// silent are those without one.
var silent = map[string]shape{
	"right":     {services: pointer},
	"twotypes":  {services: `func(_ *config.Env, app *laravel.App) any { if app == nil { return &kit.Services{} }; return kit.Services{} }`},
	"thirdtype": {services: `func(_ *config.Env, app *laravel.App) any { if app == nil { return &kit.Services{} }; if app != nil { return kit.Services{} }; return kit.Services{} }`},
	"maybenil":  {services: `func(_ *config.Env, app *laravel.App) any { if app == nil { return nil }; return kit.Services{} }`},
	"nil":       {services: `func(*config.Env, *laravel.App) any { return nil }`},
	"any":       {services: `func(*config.Env, *laravel.App) any { return any(kit.Services{}) }`},
	"interface": {services: `func(*config.Env, *laravel.App) any { return fmt.Stringer(nil) }`},
	"result":    {services: `func(*config.Env, *laravel.App) (s any) { defer func() { s = &kit.Services{} }(); return kit.Services{} }`},
	"never":     {services: `func(*config.Env, *laravel.App) any { panic("") }`},
	"variable":  {services: `build`, boot: `var build = ` + value},
	"made":      {services: `build()`, boot: `func build() func(*config.Env, *laravel.App) any { return ` + value + ` }`},
	"unsure":    {services: `build`, boot: `func build(*config.Env, *laravel.App) any { return other() }; func other() any { return nil }`},
	"parameter": {services: `build[kit.Services]`, boot: `func build[T any](*config.Env, *laravel.App) any { var none T; return none }`},
	"unnamed":   {services: `func(*config.Env, *laravel.App) any { return struct{}{} }`},
	"embedded":  {services: `func(*config.Env, *laravel.App) any { return own{} }`, boot: `type own struct{ kit.Services }`},
	// Another application may be the one that needs the pointer.
	"second":      {services: value, boot: `func Other() laravel.Options { return laravel.Options{Services: ` + pointer + `} }`},
	"secondvalue": {services: value, boot: `func Other() laravel.Options { return laravel.Options{Services: ` + value + `} }`},
	"built":       {services: value, boot: `func build(*config.Env, *laravel.App) int { return 0 }; func Other() laravel.Options { return laravel.Options{Services: laravel.BuildServices(build)} }`},
	"unused":      {services: value, run: `laravel.Run(laravel.Options{})`, app: `var _ boot.Kept`, boot: `type Kept struct{}`},
	// This asks for what the application holds.
	"both": {services: value, ask: `kit.From(r); laravel.ServicesOf[kit.Services](r)`},
	// Something else may register the pointer.
	"registered": {services: value, boot: `func register(app *laravel.Registrar) { app.Services(&kit.Services{}) }`},
	"collected":  {services: value, boot: `func register(app *laravel.Registrar) { laravel.Builder[kit.Services](app) }`},
	"open":       {services: value, boot: `func register(app *laravel.Registrar, v any) { app.Services(v) }`},
	"wrapped":    {services: value, boot: `func wrap(o *laravel.Options) { inner := o.Services; _ = inner }`},
	"removed":    {services: value, boot: `func remove(o *laravel.Options) { o.Services = nil }`},
	// No code of the program is certain to ask.
	"uncalled":  {services: value, ask: `_ = r`},
	"recovered": {services: value, ask: `has(r)`, boot: `func has(ctx context.Context) (ok bool) { defer func() { ok = recover() == nil }(); laravel.ServicesOf[*kit.Services](ctx); return true }`},
	"probe":     {services: value, ask: `has(r)`, boot: `var has = func(ctx context.Context) (ok bool) { defer func() { ok = recover() == nil }(); laravel.ServicesOf[*kit.Services](ctx); return true }`},
	"chosen":    {services: value, boot: `func get[T any](ctx context.Context) *T { return laravel.ServicesOf[*T](ctx) }`},
}

// sources writes the three packages of a shape.
func (s shape) sources(name string) map[string]string {
	folder := "app/plainly/" + name + "/"
	ask, run := s.ask, s.run
	if ask == "" {
		ask = "kit.From(r)"
	}
	if run == "" {
		run = "laravel.Run(boot.Options())"
	}
	options := "laravel.Options{}"
	if s.services != "" {
		options = "laravel.Options{\nServices: " + s.services + ",\n}"
	}
	imports := func(paths ...string) string {
		text := "import (\n\t\"context\"\n\t\"fmt\"\n\n\t\"go.laravel.com\"\n\t\"go.laravel.com/config\"\n\t\"go.laravel.com/web\"\n"
		for _, path := range paths {
			text += fmt.Sprintf("\t%q\n", "example.com/app/"+folder+path)
		}

		return text + ")\n\nvar (\n\t_ context.Context\n\t_ fmt.Stringer\n\t_ laravel.Options\n\t_ config.Env\n\t_ web.Request\n)\n\n"
	}

	return map[string]string{
		folder + "kit":  "package kit\n\n" + imports() + "type Services struct{}\n\ntype Box[T any] struct{ Value T }\n\nfunc From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }\n\n" + s.kit + "\n",
		folder + "boot": "package boot\n\n" + imports("kit") + "var _ kit.Services\n\nfunc Show(r *web.Request) { " + ask + " }\n\n" + s.boot + "\n\nfunc Options() laravel.Options { return " + options + " }\n",
		folder + "app":  "package main\n\n" + imports("kit", "boot") + "var (\n\t_ kit.Services\n\t_ = boot.Show\n)\n\n" + s.app + "\n\nfunc main() { " + run + " }\n",
	}
}

func TestPlainFunctions(t *testing.T) {
	all := map[string]string{}
	for _, shapes := range []map[string]shape{reported, silent} {
		for name, s := range shapes {
			for path, source := range s.sources(name) {
				all[path] = source
			}
		}
	}
	// This package registers the pointer, and the one between tells of it without the
	// framework in its API.
	between := shape{services: value}.sources("between")
	between["app/plainly/between/deep"] = "package deep\n\nimport (\n\t\"example.com/app/app/plainly/between/kit\"\n\t\"go.laravel.com\"\n)\n\nfunc Register(app *laravel.Registrar) { app.Services(&kit.Services{}) }\n"
	between["app/plainly/between/middle"] = "package middle\n\nimport \"example.com/app/app/plainly/between/deep\"\n\nfunc Name() string { _ = deep.Register; return \"\" }\n"
	between["app/plainly/between/boot"] = strings.Replace(between["app/plainly/between/boot"], "import (", "import (\n\t_ \"example.com/app/app/plainly/between/middle\"", 1)
	for path, source := range between {
		all[path] = source
	}
	got := vetted.Messages(t, services.PlainAnalyzer, "example.com/app", all)
	for name := range reported {
		path := "app/plainly/" + name + "/app"
		if len(got[path]) != 1 || !strings.HasPrefix(got[path][0], "the application has services of type kit.") {
			t.Errorf("%s has the reports %q", name, got[path])
		}
		delete(got, path)
	}
	for path, messages := range got {
		t.Errorf("%s has the reports %q", path, messages)
	}
	// The services of a library aren't the user's to change.
	source := reported["literal"].sources("literal")
	if got := vetted.Messages(t, services.PlainAnalyzer, "example.com/app/app/plainly/literal/app", source); len(got) != 0 {
		t.Errorf("the services of another module have the reports %q", got)
	}
}

func TestProgramIsAFact(t *testing.T) {
	var f analysis.Fact = &services.Program{}
	f.AFact()
}
