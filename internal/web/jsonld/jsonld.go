// Package jsonld reports the JSON-LD schemas of a head of go.laravel.com/head that the
// framework refuses each time that the page renders: one with an empty @type, and one with
// an empty value. Line numbers are those of go.laravel.com v0.5.0.
package jsonld

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// The words for a schema with an empty value are ours, since the framework names
// the first empty value by the order of its JSON keys, which other values of the
// literal may change. blankFormat is the framework's own (head/render.go:414).
const (
	blankFormat = "a %s schema has an empty @type"
	emptyFormat = "the page fails to render, since this %s leaves %s empty: set it"
)

// Check reports each schema written out in the head literal lit that head refuses
// each time that the page renders (jsonLD, head/render.go:411). A head adds its
// schemas to those of the layers under it, so nothing takes one away.
func Check(pass *analysis.Pass, lit *ast.CompositeLit) {
	for _, field := range lit.Elts {
		kv, ok := field.(*ast.KeyValueExpr)
		if !ok || kv.Key.(*ast.Ident).Name != "Schemas" {
			continue
		}
		list, ok := ast.Unparen(kv.Value).(*ast.CompositeLit)
		if !ok {
			continue
		}
		for _, element := range list.Elts {
			if keyed, ok := element.(*ast.KeyValueExpr); ok {
				element = keyed.Value
			}
			checkSchema(pass, element)
		}
	}
}

func checkSchema(pass *analysis.Pass, e ast.Expr) {
	t := pass.TypesInfo.TypeOf(e)
	value := ast.Unparen(e)
	if unary, ok := value.(*ast.UnaryExpr); ok {
		value = ast.Unparen(unary.X)
	}
	written, ok := value.(*ast.CompositeLit)
	if !ok {
		return
	}
	if blankType(pass, t) {
		if words := schema.TypeWords(blankFormat, t); words != "" {
			pass.ReportRangef(e, "%s", words)
		}

		return
	}
	of := pass.TypesInfo.TypeOf(written)
	st, ok := of.Underlying().(*types.Struct)
	if !ok || encodesItself(of) {
		return
	}
	for i := range st.NumFields() {
		f := st.Field(i)
		name, options, _ := strings.Cut(reflect.StructTag(st.Tag(i)).Get("json"), ",")
		if f.Embedded() || !f.Exported() || name == "-" && options == "" || !plainOptions(options) ||
			!emptyable(f.Type()) || !leftEmpty(pass.TypesInfo, written, st, i) {
			continue
		}
		words := schema.TypeWords(emptyFormat, of, f.Name())
		if words == "" {
			return
		}
		if hint.Ours(pass, f.Pkg()) {
			words += ", or tag it json:\"" + name + ",omitzero\""
		}
		pass.ReportRangef(e, "%s", words)

		return
	}
}

// plainOptions reports whether the options of a json tag leave a field's empty
// value in the JSON.
func plainOptions(options string) bool {
	return !slices.ContainsFunc(strings.Split(options, ","), func(o string) bool {
		return o != "" && o != "string" && !strings.HasPrefix(o, "case:")
	})
}

// emptyable reports whether the zero value of t encodes as a value that head
// refuses: "", null, [], or {}.
func emptyable(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsString != 0 && !encodesItself(t)
	case *types.Slice, *types.Map:
		return !encodesItself(t)
	case *types.Pointer, *types.Interface:
		return true
	}

	return false
}

// encodesItself reports whether t, or a pointer to it, has a method that writes
// its JSON.
func encodesItself(t types.Type) bool {
	methods := types.NewMethodSet(types.NewPointer(t))

	return slices.ContainsFunc([]string{"MarshalJSON", "MarshalJSONTo", "MarshalText", "AppendText"}, func(name string) bool {
		return methods.Lookup(nil, name) != nil
	})
}

// leftEmpty reports whether the literal lit of the struct st gives its field at i
// no value, "", or nil.
func leftEmpty(info *types.Info, lit *ast.CompositeLit, st *types.Struct, i int) bool {
	for at, element := range lit.Elts {
		keyed, ok := element.(*ast.KeyValueExpr)
		switch {
		case ok && keyed.Key.(*ast.Ident).Name != st.Field(i).Name():
			continue
		case ok:
			element = keyed.Value
		case at != i:
			continue
		}
		given := info.Types[element]

		// An interface keeps the type of a constant, which may write its own JSON.
		return given.IsNil() || given.Value != nil && !encodesItself(given.Type) && given.Value.Kind() == constant.String && constant.StringVal(given.Value) == ""
	}

	return true
}

// blankType reports whether the SchemaType method that a value of type t has is
// declared in this package to return a blank constant alone.
func blankType(pass *analysis.Pass, t types.Type) bool {
	method, _, _ := types.LookupFieldOrMethod(t, false, pass.Pkg, "SchemaType")
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			decl, ok := decl.(*ast.FuncDecl)
			if !ok || pass.TypesInfo.Defs[decl.Name] != method || decl.Body == nil || len(decl.Body.List) != 1 {
				continue
			}
			result, ok := decl.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(result.Results) != 1 {
				continue
			}
			value := pass.TypesInfo.Types[result.Results[0]].Value

			return value != nil && strings.TrimSpace(constant.StringVal(value)) == ""
		}
	}

	return false
}
