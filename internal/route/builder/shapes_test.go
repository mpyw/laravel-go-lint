//declscope:core // the tests are one harness, which builder_test.go runs
package builder

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// shapeSource is a small framework. Each method of Q that returns a *Q is a candidate.
const shapeSource = `package shape

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
)

type Q struct {
	where  []string
	bind   map[string]any
	limit  *int
	parent *Q
	change []func(*Q)
}

var last *Q

type visitor interface{ Visit(q *Q) }

func (q *Q) clone() *Q {
	c := *q
	c.where = slices.Clip(q.where)
	c.bind = maps.Clone(q.bind)
	return &c
}

func (q *Q) shallow() *Q { c := *q; return &c }

func (q *Q) with(change func(c *Q)) *Q {
	c := q.clone()
	change(c)
	return c
}

func (q *Q) apply(change func(c *Q)) { change(q) }

// These change nothing.

func (q *Q) Same() *Q               { return q }
func (q *Q) New() *Q                { return &Q{where: []string{"a"}} }
func (q *Q) Append(s string) *Q     { c := q.clone(); c.where = append(c.where, s); return c }
func (q *Q) Bind(s string) *Q       { c := q.clone(); c.bind[s] = 1; return c }
func (q *Q) Limit(n int) *Q         { c := q.shallow(); c.limit = &n; return c }
func (q *Q) Parent() *Q             { return q.parent }
func (q *Q) Through(s string) *Q    { return q.with(func(c *Q) { c.where = append(c.where, s) }) }
func (q *Q) ThroughMap(s string) *Q { return q.with(func(c *Q) { c.bind[s] = s }) }
func (q *Q) Later(s string) *Q {
	c := q.shallow()
	c.change = append(slices.Clip(q.change), func(c *Q) { c.where[0] = s })
	return c
}
func (q *Q) Sorted() *Q {
	c := q.shallow()
	c.where = slices.Clone(q.where)
	slices.Sort(c.where)
	return c
}
func (q *Q) Loop(all ...string) *Q {
	for _, s := range all {
		q = q.Append(strings.ToLower(s))
	}
	return q
}
func (q *Q) Built() *Q {
	var b strings.Builder
	fmt.Fprintf(&b, "%d", 1)
	return q.Append(b.String())
}

// These call what they are given.

func (q *Q) When(ok bool, f func(*Q) *Q) *Q {
	if ok {
		return f(q)
	}
	return q
}
func (q *Q) Group(f func(*Q) *Q) *Q { return q.When(true, f) }
func (q *Q) Every(fs ...func(*Q) *Q) *Q {
	for _, f := range fs {
		q = f(q)
	}
	return q
}
func (q *Q) Wrapped(f func(*Q) *Q) *Q {
	return q.Group(func(q *Q) *Q { return f(q) })
}
func inner(f func(*Q) *Q) func(*Q) *Q { return func(q *Q) *Q { return f(q) } }
func (q *Q) Made(f func(*Q) *Q) *Q    { return q.Group(inner(f)) }

// These may refuse a value.

func (q *Q) Order(s string) *Q {
	if s == "" {
		panic("no column")
	}
	return q.Append(s)
}
func (q *Q) NotNil(p *int) *Q {
	if p == nil {
		panic("nil")
	}
	return q
}

// These change something.

func (q *Q) Set() *Q             { q.limit = nil; return q }
func (q *Q) SetDeep() *Q         { c := q.shallow(); *c.limit = 1; return c }
func (q *Q) SetMap(s string) *Q  { c := q.shallow(); c.bind[s] = 1; return c }
func (q *Q) SetElem(s string) *Q { c := q.clone(); c.where[0] = s; return c }
func (q *Q) Cut() *Q             { c := q.clone(); c.where = append(c.where[:1], "b"); return c }
func (q *Q) SortInPlace() *Q     { c := q.shallow(); slices.Sort(c.where); return c }
func (q *Q) SortOld() *Q         { sort.Strings(q.where); return q }
func (q *Q) Delete(s string) *Q  { delete(q.bind, s); return q }
func (q *Q) Keep() *Q            { last = q; return q }
func (q *Q) KeepElem() *Q        { last.where = nil; return q }
func (q *Q) Tell(c chan int) *Q  { c <- 1; return q }
func (q *Q) Hear(c chan int) *Q  { <-c; return q }
func (q *Q) Start() *Q           { go q.Same(); return q }
func (q *Q) Print() *Q           { fmt.Println(q); return q }
func (q *Q) Visit(v visitor) *Q  { v.Visit(q); return q }
func (q *Q) Run() *Q             { q.change[0](q); return q }
func (q *Q) ThroughDeep() *Q     { return q.with(func(c *Q) { *c.limit = 1 }) }
func (q *Q) Applied() *Q         { q.apply(func(c *Q) { c.limit = nil }); return q }
func (q *Q) Other(p *Q) *Q       { p.limit = nil; return q }
func (q *Q) Count() *Q {
	n := 0
	q.apply(func(*Q) { n++; q.limit = &n })
	return q
}
func (q *Q) Late() *Q {
	c := q.shallow()
	defer func() { c.bind["a"] = 1 }()
	return c
}
func (q *Q) Maybe(ok bool) *Q {
	c := q.clone()
	if ok {
		c.bind = q.bind
	}
	c.bind["a"] = 1
	return c
}
func (q *Q) Either(ok bool) *Q {
	c := q.shallow()
	if ok {
		c.bind = maps.Clone(q.bind)
	}
	c.bind["a"] = 1
	return c
}

// Table makes a query, and isn't given one.
func Table() *Q { return &Q{} }

// Refuse makes an error.
func Refuse() error { return fmt.Errorf("no") }

// Check may find nothing wrong.
func Check(ok bool) error {
	if ok {
		return nil
	}
	return Refuse()
}

// Save returns an error too, and has an effect.
func Save(q *Q) error { q.limit = nil; return nil }

// Known has an effect that is harmless.
func (q *Q) Known() *Q { last = q; return q }
`

