// Package cached reports the values that go.laravel.com/cache can't store or give
// back: every value is stored as JSON, and read into the type that the reader names.
// Line numbers are those of go.laravel.com v0.5.0.
package cached

import (
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

const path = "go.laravel.com/cache"

// An op is what a function of the package does with a value.
type op int

const (
	// put stores args[at] (encode, cache/cache.go:573).
	put op = iota
	// putMany stores each value of the map at args[at] (cache/cache.go:257).
	putMany
	// remember stores what its function returns, and reads it back (cache.go:383, :405).
	remember
	// get reads what is stored (decode, cache/cache.go:548).
	get
)

type taker struct {
	op op
	// at is the index of the value, and ttl that of the lifetime, after the receiver.
	at, ttl int
}

// takers are the functions that store a value or read one, by the names of the methods
// of a *cache.Cache. The package's functions take the same after their context.
var takers = func() map[string]taker {
	methods := map[string]taker{
		"Put":            {put, 2, 3},
		"Add":            {put, 2, 3},
		"CompareAndSwap": {put, 3, 4},
		"PutMany":        {putMany, 1, 2},
		"Remember":       {remember, 0, 2},
		"Flexible":       {remember, 0, 3},
		"Get":            {get, 0, 0},
		"Many":           {get, 0, 0},
		"Pull":           {get, 0, 0},
	}
	out := map[string]taker{}
	for name, t := range methods {
		out["(*"+path+".Cache)."+name], out[path+"."+name] = t, t
	}

	return out
}()

// Run reports each value that the cache can't store, or can't give back.
func Run(pass *analysis.Pass) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(pkg *types.Package) bool { return pkg.Path() == path }) {
		return
	}
	names := map[string]bool{}
	for name := range maps.Keys(takers) {
		names[name] = true
	}
	stored.Calls(pass, names, func(call *ast.CallExpr, name string, args []ast.Expr) {
		t := takers[name]
		switch t.op {
		case put, putMany:
			// Nothing is stored for a lifetime that isn't positive (cache.go:230, :291).
			if ttl := pass.TypesInfo.Types[args[t.ttl]].Value; ttl != nil && constant.Sign(ttl) <= 0 {
				return
			}
			v := stored.Value{Act: "caching of %s"}
			if t.op == put {
				stored.Given(pass, args[t.at], v)
				return
			}
			literal, ok := ast.Unparen(args[t.at]).(*ast.CompositeLit)
			if !ok {
				return
			}
			for _, element := range literal.Elts {
				if entry, ok := element.(*ast.KeyValueExpr); ok {
					stored.Given(pass, entry.Value, v)
				}
			}
		case remember:
			result := value(pass, call)
			stored.Report(pass, stored.Value{
				At: call, Type: result, As: result,
				Act: "caching of %s", Back: "the cache never gives %s back", Held: "the cache never gives a %s back, unless it is nil",
			})
		case get:
			read(pass, call, value(pass, call))
		}
	})
}

// value returns the type argument of the call, which every function that reads has.
func value(pass *analysis.Pass, call *ast.CallExpr) types.Type {
	fun := ast.Unparen(call.Fun)
	switch index := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(index.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(index.X)
	}
	id, _ := fun.(*ast.Ident)
	if selector, ok := fun.(*ast.SelectorExpr); ok {
		id = selector.Sel
	}

	return pass.TypesInfo.Instances[id].TypeArgs.At(0)
}

// read reports a type that no stored value can be read as, but null. What is wrong
// deeper in a type may be left out of the JSON that another writer stored.
func read(pass *analysis.Pass, call *ast.CallExpr, t types.Type) {
	why := ""
	if i, ok := t.Underlying().(*types.Interface); ok {
		if _, generic := types.Unalias(t).(*types.TypeParam); !generic && !i.Empty() && !decode.Itself(t) {
			why = "encoding/json/v2 can't decode it, an interface with methods: read it as the type that was stored"
		}
	} else if failure := decode.Find(t); failure != nil && failure.Path == "" {
		why = failure.Words()
	} else if types.TypeString(types.Unalias(t), nil) == "time.Duration" && !decode.Itself(t) {
		why = "encoding/json/v2 can't decode it (no default representation): read it as an int64, and store it as one"
	}
	if words := schema.TypeWords("every read of a stored %s fails, since ", t); why != "" && words != "" {
		pass.ReportRangef(call, "%s", words+why)
	}
}
