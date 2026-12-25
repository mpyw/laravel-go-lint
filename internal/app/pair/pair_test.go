package pair

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// others are the functions that hand keys and values on, and aren't in takers.
var others = map[string]string{
	"(*go.laravel.com/web.Kernel).Report": "it adds pairs of its own after them, so a key without a value takes the next one",
}

// TestTakersAreTheFrameworks finds each exported function that hands its last
// parameter, a ...any, on to a function of log/slog, or to tracing.parseAttrs, which
// may read it as keys and values.
func TestTakersAreTheFrameworks(t *testing.T) {
	const parse = "go.laravel.com/tracing.parseAttrs"
	pkgs := framework.All(t)
	decls := framework.Declared(pkgs)
	hands := map[string]bool{parse: true}
	last := func(sig *types.Signature) *types.Var {
		if n := sig.Params().Len(); n > 0 && types.TypeString(sig.Params().At(n-1).Type(), nil) == "[]any" {
			return sig.Params().At(n - 1)
		}

		return nil
	}
	for grew := true; grew; {
		grew = false
		for _, pkg := range pkgs {
			for fn, fd := range decls {
				own := last(fn.Signature())
				if fn.Pkg() != pkg.Types || fd.Body == nil || own == nil || hands[fn.FullName()] {
					continue
				}
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok || len(call.Args) == 0 {
						return true
					}
					callee := typeutil.StaticCallee(pkg.TypesInfo, call)
					id, isName := call.Args[len(call.Args)-1].(*ast.Ident)
					if callee == nil || callee.Pkg() == nil || !isName || pkg.TypesInfo.Uses[id] != own {
						return true
					}
					if hands[callee.FullName()] || callee.Pkg().Path() == "log/slog" && callee.Signature().Variadic() {
						hands[fn.FullName()], grew = true, true
					}

					return true
				})
			}
		}
	}
	var got []string
	for fn := range decls {
		if hands[fn.FullName()] && fn.Exported() && !strings.Contains(fn.Pkg().Path(), "/internal/") && !unexportedReceiver(fn) {
			got = append(got, fn.FullName())
		}
	}
	slices.Sort(got)
	want := slices.Sorted(maps.Keys(others))
	want = slices.AppendSeq(want, maps.Keys(takers))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the framework's functions that hand on keys and values are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for fn := range decls {
		if to, ok := takers[fn.FullName()]; ok && to.skip != fn.Signature().Params().Len()-1 {
			t.Errorf("%s has %d parameters before its keys and values, not %d", to.name, fn.Signature().Params().Len()-1, to.skip)
		}
	}
}

func unexportedReceiver(fn *types.Func) bool {
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	t := recv.Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)

	return ok && !named.Obj().Exported()
}

// walks is the framework's reading of keys and values, that bad mirrors. A person has
// read it. log.With leaves it to log/slog.
var walks = map[string]string{
	"With": `func With(ctx context.Context, args ...any) context.Context {
	return values.WithLogged(ctx, slog.Group("", args...).Value.Group()...)
}`,
	"parseAttrs": `func parseAttrs(args []any) []attribute.KeyValue {
	attrs := make([]attribute.KeyValue, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch a := args[i].(type) {
		case attribute.KeyValue:
			attrs = append(attrs, a)
		case slog.Attr:
			attrs = append(attrs, toAttribute(a.Key, a.Value))
		case string:
			if i+1 == len(args) {
				attrs = append(attrs, attribute.String("!BADKEY", a))
				break
			}
			i++
			attrs = append(attrs, toAttribute(a, slog.AnyValue(args[i])))
		default:
			attrs = append(attrs, attribute.String("!BADKEY", fmt.Sprint(a)))
		}
	}

	return attrs
}`,
}

// TestWalksAreTheFrameworks holds walks to the framework's source.
func TestWalksAreTheFrameworks(t *testing.T) {
	for _, pkg := range framework.All(t) {
		if pkg.PkgPath != "go.laravel.com/log" && pkg.PkgPath != "go.laravel.com/tracing" {
			continue
		}
		for name, source := range framework.Sources(pkg) {
			if want, ok := walks[name]; ok && source != want {
				t.Errorf("%s of %s is now\n%s", name, pkg.PkgPath, source)
			}
		}
	}
}