// shapes builds shapeSource as a package of the framework.
func shapes(t *testing.T) (*ssa.Program, []*packages.Package) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "shape.go", shapeSource, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := &types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, info, err := ssautil.BuildPackage(conf, fset, types.NewPackage("go.laravel.com/shape", "shape"), []*ast.File{f}, 0)
	if err != nil {
		t.Fatal(err)
	}

	return pkg.Prog, []*packages.Package{{PkgPath: "go.laravel.com/shape", Syntax: []*ast.File{f}, Types: pkg.Pkg, TypesInfo: info, Fset: fset}}
}

// TestDeriveReadsEachShape runs derive over the small framework, so that each way to
// change something that was there keeps a function out of the table.
func TestDeriveReadsEachShape(t *testing.T) {
	prog, pkgs := shapes(t)
	d := derive(prog, pkgs, map[string]map[string]string{
		"(*go.laravel.com/shape.Q).Known": {"changes what it is given": "", "changes shared memory": "a test", "calls nothing": "a test"},
	})
	const q = "(*go.laravel.com/shape.Q)."
	copied := Builder{Returns: "q"}
	want := map[string]Builder{
		q + "When":                    {Returns: "q", Calls: []int{1}},
		q + "Group":                   {Returns: "q", Calls: []int{0}},
		q + "Every":                   {Returns: "q", Calls: []int{0}},
		q + "Wrapped":                 {Returns: "q", Calls: []int{0}},
		q + "Made":                    {Returns: "q", Calls: []int{0}},
		q + "Order":                   {Returns: "q", Refuses: true},
		"go.laravel.com/shape.Table":  {Returns: "q", Makes: true},
		"go.laravel.com/shape.Refuse": {Returns: "error", Makes: true, Answers: true},
	}
	for _, name := range []string{"Same", "New", "Append", "Bind", "Limit", "Parent", "Through", "ThroughMap", "Later", "Sorted", "Loop", "Built", "NotNil", "Known"} {
		want[q+name] = copied
	}
	equal := func(a, b Builder) bool {
		return a.Returns == b.Returns && a.Makes == b.Makes && a.Answers == b.Answers && a.Refuses == b.Refuses && len(a.Calls) == len(b.Calls) && (len(a.Calls) == 0 || a.Calls[0] == b.Calls[0])
	}
	for name, b := range want {
		if got, ok := d.builders[name]; !ok || !equal(got, b) {
			t.Errorf("%s is %+v (%s), want %+v", name, got, d.others[name], b)
		}
	}
	for name := range d.builders {
		if _, ok := want[name]; !ok {
			t.Errorf("%s changes something, but is said to change nothing", name)
		}
	}
	others := map[string]string{
		q + "Set":         "changes its receiver",
		q + "SetDeep":     "changes its receiver",
		q + "SetMap":      "changes its receiver",
		q + "SetElem":     "changes its receiver",
		q + "Cut":         "changes its receiver",
		q + "SortInPlace": "changes its receiver",
		q + "SortOld":     "calls sort.Strings",
		q + "Delete":      "changes its receiver",
		q + "Keep":        "changes shared memory",
		q + "KeepElem":    "changes shared memory",
		q + "Tell":        "uses a channel",
		q + "Hear":        "uses a channel",
		q + "Start":       "starts a goroutine",
		q + "Print":       "calls fmt.Println",
		q + "Visit":       "calls (go.laravel.com/shape.visitor).Visit",
		q + "Run":         "calls a func(*go.laravel.com/shape.Q)",
		q + "ThroughDeep": "changes its receiver",
		q + "Applied":     "changes its receiver",
		q + "Other":       "changes argument 0",
		q + "Count":       "changes its receiver",
		q + "Late":        "changes its receiver",
		q + "Either":      "changes its receiver",
		q + "Maybe":       "changes its receiver",
	}
	if !maps.Equal(d.others, others) {
		for name := range others {
			if d.others[name] != others[name] {
				t.Errorf("%s is said to do %q, want %q", name, d.others[name], others[name])
			}
		}
		for name, does := range d.others {
			if others[name] == "" {
				t.Errorf("%s is said to do %q", name, does)
			}
		}
	}
	if len(d.unused) != 2 {
		t.Errorf("the harmless effects that nothing has are %q, want two", d.unused)
	}
}
