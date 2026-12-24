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

import (
	"context"
	"crypto/rand"
	"slices"
)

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

func Counts(ctx context.Context) *App {
	n := 0
	n++
	if n > 0 {
		return nil
	}
	return get(ctx, "shape.Counts")
}

func Subtracts(ctx context.Context) *App {
	n := 0
	n -= 1
	if n < 0 {
		return nil
	}
	return get(ctx, "shape.Subtracts")
}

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

// The receivers that have no application of their own, and those that may.

type Query struct {
	app   *App
	table string
	list  []string
}

func Table(name string) *Query { return &Query{table: name} }

func Both(name string) *Query { return Table(name).Where("a") }

func Owned(app *App) *Query { return &Query{app: app} }

func (q *Query) clone() *Query {
	c := *q
	c.list = append([]string{}, c.list...)
	return &c
}

func (q *Query) in(ctx context.Context, function string) *App {
	if q.app != nil {
		return q.app
	}
	return get(ctx, function)
}

func (q *Query) Get(ctx context.Context) *App { return q.in(ctx, "shape.Query.Get") }

func (q *Query) All(ctx context.Context) *App {
	for {
		if app := q.Get(ctx); app != nil {
			return app
		}
	}
}

func byGet(ctx context.Context, q *Query) *App { return q.Get(ctx) }

func through(ctx context.Context, q *Query, read func(context.Context, *Query) *App) *App {
	return read(ctx, q)
}

func (q *Query) Through(ctx context.Context) *App { return through(ctx, q, byGet) }

func run(ctx context.Context, read func(context.Context) *App) *App { return read(ctx) }

func (q *Query) ByMethod(ctx context.Context) *App { return run(ctx, q.Get) }

func (q *Query) Joined(ctx context.Context) *App {
	if len(q.list) == 0 {
		return nil
	}
	return q.in(ctx, "shape.Query.Joined")
}

func (q *Query) Where(name string) *Query {
	c := q.clone()
	c.list = append(c.list, name)
	return c
}

func (q *Query) If(a bool, name string) *Query {
	if !a {
		return q
	}
	return q.Where(name)
}

func (q *Query) Each(names []string) *Query {
	for _, name := range names {
		q = q.Where(name)
	}
	return q
}

func (q *Query) Named(names []string) *Query {
	c := q.clone()
	for _, name := range names {
		c.table = name
	}
	return c
}

func (q *Query) Copied(app *App) *Query {
	c := *q
	c.app = app
	return q
}

func (q *Query) On(app *App) *Query {
	c := q.clone()
	c.app = app
	return c
}

func (q *Query) Maybe(a bool, app *App) *Query {
	if !a {
		return q
	}
	return q.On(app)
}

func (q *Query) When(change func(*Query) *Query) *Query { return change(q) }

func (q *Query) Tap(look func(*Query)) *Query {
	look(q)
	return q
}

func (q *Query) TapBy(look func(*Query)) *Query {
	q.Tap(look)
	return q
}

type Filler interface{ Fill(q *Query) }

func (q *Query) FillBy(f Filler) *Query {
	f.Fill(q)
	return q
}

func (q *Query) TapLiteral(run func(func()), look func(*Query)) *Query {
	run(func() { look(q) })
	return q
}

func (q *Query) Set(app *App) *Query {
	other := q
	other.app = app
	return q
}

func (q *Query) SetBy(app *App) *Query {
	q.Set(app)
	return q
}

func (q *Query) SetLater(app *App) *Query {
	defer q.Set(app)
	return q
}

func (q *Query) SetEach(apps []*App) *Query {
	for _, app := range apps {
		if q.app != nil {
			return q
		}
		q.Set(app)
	}
	return Table("a")
}

type Bag struct {
	list []string
}

func NewBag() *Bag { return &Bag{} }

func (b *Bag) Get(ctx context.Context) *App {
	if len(b.list) > 0 {
		return nil
	}
	return get(ctx, "shape.Bag.Get")
}

func (b *Bag) Twice() *Bag {
	c := *b
	c.list = slices.Concat(b.list, b.list)
	return &c
}

func (b *Bag) Add(name string) *Bag { return &Bag{append(b.list, name)} }

type Store struct{ name string }

func Use(name string) *Store { return &Store{name} }

func (s *Store) Get(ctx context.Context) *App {
	switch {
	case s.name != "":
		return get(ctx, "shape.Use")
	default:
		return get(ctx, "shape.Store")
	}
}

// A Builder needs nothing itself, but gives a value that does.
type Builder struct{ name string }

func Build() *Builder { return &Builder{} }

func (b *Builder) Name(name string) *Builder { return &Builder{name} }

func (b *Builder) Query() *Query { return Table(b.name) }

// A Plain gives nothing that does.
type Plain struct{ name string }

func NewPlain() *Plain { return &Plain{} }

func (p *Plain) Name(name string) *Plain { return &Plain{name} }

// A Key is of the store that gave it.
type Key struct {
	store *Store
	owner string
}

func (s *Store) Key() *Key { return &Key{s, rand.Text()} }

func (s *Store) OldKey(owner string) *Key { return &Key{s, owner} }

func (k *Key) Drop(ctx context.Context) *App {
	if k.owner == "" {
		return nil
	}
	return k.store.Get(ctx)
}

func (k *Key) Read(ctx context.Context) *App { return k.store.Get(ctx) }

type Lock struct{ ttl int }

func NewLock(ttl int) *Lock {
	if ttl <= 0 {
		panic("shape: no lifetime")
	}
	return &Lock{ttl}
}

func OldLock() *Lock { return &Lock{} }

func (l *Lock) Take(ctx context.Context) *App {
	if l.ttl <= 0 {
		return nil
	}
	return get(ctx, "shape.Lock.Take")
}

func Once() func(context.Context) *App {
	return func(ctx context.Context) *App { return get(ctx, "shape.Once") }
}

func Unless(a bool) func(context.Context) *App {
	return func(ctx context.Context) *App {
		if a {
			return nil
		}
		return get(ctx, "shape.Unless")
	}
}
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
