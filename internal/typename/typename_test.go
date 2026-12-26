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

// wholes are types in lines of identical ones. No two lines have a type in common.
const wholes = `package app

type (
	Text          = string
	Page[T any]   struct{ Items []T }
	Two[A, B any] struct{ A A; B B }
	Texts         = []Text
	TextPage      = *Page[Text]
	PageOf[T any] = Page[T]
)

func _[T any]() {
	var (
		_ string; _ Text
		_ byte; _ uint8
		_ rune; _ int32
		_ T
		_ []string; _ Texts; _ []Text
		_ *Page[string]; _ TextPage; _ *PageOf[Text]
		_ Page[string]; _ Page[Text]
		_ Page[[]string]; _ Page[Texts]
		_ Page[*Page[string]]; _ Page[TextPage]
		_ Two[string, int]; _ Two[Text, int]
		_ Two[int, string]; _ Two[int, Text]
		_ [2]string; _ [2]Text
		_ [3]string
		_ map[string]int; _ map[Text]int
		_ map[int]string; _ map[int]Text
		_ chan string; _ chan Text
		_ <-chan string; _ <-chan Text
		_ func(string) int; _ func(name Text) int
		_ func(int) string; _ func(int) Text
		_ func([]string); _ func(Texts)
		_ func(...string); _ func(...Text)
		_ struct{ A string }; _ struct{ A Text }
		_ struct{ A []string }; _ struct{ A Texts }
		_ struct{ B string }
		_ struct{ Page[string] }; _ struct{ Page[Text] }
		_ struct{ Page Page[string] }; _ struct{ Page Page[Text] }
		_ struct{ A string "a" }; _ struct{ A Text "a" }
		_ interface{ A(string) }; _ interface{ A(Text) }
		_ interface{ A(int) }
		_ any; _ interface{}
	)
}
`

func TestATypeHasOneWholeText(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "app.go", wholes, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := new(types.Config).Check("example.com/app", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	type at struct {
		line int
		typ  types.Type
	}
	var all []at
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			all = append(all, at{fset.Position(spec.Pos()).Line, info.TypeOf(spec.Type)})
		}

		return true
	})
	if len(all) < 50 {
		t.Fatalf("found %d types", len(all))
	}
	for _, a := range all {
		for _, b := range all {
			if types.Identical(a.typ, b.typ) != (a.line == b.line) {
				t.Fatalf("%s and %s are on the wrong lines", a.typ, b.typ)
			}
			if one, other := typename.Whole(a.typ), typename.Whole(b.typ); (one == other) != (a.line == b.line) {
				t.Errorf("%s is %s, and %s is %s", a.typ, one, b.typ, other)
			}
		}
	}
}

// texts are the functions that may print a type with the paths of its packages, and why its
// aliases do no harm there. None of them compares the text with a name.
var texts = map[string]string{
	"internal/ai/enum.node":     "marks a type that the walk is in, and a second name of it only makes one more round",
	"internal/ai/enum.fields":   "marks a type that the walk is in, and a second name of it only makes one more round",
	"internal/ai/enum.special":  "marks a type that the walk is in, and a second name of it only makes one more round",
	"internal/auth/origin.Name": "is of a struct without a name, which has one declaration",
	"internal/typename.Whole":   "is of a type parameter, which no alias is",
	"internal/model/schema.typ": "is of a type parameter, which no alias is",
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
