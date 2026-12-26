package typename_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// source declares a variable of each type, whose name in typename its comment gives.
const source = `package app

import "strings"

type (
	Reader    = strings.Reader
	Again     = Reader
	Pointer   = *Again
	Readers   = []Pointer
	Failure   = error
	Text      = string
	Anything  = any
	Page[T any] struct{ Items []T }
	PageOf[T any] = Page[T]
	Users     = Page[int]
	Reads     interface{ Read() }
)

var (
	_ strings.Reader      // strings.Reader
	_ Reader              // strings.Reader
	_ Again               // strings.Reader
	_ *strings.Reader     // *strings.Reader
	_ *Reader             // *strings.Reader
	_ *Again              // *strings.Reader
	_ Pointer             // *strings.Reader
	_ *Pointer            // **strings.Reader
	_ []Pointer           // []*strings.Reader
	_ Readers             // []*strings.Reader
	_ *Page[Reader]       // *example.com/app.Page
	_ *PageOf[int]        // *example.com/app.Page
	_ *Users              // *example.com/app.Page
	_ Reads               // example.com/app.Reads
	_ error               // error
	_ Failure             // error
	_ string              // string
	_ []Text              // []string
	_ any                 // any
	_ []Anything          // []any
	_ interface{ Read() } // ?
	_ map[string]int      // ?
	_ [2]Text             // ?
)
`

func TestATypeHasOneNameBehindEachAlias(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "app.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if _, err := config.Check("example.com/app", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	named := map[string]types.Type{}
	var specs []*ast.ValueSpec
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			specs = append(specs, spec)
			named[strings.TrimSpace(spec.Comment.Text())] = nil
		}

		return true
	})
	// Names that are nearly one of a type.
	for _, name := range []string{"", "*", "[]", ".", "Reader", "*Reader", "strings", "stringsReader", "strings.reader", "strings.", "trings.Reader", "xstrings.Reader", "strings/Reader", "stringz.Reader", "strings.x.Reader", "io.Reader", "app.Page", "example.com/app.Pages", "*error", "[]*[]string"} {
		named[name] = nil
	}
	for _, spec := range specs {
		typ, want := info.TypeOf(spec.Type), strings.TrimSpace(spec.Comment.Text())
		if got := typename.Of(typ); got != want {
			t.Errorf("Of(%s) = %q, want %q", types.ExprString(spec.Type), got, want)
		}
		for _, name := range slices.Sorted(maps.Keys(named)) {
			if got := typename.Is(typ, name); got != (name == want && name != "?") {
				t.Errorf("Is(%s, %q) = %v", types.ExprString(spec.Type), name, got)
			}
		}
	}
	if typename.Is(nil, "any") || typename.Of(nil) != "?" {
		t.Error("an expression without a type has a name")
	}
}

// texts are the functions that may print a type with the paths of its packages, and why its
// aliases do no harm there. None of them compares the text with a name.
var texts = map[string]string{
	"internal/ai/enum.node":       "marks a type that the walk is in, and a second name of it only makes one more round",
	"internal/ai/enum.fields":     "marks a type that the walk is in, and a second name of it only makes one more round",
	"internal/ai/enum.special":    "marks a type that the walk is in, and a second name of it only makes one more round",
	"internal/auth/origin.Name":   "is of a struct without a name, which has one declaration",
	"internal/event/listener.key": "is of what is left once each alias of an event is followed",
	"internal/model/schema.typ":   "is of a type parameter, which no alias is",
}

// TestNoTypeIsComparedAsText fails for each comparison of the text that go/types prints for a
// type, which another name of the type changes. typename.Is compares the type.
func TestNoTypeIsComparedAsText(t *testing.T) {
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo, Dir: "../.."}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 || len(pkgs) < 100 {
		t.Fatalf("found %d packages that build", len(pkgs))
	}
	left := maps.Clone(texts)
	for _, pkg := range pkgs {
		for _, decl := range declarations(pkg) {
			name := ""
			if fn, ok := decl.(*ast.FuncDecl); ok {
				_, path, _ := strings.Cut(pkg.PkgPath, "laravel-go-lint/")
				name = path + "." + fn.Name.Name
			}
			for _, at := range compared(pkg.TypesInfo, decl) {
				if _, ok := texts[name]; ok {
					delete(left, name)
					continue
				}
				pos := pkg.Fset.Position(at.Pos())
				t.Errorf("%s:%d: %s isn't the same for each name of a type: compare the type with typename.Is, or take typename.Of", filepath.Base(pos.Filename), pos.Line, types.ExprString(at))
			}
		}
	}
	for name := range left {
		t.Errorf("%s prints no type anymore: take it out of texts", name)
	}
}

func declarations(pkg *packages.Package) (all []ast.Decl) {
	for _, file := range pkg.Syntax {
		all = append(all, file.Decls...)
	}

	return all
}

// compared gives the calls in n that print a type with the paths of its packages, as only a
// comparison needs, and those that print it for a report and are compared all the same.
func compared(info *types.Info, n ast.Node) (all []*ast.CallExpr) {
	var stack []ast.Node
	ast.Inspect(n, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]

			return true
		}
		stack = append(stack, n)
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// String of a types.Type is a method of an interface, so it has no static callee.
		fn, ok := typeutil.Callee(info, call).(*types.Func)
		if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "go/types" {
			return true
		}
		switch {
		case fn.FullName() == "go/types.TypeString":
			if info.Types[call.Args[1]].IsNil() || asks(info, stack) {
				all = append(all, call)
			}
		case fn.Name() == "String" && isType(info.TypeOf(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)):
			all = append(all, call)
		}

		return true
	})

	return all
}

// isType reports whether t is types.Type, or a type that implements it.
func isType(t types.Type) bool {
	method, _, _ := types.LookupFieldOrMethod(t, true, nil, "Underlying")

	return method != nil
}

// asks reports whether the text of the call that ends stack is compared: with an operator, in
// a switch, or by a function of strings or slices.
func asks(info *types.Info, stack []ast.Node) bool {
	at := len(stack) - 2
	for ; at >= 0; at-- {
		if _, ok := stack[at].(*ast.ParenExpr); !ok {
			break
		}
	}
	switch up := stack[at].(type) {
	case *ast.BinaryExpr:
		return up.Op == token.EQL || up.Op == token.NEQ
	case *ast.SwitchStmt:
		return true
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(info, up)

		return fn != nil && fn.Pkg() != nil && (fn.Pkg().Path() == "strings" || fn.Pkg().Path() == "slices")
	}

	return false
}
