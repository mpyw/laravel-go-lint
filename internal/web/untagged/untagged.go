// Package untagged reports the struct tags of a form that other libraries read and
// go.laravel.com doesn't: validate and binding, on a form that a call validates without
// rules, and form and query, on a field that input then fills by another name. The
// framework says nothing, so the form takes any value, or keeps its zero one.
//
// Input fills a field by the name of its json tag, or else by its own name
// (internal/dot/struct.go:17-36, web/bind.go:621-636), and of the tags of a form the
// framework reads json and transform alone. A call of web.Request.Validate checks the rules
// that it is given, or else those of the Rules methods (validation/structs.go). Line
// numbers are those of go.laravel.com v0.5.0.
package untagged

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/formvar"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// ruleTags are the tags of go-playground/validator and gin that say what a value must be,
// and nameTags those of gin, gorilla/schema, and others that say which input fills a field.
var (
	ruleTags = []string{"validate", "binding"}
	nameTags = []string{"form", "query"}
)

// readers are the packages that may read such a tag: validators and binders of other
// libraries, and reflect, with which a program reads any tag.
var readers = []string{
	"reflect",
	"github.com/go-playground/",
	"github.com/gin-gonic/gin",
	"github.com/labstack/echo",
	"github.com/gofiber/fiber",
	"github.com/gorilla/schema",
	"github.com/asaskevich/govalidator",
	"github.com/go-ozzo/ozzo-validation",
	"github.com/gookit/validate",
	"github.com/thedevsaddam/govalidator",
	"gopkg.in/go-playground/",
	"gopkg.in/validator",
}

// A read is a call that reads a form whose fields have such a tag.
type read struct {
	pass  *analysis.Pass
	call  *ast.CallExpr
	name  string
	form  types.Type
	given bool
}

// A key is a field and whether what is wrong with it is its rules or its name.
type key struct {
	field *types.Var
	rules bool
}

// Run reports each such tag once. It is silent when the program may read the tag itself:
// the package, or that of the form, imports a library that does, or the form goes anywhere
// but to its fields. A test says nothing of what a form is for.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	var vars *formvar.Vars
	reported := map[key]bool{}
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		call := n.(*ast.CallExpr)
		if !push {
			return true
		}
		name, place, t := formvar.Of(pass.TypesInfo, call)
		if t == nil || schema.HasTypeParam(t) || dispatch.InTest(pass, call.Pos()) {
			return true
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok || !tagged(st) || reads(pass.Pkg) || declaredWithReader(t) {
			return true
		}
		if vars == nil {
			read := formvar.New(pass)
			vars = &read
		}
		if !vars.Kept(stack) {
			return true
		}
		r := read{pass, call, name, t, place >= 0 && len(entry.Args(pass.TypesInfo, call)) > place+1}
		r.report(st, reported)

		return true
	})
}

// tagged reports whether a field of the form has one of the tags.
func tagged(st *types.Struct) bool {
	for i := range st.NumFields() {
		tag := reflect.StructTag(st.Tag(i))
		for _, key := range slices.Concat(ruleTags, nameTags) {
			if _, ok := tag.Lookup(key); ok {
				return true
			}
		}
	}

	return false
}

// reads reports whether pkg imports one of readers.
func reads(pkg *types.Package) bool {
	return slices.ContainsFunc(pkg.Imports(), func(p *types.Package) bool {
		return slices.ContainsFunc(readers, func(reader string) bool { return strings.HasPrefix(p.Path(), reader) })
	})
}

// declaredWithReader reports whether the package that declares t imports one of readers.
func declaredWithReader(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && reads(named.Obj().Pkg())
}

// validatesByRules reports whether the call checks the rules of the form's Rules methods,
// of which the form has none of its own: then each tag of rules was to be them.
func (r read) validatesByRules() bool {
	switch r.name {
	case "Validate", "ValidateInto", "ValidateIn", "ValidateIntoBag", "Query", "QueryInto":
		return !r.given && jobtype.Method(types.NewPointer(r.form), "Rules") == nil
	}

	return false
}

