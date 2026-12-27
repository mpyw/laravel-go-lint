// Package column reports the values of a column that go.laravel.com/db can't write as
// JSON: those of a db.JSON or a crypt.Encrypted field, the values that a
// query looks for in a JSON document, and those that it writes into one. Line numbers
// are those of go.laravel.com v0.7.0.
package column

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const (
	db    = "go.laravel.com/db"
	crypt = "go.laravel.com/crypt"
	model = "go.laravel.com/model"
)

// contains are the methods that encode the value that they look for (db/json.go:296).
var contains = map[string]bool{
	"(*" + db + ".Query).WhereJSONContains":              true,
	"(*" + db + ".Query).WhereJSONDoesntContain":         true,
	"(*" + model + ".Builder[T]).WhereJSONContains":      true,
	"(*" + model + ".Builder[T]).WhereJSONDoesntContain": true,
	db + ".NewJSON": true,
}

// updates are the functions that update a row with the values of their last argument, and
// encode the value of a path into a JSON column (db/json.go:540). The values that another
// function takes may be those of a lookup, which compares what the path holds:
// laraveltest's AssertDatabaseHas, and the attributes of UpdateOrInsert.
var updates = map[string]bool{
	"(*" + db + ".Query).Update":              true,
	"(*" + db + ".Query).UpdateFrom":          true,
	"(*" + db + ".Query).UpdateReturning":     true,
	"(*" + db + ".Query).UpdateReturningInto": true,
	"(*" + model + ".Builder[T]).Update":      true,
	"(*" + model + ".Builder[T]).UpdateFrom":  true,
	model + ".Update":                         true,
}

// Run reports each value of a column that JSON can't hold.
func Run(pass *analysis.Pass) {
	stored.Calls(pass, contains, func(_ *ast.CallExpr, name string, args []ast.Expr) {
		if name == db+".NewJSON" {
			// The value may be what a test wants to read.
			if decode.Alone(pass.TypesInfo.TypeOf(args[0])) {
				return
			}
			stored.Given(pass, args[0], stored.Value{Act: "write of a db.JSON with %s"})
			return
		}
		stored.Given(pass, args[1], stored.Value{Act: "query for a JSON document with %s"})
	})
	stored.Calls(pass, updates, func(_ *ast.CallExpr, name string, args []ast.Expr) {
		// The hook may change the values.
		if name == model+".Update" && jobtype.Method(pass.TypesInfo.TypeOf(args[1]), "Updating") != nil {
			return
		}
		if lit, ok := ast.Unparen(args[len(args)-1]).(*ast.CompositeLit); ok {
			writes(pass, lit)
		}
	})
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.TypeSpec)(nil)}, func(n ast.Node) {
		// A struct without a name of its own, as that of an alias, may only hold a
		// value for the code around it, and never be a row.
		spec := n.(*ast.TypeSpec)
		if s, ok := ast.Unparen(spec.Type).(*ast.StructType); ok && !spec.Assign.IsValid() {
			fields(pass, s)
		}
	})
}

// fields reports the fields of a declared struct that have the type db.JSON[T] or
// crypt.Encrypted[T], or a pointer to one, whose T no value of can be written
// (db/json_column.go:46). An Encrypted string is encrypted as it is
// (crypt/encrypted.go:51). A type that is written as text, and that nothing decodes, has no
// report: the program may only read the column, which another one fills with numbers. So has
// one that decodes itself, and can't be encoded.
func fields(pass *analysis.Pass, s *ast.StructType) {
	for _, field := range s.Fields.List {
		// A field that isn't a column is neither written nor read (db/scan.go:86, :105).
		if hidden(field) {
			continue
		}
		if field.Tag != nil {
			if tag, err := strconv.Unquote(field.Tag.Value); err == nil && reflect.StructTag(tag).Get("db") == "-" {
				continue
			}
		}
		t := pass.TypesInfo.TypeOf(field.Type)
		if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
			t = pointer.Elem()
		}
		named, ok := types.Unalias(t).(*types.Named)
		if !ok || named.TypeArgs().Len() != 1 || named.Obj().Pkg() == nil {
			continue
		}
		v := stored.Value{At: field.Type, Type: named.TypeArgs().At(0)}
		v.As = v.Type
		switch named.Obj().Pkg().Path() + "." + named.Obj().Name() {
		case db + ".JSON":
			v.Act = "write of a db.JSON column of %s"
		case crypt + ".Encrypted":
			if basic, ok := v.Type.Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
				continue
			}
			v.Act = "write of a crypt.Encrypted column of %s"
		default:
			continue
		}
		if !decode.Alone(v.Type) {
			stored.Report(pass, v)
		}
	}
}

// hidden reports whether no name of the field is exported. An embedded field has that of
// its type.
func hidden(field *ast.Field) bool {
	if len(field.Names) > 0 {
		return !slices.ContainsFunc(field.Names, (*ast.Ident).IsExported)
	}
	name := field.Type
	for {
		switch e := ast.Unparen(name).(type) {
		case *ast.StarExpr:
			name = e.X
		case *ast.IndexExpr:
			name = e.X
		case *ast.Ident:
			return !e.IsExported()
		default:
			// The type of another package is exported.
			return false
		}
	}
}

// writes reports the values that the db.Values of an update gives a path into a JSON
// column, such as options->locale. An expression is written as it is, and an optional
// value may be left out.
func writes(pass *analysis.Pass, lit *ast.CompositeLit) {
	for _, element := range lit.Elts {
		entry := element.(*ast.KeyValueExpr)
		key := pass.TypesInfo.Types[entry.Key].Value
		if key != nil && strings.Contains(constant.StringVal(key), "->") && !expression(pass.TypesInfo.TypeOf(entry.Value)) && jobtype.Method(pass.TypesInfo.TypeOf(entry.Value), "OptionalValue") == nil {
			stored.Given(pass, entry.Value, stored.Value{Act: "write of %s into a JSON column"})
		}
	}
}

// expression reports whether t is db.Expr, which is written as SQL.
func expression(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == db && named.Obj().Name() == "Expr"
}
