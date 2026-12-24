//declscope:namespace table
package table

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/packages"
)

// shapesSource is a framework with one function for each thing that the reader
// must follow, or must not take for certain.
const shapesSource = `package shape

import "context"

type key struct{}

type App struct{ name string }

func get(ctx context.Context, function string) *App {
	app, ok := ctx.Value(key{}).(*App)
	if !ok {
		panic(function + " needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()")
	}

	return app
}

func has(ctx context.Context) bool {
	_, ok := ctx.Value(key{}).(*App)
	return ok
}

func own(ctx context.Context) *App {
	app, _ := ctx.Value("own").(*App)
	return app
}

type Handle struct{ app *App }

func (h *Handle) in(ctx context.Context, function string) *App {
	if h.app != nil {
		return h.app
	}

	return get(ctx, function)
}

func Always(ctx context.Context) string { return get(ctx, "shape.Always").name }

func (Handle) Always(ctx context.Context) string { return get(ctx, "shape.Handle.Always").name }

func Fresh(ctx context.Context) *App { return new(Handle).in(ctx, "shape.Fresh") }

func Second(name string, ctx context.Context) *App { return get(ctx, "shape.Second") }

func Wrapped(ctx context.Context) *App {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	return get(ctx, "shape.Wrapped")
}

func OwnValue(ctx context.Context) *App {
	if app := own(ctx); app != nil {
		return app
	}
	return get(ctx, "shape.OwnValue")
}

func AfterAnotherMistake(ctx context.Context, name string) *App {
	if name == "" {
		panic("shape: no name")
	}
	return get(ctx, "shape.AfterAnotherMistake")
}

func AfterLoop(ctx context.Context, names []string) *App {
	for range names {
		names = nil
	}
	return get(ctx, "shape.AfterLoop")
}

func Ranges(ctx context.Context) (n int) {
	for range get(ctx, "shape.Ranges").name {
		n++
	}
	return n
}

func BothWays(ctx context.Context, a bool) *App {
	if a {
		return get(ctx, "shape.BothWays")
	} else {
		return get(ctx, "shape.BothWays")
	}
}

func GivesOwn(ctx context.Context, app *App) *App {
	ctx = context.WithValue(ctx, "own", app)
	if app := own(ctx); app != nil {
		return app
	}
	return get(ctx, "shape.GivesOwn")
}

// The rest needn't panic, or not in words that are known.

func OneWay(ctx context.Context, a bool) *App {
	if a {
		return get(ctx, "shape.OneWay")
	}
	return nil
}

func ReturnsFirst(ctx context.Context, name string) *App {
	if name == "" {
		return nil
	}
	return get(ctx, "shape.ReturnsFirst")
}

func ReturnsInLoop(ctx context.Context, names []string) *App {
	for _, name := range names {
		if name == "" {
			return nil
		}
	}
	return get(ctx, "shape.ReturnsInLoop")
}

func ReturnsInSwitch(ctx context.Context, name string) *App {
	switch name {
	case "":
		return nil
	}
	return get(ctx, "shape.ReturnsInSwitch")
}

func TwoNames(ctx context.Context, a bool) *App {
	if a {
		return get(ctx, "shape.One")
	}
	return get(ctx, "shape.Two")
}

func InLoop(ctx context.Context, names []string) {
	for range names {
		get(ctx, "shape.InLoop")
	}
}

func InCondition(ctx context.Context, a bool) bool { return a && get(ctx, "shape.InCondition") != nil }

func Later(ctx context.Context) { go get(ctx, "shape.Later") }

func InLiteral(ctx context.Context) func() *App {
	return func() *App { return get(ctx, "shape.InLiteral") }
}

func Asks(ctx context.Context) *App {
	if !has(ctx) {
		return nil
	}
	return get(ctx, "shape.Asks")
}

func Recovers(ctx context.Context) *App {
	defer func() { _ = recover() }()
	return get(ctx, "shape.Recovers")
}

func (h *Handle) Bound(ctx context.Context) *App { return h.in(ctx, "shape.Handle.Bound") }

func Changes(ctx context.Context, app *App) *App {
	h := &Handle{}
	h.app = app
	return h.in(ctx, "shape.Changes")
}

func ChangedInLiteral(ctx context.Context, run func(func()), app *App) *App {
	var found *App
	run(func() { found = app })
	if found != nil {
		return found
	}
	return get(ctx, "shape.ChangedInLiteral")
}

func ChangedInLoop(ctx context.Context, apps []*App) *App {
	var found *App
	for _, app := range apps {
		if found != nil {
			return found
		}
		found = app
	}
	return get(ctx, "shape.ChangedInLoop")
}

func ChangedByAddress(ctx context.Context, fill func(**App)) *App {
	var found *App
	fill(&found)
	if found != nil {
		return found
	}
	return get(ctx, "shape.ChangedByAddress")
}

func capture() { _ = recover() }

func RecoversByName(ctx context.Context) *App {
	defer capture()
	return get(ctx, "shape.RecoversByName")
}

func Options(ctx context.Context, options ...func(*Handle)) *App {
	h := &Handle{}
	for _, option := range options {
		option(h)
	}
	return h.in(ctx, "shape.Options")
}

func Option(ctx context.Context, option func(*Handle)) *App {
	h := &Handle{}
	option(h)
	return h.in(ctx, "shape.Option")
}

func (h *Handle) use(app *App) { h.app = app }

func ChangedByMethod(ctx context.Context, app *App) *App {
	h := &Handle{}
	h.use(app)
	return h.in(ctx, "shape.ChangedByMethod")
}

func ChangedByAlias(ctx context.Context, app *App) *App {
	h := &Handle{}
	other := h
	other.app = app
	return h.in(ctx, "shape.ChangedByAlias")
}

func WithoutName(ctx context.Context) *App {
	name, _ := ctx.Value("name").(string)
	if name == "" {
		return nil
	}
	return get(ctx, "shape.WithoutName")
}

func Replaced(ctx context.Context, other context.Context) *App {
	ctx = replace(ctx)
	return get(ctx, "shape.Replaced")
}

func replace(ctx context.Context) context.Context { return application{ctx} }

type application struct{ context.Context }

func unexported(ctx context.Context) *App { return get(ctx, "shape.unexported") }

func NoContext() *App { return unexported(context.Background()) }
`

// shapes type-checks shapesSource as a package of the framework.
func shapes(t *testing.T) []*packages.Package {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "shape.go", shapesSource, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, Instances: map[*ast.Ident]types.Instance{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("go.laravel.com/shape", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}

	return []*packages.Package{{PkgPath: pkg.Path(), Syntax: []*ast.File{f}, Types: pkg, TypesInfo: info, Fset: fset}}
}