func (r read) report(st *types.Struct, reported map[key]bool) {
	rules := r.validatesByRules()
	for i := range st.NumFields() {
		field := st.Field(i)
		tag := reflect.StructTag(st.Tag(i))
		if !field.Exported() || field.Embedded() || tag.Get("json") == "-" {
			continue
		}
		if key := (key{field, true}); rules && !reported[key] {
			for _, name := range ruleTags {
				if asks(tag.Get(name)) {
					reported[key] = true
					r.unchecked(field, name)

					break
				}
			}
		}
		// A field with a name in its json tag is filled as that says.
		if named, _, _ := strings.Cut(tag.Get("json"), ","); named != "" {
			continue
		}
		if key := (key{field, false}); !reported[key] {
			for _, name := range nameTags {
				if value, _, _ := strings.Cut(tag.Get(name), ","); value != "" && value != "-" && value != field.Name() {
					reported[key] = true
					r.unfilled(st, field, name, value)

					break
				}
			}
		}
	}
}

// asks reports whether a tag of rules asks for anything: a list of the words that leave a
// field alone, or go into its items, doesn't.
func asks(tag string) bool {
	for word := range strings.SplitSeq(tag, ",") {
		switch strings.TrimSpace(word) {
		case "", "-", "omitempty", "omitnil", "omitzero", "optional", "dive":
		default:
			return true
		}
	}

	return false
}

// at gives where to report field, and its name there: the field, when this package declares
// it, or the call, where the name is that of the form's too.
func (r read) at(field *types.Var) (analysis.Range, string) {
	if field.Pkg() == r.pass.Pkg {
		return name{field}, field.Name()
	}
	if _, ok := types.Unalias(r.form).(*types.Named); ok {
		if form := schema.TypeWords("%s", r.form); form != "" {
			return r.call, form + "." + field.Name()
		}
	}

	return r.call, field.Name()
}

// unchecked reports a tag of rules on field.
func (r read) unchecked(field *types.Var, tag string) {
	at, label := r.at(field)
	words := "the " + tag + " tag of " + label + " checks nothing, since Request." + r.name + " reads no " + tag + " tag"
	into := r.name == "ValidateInto" || r.name == "ValidateIntoBag" || r.name == "QueryInto"
	named, ok := types.Unalias(r.form).(*types.Named)
	// A type that is declared in a function has no methods.
	local := ok && named.Obj().Parent() != named.Obj().Pkg().Scope()
	switch {
	case into && (local || !ok):
		words += ": give Request." + r.name + " a rule for " + field.Name()
	case local:
		words += ": declare " + named.Obj().Name() + " outside the function, and give it a Rules method with a rule for " + field.Name()
	case ok && hint.Editable(r.pass, named):
		words += ": give " + types.TypeString(named, (*types.Package).Name) + " a Rules method with a rule for " + field.Name()
	}
	r.pass.ReportRangef(at, "%s", words)
}

// unfilled reports a tag that gives field another name than input fills it by.
func (r read) unfilled(st *types.Struct, field *types.Var, tag, value string) {
	at, label := r.at(field)
	words := "input fills " + label + " from \"" + field.Name() + "\", not \"" + value + "\", since Request." + r.name + " reads no " + tag + " tag"
	if hint.Ours(r.pass, field.Pkg()) && nameable(st, field, value) {
		words += ": tag it json:\"" + value + "\""
	}
	r.pass.ReportRangef(at, "%s", words)
}

// nameable reports whether a json tag may give field the name value: no other field of the
// struct has it, and validation takes no name with a path's syntax.
func nameable(st *types.Struct, field *types.Var, value string) bool {
	if strings.ContainsAny(value, ".[]*\"\\") {
		return false
	}
	for i := range st.NumFields() {
		other := st.Field(i)
		named, _, _ := strings.Cut(reflect.StructTag(st.Tag(i)).Get("json"), ",")
		if named == "" {
			named = other.Name()
		}
		if other != field && named == value {
			return false
		}
	}

	return true
}

// A name is the range of an object's name where it is declared.
type name struct{ of types.Object }

func (n name) Pos() token.Pos { return n.of.Pos() }
func (n name) End() token.Pos { return n.of.Pos() + token.Pos(len(n.of.Name())) }
