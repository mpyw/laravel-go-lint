package capability

import (
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// source gives the package ai, and its functions by name, with a method as Type.Method.
func source(t *testing.T) (*types.Info, map[string]*ast.FuncDecl) {
	t.Helper()
	all := framework.All(t)
	at := slices.IndexFunc(all, func(p *packages.Package) bool { return p.PkgPath == pkg })
	if at < 0 {
		t.Fatal("the framework has no package ai")
	}
	decls := map[string]*ast.FuncDecl{}
	for fn, fd := range framework.Declared(all[at : at+1]) {
		name := fn.Name()
		if recv := fn.Signature().Recv(); recv != nil {
			of := recv.Type()
			if p, ok := of.(*types.Pointer); ok {
				of = p.Elem()
			}
			if named, ok := of.(*types.Named); ok {
				name = named.Obj().Name() + "." + name
			}
		}
		decls[name] = fd
	}

	return all[at].TypesInfo, decls
}

// text is a constant string of the source, or "".
func text(info *types.Info, e ast.Expr) string {
	if v := info.Types[e].Value; v != nil && v.Kind() == constant.String {
		return constant.StringVal(v)
	}

	return ""
}

// capabilities gives the interface that each resolver of the registry asks a provider for,
// by the words of the capability, and the words by the resolver.
func capabilities(info *types.Info, decls map[string]*ast.FuncDecl) (map[string]*types.Interface, map[string]string) {
	asked, resolvers := map[string]*types.Interface{}, map[string]string{}
	for name, fd := range decls {
		if !strings.HasPrefix(name, "Registry.resolve") {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			index, ok := c.Fun.(*ast.IndexExpr)
			if !ok {
				return true
			}
			for _, arg := range c.Args {
				if words := text(info, arg); words != "" {
					asked[words] = info.TypeOf(index.Index).Underlying().(*types.Interface)
					resolvers[strings.TrimPrefix(name, "Registry.")] = words
				}
			}

			return true
		})
	}

	return asked, resolvers
}

// made gives the type of provider that the registry makes for each kind of target.
func made(info *types.Info, decls map[string]*ast.FuncDecl) map[string]types.Type {
	out := map[string]types.Type{}
	for _, name := range []string{"Registry.instantiateServiceTarget", "Registry.runtimeTextProvider"} {
		ast.Inspect(decls[name].Body, func(n ast.Node) bool {
			clause, ok := n.(*ast.CaseClause)
			if !ok {
				return true
			}
			last, ok := clause.Body[len(clause.Body)-1].(*ast.ReturnStmt)
			if !ok {
				return true
			}
			if c, ok := last.Results[0].(*ast.CallExpr); ok && len(clause.List) == 1 {
				out[types.ExprString(clause.List[0])] = info.TypeOf(c)
			}

			return true
		})
	}

	return out
}

// TestProvidersAreTheFrameworks holds providers to the framework's source: each function
// that gives a target of one provider is there, with the name of the target and with every
// capability whose interface the provider has, by an embedded type too.
func TestProvidersAreTheFrameworks(t *testing.T) {
	info, decls := source(t)
	asked, _ := capabilities(info, decls)
	if len(asked) != 5 {
		t.Fatalf("the framework asks for %d capabilities", len(asked))
	}
	kinds := made(info, decls)
	got := map[string]provider{}
	for name, fd := range decls {
		if !ast.IsExported(name) || fd.Recv != nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || types.ExprString(lit.Type) != "ProviderTarget" {
				return true
			}
			fields := map[string]ast.Expr{}
			for _, elt := range lit.Elts {
				kv := elt.(*ast.KeyValueExpr)
				fields[types.ExprString(kv.Key)] = kv.Value
			}
			if fields["kind"] == nil || kinds[types.ExprString(fields["kind"])] == nil {
				return true
			}
			p := provider{name: text(info, fields["name"])}
			for _, words := range []string{embeddings, classification, images, audio, transcription} {
				if types.Implements(kinds[types.ExprString(fields["kind"])], asked[words]) {
					p.can = append(p.can, words)
				}
			}
			got[name] = p

			return true
		})
	}
	// An option changes its name (ai/provider.go:684).
	if _, ok := got["OpenAICompatible"]; !ok {
		t.Error("the framework has no OpenAICompatible")
	}
	delete(got, "OpenAICompatible")
	want := map[string]provider{}
	for name, p := range providers {
		p.can = slices.DeleteFunc([]string{embeddings, classification, images, audio, transcription}, func(words string) bool { return !slices.Contains(p.can, words) })
		if len(p.can) == 0 {
			p.can = nil
		}
		want[name] = p
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the framework has the providers\n%v\nbut providers holds\n%v", got, want)
	}
}

// TestRunsAreTheFrameworks holds asks and runs to the framework's source: each exported
// method of a type of ai that looks a provider up, itself or through others, is in runs, and
// its type in asks with the capability. A function that the caller gives a text or a tool
// has no provider that a chain can show.
func TestRunsAreTheFrameworks(t *testing.T) {
	info, decls := source(t)
	_, resolvers := capabilities(info, decls)
	byFunc := map[types.Object]string{}
	for name, fd := range decls {
		byFunc[info.Defs[fd.Name]] = name
	}
	var words func(name string, seen map[string]bool) string
	words = func(name string, seen map[string]bool) string {
		if found := resolvers[strings.TrimPrefix(name, "Registry.")]; found != "" {
			return found
		}
		if seen[name] || decls[name].Body == nil {
			return ""
		}
		seen[name] = true
		found := ""
		ast.Inspect(decls[name].Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && found == "" {
				if callee := typeutil.StaticCallee(info, c); callee != nil && byFunc[callee.Origin()] != "" {
					found = words(byFunc[callee.Origin()], seen)
				}
			}

			return true
		})

		return found
	}
	got, methods := map[string]string{}, map[string]bool{}
	for name := range decls {
		of, method, ok := strings.Cut(name, ".")
		if !ok || !strings.HasPrefix(of, "Pending") || of == "Pending" || !ast.IsExported(method) {
			continue
		}
		if found := words(name, map[string]bool{}); found != "" {
			got[of] = found
			methods[method] = true
		}
	}
	if !maps.Equal(got, asks) {
		t.Errorf("the framework asks for\n%v\nbut asks holds\n%v", got, asks)
	}
	if have := slices.Sorted(maps.Keys(methods)); !slices.Equal(have, runs) {
		t.Errorf("the framework looks a provider up in %v, but runs holds %v", have, runs)
	}
}

// TestWordsAreTheFrameworks holds the words to the framework's source.
func TestWordsAreTheFrameworks(t *testing.T) {
	info, decls := source(t)
	var got []string
	ast.Inspect(decls["expandServiceTargets"].Body, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			got = append(got, text(info, e))
		}

		return true
	})
	for _, want := range []string{lacksFormat, failoverFormat} {
		if !slices.Contains(got, "ai: "+want) {
			t.Errorf("the framework doesn't say %q", want)
		}
	}
}
