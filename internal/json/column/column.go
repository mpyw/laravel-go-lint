// Package column reports the values of a column that go.laravel.com/db can't write as
// JSON, or read back: those of a db.JSON or a crypt.Encrypted field, the values that a
// query looks for in a JSON document, and those that it writes into one. Line numbers
// are those of go.laravel.com v0.5.0.
package column

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
)

const (
	db    = "go.laravel.com/db"
	crypt = "go.laravel.com/crypt"
)

// contains are the methods that encode the value that they look for (db/json.go:235).
var contains = map[string]bool{
	"(*" + db + ".Query).WhereJSONContains":                     true,
	"(*" + db + ".Query).WhereJSONDoesntContain":                true,
	"(*go.laravel.com/model.Builder[T]).WhereJSONContains":      true,
	"(*go.laravel.com/model.Builder[T]).WhereJSONDoesntContain": true,
	db + ".NewJSON": true,
}

// Run reports each value of a column that JSON can't hold.
func Run(pass *analysis.Pass) {
	stored.Calls(pass, contains, func(_ *ast.CallExpr, name string, args []ast.Expr) {
		if name == db+".NewJSON" {
			stored.Given(pass, args[0], stored.Value{Act: "write of a db.JSON with %s"})
			return
		}
		stored.Given(pass, args[1], stored.Value{Act: "query for a JSON document with %s"})
	})
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.StructType)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.StructType:
			fields(pass, n)
		case *ast.CompositeLit:
			writes(pass, n)
		}
	})
}

// fields reports the fields of the type db.JSON[T] or crypt.Encrypted[T], or a pointer
// to one, whose T no value of can be written (db/json_column.go:39) or read back
// (:68). An Encrypted string is encrypted as it is (crypt/encrypted.go:49).
func fields(pass *analysis.Pass, s *ast.StructType) {
	for _, field := range s.Fields.List {
		// A field that isn't a column is neither written nor read.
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
		v := stored.Value{At: field.Type, Type: named.TypeArgs().At(0), Back: "the column can't be read back as %s"}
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
		stored.Report(pass, v)
	}
}

// writes reports the values that a db.Values gives a path into a JSON column, such as
// options->locale: only an update takes one, which encodes the value (db/json.go:437).
// An expression is written as it is.
func writes(pass *analysis.Pass, lit *ast.CompositeLit) {
	named, ok := types.Unalias(pass.TypesInfo.TypeOf(lit)).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != db || named.Obj().Name() != "Values" {
		return
	}
	for _, element := range lit.Elts {
		entry := element.(*ast.KeyValueExpr)
		key := pass.TypesInfo.Types[entry.Key].Value
		if key != nil && strings.Contains(constant.StringVal(key), "->") && !expression(pass.TypesInfo.TypeOf(entry.Value)) {
			stored.Given(pass, entry.Value, stored.Value{Act: "write of %s into a JSON column"})
		}
	}
}

// expression reports whether t is db.Expr, which is written as SQL.
func expression(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == db && named.Obj().Name() == "Expr"
}
