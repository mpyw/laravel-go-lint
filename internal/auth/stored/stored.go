// Package stored checks the passwords that a model stores as a form gave them.
package stored

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	modelPath = "go.laravel.com/model"
	webPath   = "go.laravel.com/web"
)

// decoders are the methods of web.Request that give the input. Those that take a pointer
// have the place of it.
var decoders = map[string]int{
	"Validate": -1, "ValidateIn": -1, "Bind": -1, "JSON": -1, "Query": -1,
	"ValidateInto": 0, "BindInto": 0, "JSONInto": 0, "ValidateIntoBag": 1,
}

// checked are the decoders that check the rules of the form, so that a required field holds
// something.
var checked = []string{"Validate", "ValidateIn", "Query", "ValidateInto", "ValidateIntoBag"}

// hashed matches the names of a field, and imported those of a form or a function, whose
// password may be a hash already.
var (
	hashed   = regexp.MustCompile(`(?i)hash|digest|encrypt`)
	imported = regexp.MustCompile(`(?i)hash|digest|encrypt|import|migrat`)
)

// Run reports each password that a function reads from a form and stores as it is.
func Run(pass *analysis.Pass, facts *credential.Facts) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for n := range in.PreorderSeq((*ast.FuncDecl)(nil)) {
		decl := n.(*ast.FuncDecl)
		if decl.Body != nil && !imported.MatchString(decl.Name.Name) {
			f := &function{pass: pass, facts: facts, body: decl.Body, forms: map[*types.Var]*source{}}
			f.check()
		}
	}
}

// A source is how a form gets the input: from which request, whether the framework checks its
// rules, the rules that the call gives in place of those of the form's method, and whether
// encoding/json/v2 decodes it, which calls the form's own methods.
type source struct {
	request    ast.Expr
	checks     bool
	fields     []ast.Expr
	unmarshals bool
}

// function is one function's body.
type function struct {
	pass  *analysis.Pass
	facts *credential.Facts
	body  *ast.BlockStmt
	// forms are the variables that hold input, and sources the expressions that give
	// them to the framework.
	forms   map[*types.Var]*source
	sources []ast.Expr
	// writes are the calls of model.Create and model.Save, and updates those of
	// model.Update.
	writes, updates []*ast.CallExpr
}

func (f *function) callee(call *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(f.pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil {
		return nil
	}

	return fn.Origin()
}

func (f *function) variable(e ast.Expr) *types.Var {
	if id, ok := ast.Unparen(e).(*ast.Ident); ok {
		v, _ := f.pass.TypesInfo.ObjectOf(id).(*types.Var)

		return v
	}

	return nil
}

// addressed gives the variable of x, or of &x.
func (f *function) addressed(e ast.Expr) *types.Var {
	if u, ok := ast.Unparen(e).(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}

	return f.variable(e)
}

// collect finds the forms and the writes.
func (f *function) collect() {
	ast.Inspect(f.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if len(n.Rhs) == 1 {
				if call, ok := ast.Unparen(n.Rhs[0]).(*ast.CallExpr); ok && f.decoder(call) == -1 {
					if v := f.variable(n.Lhs[0]); v != nil {
						f.read(v, call, nil)
						f.sources = append(f.sources, n.Lhs[0])
					}
				}
			}
		case *ast.CallExpr:
			if at := f.decoder(n); at >= 0 {
				if v := f.addressed(n.Args[at]); v != nil {
					f.read(v, n, n.Args[at+1:])
					// The rules of the call take the addresses of fields.
					f.sources = append(f.sources, n.Args...)
				}
			}
			if fn := f.callee(n); fn != nil && fn.Pkg().Path() == modelPath && len(n.Args) > 1 {
				switch fn.Name() {
				case "Create", "Save":
					f.writes = append(f.writes, n)
				case "Update":
					f.updates = append(f.updates, n)
				}
			}
		}

		return true
	})
}

// read notes that call reads the input into v. One that is read twice has no rules that are
// known to be checked.
func (f *function) read(v *types.Var, call *ast.CallExpr, fields []ast.Expr) {
	before := f.forms[v]
	fun := ast.Unparen(call.Fun)
	if instance, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(instance.X)
	}
	name := f.callee(call).Name()
	s := &source{checks: before == nil && slices.Contains(checked, name), fields: fields}
	s.unmarshals = strings.HasPrefix(name, "JSON") || before != nil && before.unmarshals
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		s.request = sel.X
	}
	f.forms[v] = s
}

// decoder gives the place of the pointer that call decodes input into, -1 when it returns
// the input, and -2 when it reads none.
func (f *function) decoder(call *ast.CallExpr) int {
	fn := f.callee(call)
	if fn == nil || fn.Pkg().Path() != webPath {
		return -2
	}
	recv := fn.Signature().Recv()
	if recv == nil || !typename.Is(recv.Type(), "*"+webPath+".Request") {
		return -2
	}
	at, ok := decoders[fn.Name()]
	if !ok || at >= len(call.Args) {
		return -2
	}

	return at
}

// A set is a value that a function gives a field of a model.
type set struct {
	at    token.Pos
	value ast.Expr
}

func (f *function) check() {
	f.collect()
	if len(f.forms) == 0 {
		return
	}
	reported := map[ast.Expr]bool{}
	for _, write := range f.writes {
		arg := ast.Unparen(write.Args[1])
		model, ok := f.pass.TypesInfo.TypeOf(arg).Underlying().(*types.Pointer)
		if !ok || !credential.Authenticatable(model.Elem()) || hooked(model.Elem()) {
			continue
		}
		field, ok := f.facts.Field(model.Elem(), credential.Password)
		if !ok {
			continue
		}
		s, ok := f.given(write, arg, field.Var())
		if !ok || reported[s.value] {
			continue
		}
		reported[s.value] = true
		f.report(write, model.Elem(), field.Var(), s.value)
	}
}

// hooked reports whether *t has a hook, which may hash before the write.
func hooked(t types.Type) bool {
	methods := types.NewMethodSet(types.NewPointer(t))

	return slices.ContainsFunc([]string{"Creating", "Updating"}, func(name string) bool {
		return methods.Lookup(nil, name) != nil
	})
}

// literal gives the value that e, a literal of a struct, gives the field.
func (f *function) literal(e ast.Expr, field *types.Var) (ast.Expr, bool) {
	e = ast.Unparen(e)
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = ast.Unparen(u.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	for _, element := range lit.Elts {
		if kv, ok := element.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && f.pass.TypesInfo.Uses[key] == field {
				return kv.Value, true
			}
		}
	}

	return nil, true
}

// given gives the set of the password that write stores, when it is certain to be the
// input that a form holds.
func (f *function) given(write *ast.CallExpr, arg ast.Expr, field *types.Var) (set, bool) {
	v := f.addressed(arg)
	if v == nil {
		value, _ := f.literal(arg, field)

		return set{value: value}, value != nil && f.input(value)
	}
	sets, replaced := f.sets(v, field)
	if len(sets) != 1 {
		return set{}, false
	}
	s := sets[0]
	if s.at > write.Pos() || !f.input(s.value) {
		return set{}, false
	}
	// A pointer to a variable of the function changes both.
	if slices.ContainsFunc(replaced, func(r replacement) bool { return f.alias(v, r.value) }) {
		return set{}, false
	}
	// The whole variable may be assigned before the password is set, but not after.
	if slices.ContainsFunc(replaced, func(r replacement) bool { return r.at > s.at }) {
		return set{}, false
	}

	return s, !f.escapes(v, write.Pos()) && !f.updated(v, write.Pos(), field)
}

// A replacement assigns a variable as a whole. Its value is nil when the assignment doesn't
// show it, and the call for a variable that takes one of its results.
type replacement struct {
	at    token.Pos
	value ast.Expr
}

// pointer reports whether v is a pointer, which another name may have too.
func pointer(v *types.Var) bool {
	_, ok := v.Type().Underlying().(*types.Pointer)

	return ok
}

// alias reports whether v points, once it has value, to what another name stands for. A
// call may give back a pointer that it is given, and a function literal one that it sees.
func (f *function) alias(v *types.Var, value ast.Expr) bool {
	if !pointer(v) || fresh(value) {
		return false
	}
	call, ok := ast.Unparen(value).(*ast.CallExpr)

	return !ok || f.callee(call) == nil && !f.pass.TypesInfo.Types[call.Fun].IsBuiltin() || slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
		return types.Identical(f.pass.TypesInfo.TypeOf(arg), v.Type())
	})
}

// fresh reports whether value is a pointer to a literal.
func fresh(value ast.Expr) bool {
	u, ok := ast.Unparen(value).(*ast.UnaryExpr)
	if !ok {
		return false
	}
	_, literal := ast.Unparen(u.X).(*ast.CompositeLit)

	return literal
}

// own reports whether no other name has the form v: it is no pointer, or each pointer that
// it gets is to a literal, from new, or what the framework reads. A parameter is a name for
// what the caller has.
func (f *function) own(v *types.Var) bool {
	if !pointer(v) {
		return true
	}
	_, replaced := f.sets(v, nil)

	return len(replaced) > 0 && !slices.ContainsFunc(replaced, func(r replacement) bool {
		call, ok := ast.Unparen(r.value).(*ast.CallExpr)

		return !fresh(r.value) && (!ok || !f.pass.TypesInfo.Types[call.Fun].IsBuiltin() && f.decoder(call) != -1)
	})
}

// sets gives each value that the function gives the field of v, and each place that
// assigns v as a whole.
func (f *function) sets(v *types.Var, field *types.Var) (sets []set, replaced []replacement) {
	assign := func(at token.Pos, lhs, rhs, whole ast.Expr) {
		if f.variable(lhs) == v {
			if rhs != nil {
				if value, ok := f.literal(rhs, field); ok {
					if value != nil {
						sets = append(sets, set{at, value})
					}
					// A later literal replaces what was set.
					replaced = append(replaced, replacement{at, rhs})

					return
				}
			}
			replaced = append(replaced, replacement{at, whole})

			return
		}
		target := ast.Unparen(lhs)
		if star, ok := target.(*ast.StarExpr); ok {
			target = ast.Unparen(star.X)
		}
		if sel, ok := target.(*ast.SelectorExpr); ok && f.variable(sel.X) == v && f.pass.TypesInfo.Uses[sel.Sel] == field {
			value := rhs
			if target != ast.Unparen(lhs) {
				value = nil
			}
			sets = append(sets, set{at, value})
		}
	}
	ast.Inspect(f.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				var rhs ast.Expr
				whole := n.Rhs[0]
				if len(n.Lhs) == len(n.Rhs) && (n.Tok == token.ASSIGN || n.Tok == token.DEFINE) {
					rhs, whole = n.Rhs[i], n.Rhs[i]
				}
				assign(n.Pos(), lhs, rhs, whole)
			}
		case *ast.RangeStmt:
			assign(n.Pos(), n.Key, nil, nil)
			assign(n.Pos(), n.Value, nil, nil)
		case *ast.ValueSpec:
			for i, name := range n.Names {
				switch len(n.Values) {
				case 0:
				case len(n.Names):
					assign(n.Pos(), name, n.Values[i], n.Values[i])
				default:
					assign(n.Pos(), name, nil, n.Values[0])
				}
			}
		case *ast.UnaryExpr:
			if sel, ok := ast.Unparen(n.X).(*ast.SelectorExpr); ok && n.Op == token.AND && f.variable(sel.X) == v && f.pass.TypesInfo.Uses[sel.Sel] == field {
				sets = append(sets, set{at: n.Pos()})
			}
		}

		return true
	})

	return sets, replaced
}

// uses calls use for each place where the function names v, with the nodes around it.
func (f *function) uses(v *types.Var, use func(id *ast.Ident, stack []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(f.body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]

			return true
		}
		if id, ok := n.(*ast.Ident); ok && f.pass.TypesInfo.Uses[id] == v {
			use(id, stack)
		}
		stack = append(stack, n)

		return true
	})
}

// leaves reports whether this use of v may let other code set its fields: its address is
// taken, the pointer that v is goes anywhere, or a method with a pointer receiver is called.
func (f *function) leaves(v *types.Var, id *ast.Ident, stack []ast.Node) bool {
	var parent ast.Node
	for i := len(stack) - 1; parent == nil; i-- {
		if _, ok := stack[i].(*ast.ParenExpr); !ok {
			parent = stack[i]
		}
	}
	switch parent := parent.(type) {
	case *ast.SelectorExpr:
		selection := f.pass.TypesInfo.Selections[parent]
		if selection == nil || selection.Kind() != types.MethodVal {
			return false
		}
		return credential.Pointed(selection.Obj().(*types.Func))
	case *ast.UnaryExpr:
		return parent.Op == token.AND
	case *ast.BinaryExpr:
		return false
	}

	return pointer(v)
}

// escapes reports whether v leaves the function before write, to anything but the writes. A
// pointer that is taken before the password is set may still hash it later.
func (f *function) escapes(v *types.Var, write token.Pos) bool {
	escaped := false
	f.uses(v, func(id *ast.Ident, stack []ast.Node) {
		if id.Pos() > write || f.written(stack) || target(id, stack) {
			return
		}
		escaped = escaped || f.leaves(v, id, stack)
	})

	return escaped
}

// target reports whether id, inside stack, is a variable that is assigned.
func target(id *ast.Ident, stack []ast.Node) bool {
	assign, ok := stack[len(stack)-1].(*ast.AssignStmt)

	return ok && slices.Contains(assign.Lhs, ast.Expr(id))
}

// written reports whether the nodes around a use are those of a write's argument.
func (f *function) written(stack []ast.Node) bool {
	for i := len(stack) - 1; ; i-- {
		switch n := stack[i].(type) {
		case *ast.ParenExpr, *ast.UnaryExpr:
		case *ast.CallExpr:
			return slices.Contains(f.writes, n)
		default:
			return false
		}
	}
}

// updated reports whether a model.Update follows the write that may replace the password of
// v: one of a model of its type, which another name of v may stand for.
func (f *function) updated(v *types.Var, write token.Pos, field *types.Var) bool {
	return slices.ContainsFunc(f.updates, func(call *ast.CallExpr) bool {
		return call.Pos() > write && types.Identical(modelOf(f.pass.TypesInfo.TypeOf(call.Args[1])), modelOf(v.Type())) &&
			!f.leavesOut(call.Args[2], modelOf(v.Type()), field)
	})
}

// leavesOut reports whether an update of values is certain to leave the column of field as it
// is: they are written out there, with constant keys that don't name it.
func (f *function) leavesOut(values ast.Expr, model types.Type, field *types.Var) bool {
	lit, ok := ast.Unparen(values).(*ast.CompositeLit)
	if !ok {
		return false
	}
	all, _ := schema.ColumnFields(model)
	columns := slices.DeleteFunc(all, func(c schema.ColumnField) bool { return c.Field.Origin() != field.Origin() })

	return len(columns) > 0 && !slices.ContainsFunc(lit.Elts, func(element ast.Expr) bool {
		key := f.pass.TypesInfo.Types[element.(*ast.KeyValueExpr).Key].Value

		return key == nil || slices.ContainsFunc(columns, func(c schema.ColumnField) bool {
			// The key of an embedded struct sets each column of it. A database may take a
			// column in any case.
			column, name := strings.ToLower(c.Column), strings.ToLower(constant.StringVal(key))

			return column == name || strings.HasPrefix(column, name+"_")
		})
	})
}

// modelOf gives what t points to, or t itself.
func modelOf(t types.Type) types.Type {
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		return pointer.Elem()
	}

	return t
}

// input reports whether value is a field of a form, which holds what the request sent.
func (f *function) input(value ast.Expr) bool {
	value = ast.Unparen(value)
	switch v := value.(type) {
	case *ast.StarExpr:
		value = ast.Unparen(v.X)
	case *ast.UnaryExpr:
		if v.Op == token.AND {
			value = ast.Unparen(v.X)
		}
	}
	sel, ok := value.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	form := f.variable(sel.X)
	selection := f.pass.TypesInfo.Selections[sel]
	if form == nil || f.forms[form] == nil || selection.Kind() != types.FieldVal || len(selection.Index()) != 1 {
		return false
	}

	return f.typed(form, selection.Obj().(*types.Var), sel)
}

// typed reports whether field of form holds a password as a person typed it: neither a name
// nor a rule says that it may be a hash, the form reads no JSON of its own, no other name has
// the form, nothing sets it, and the function does nothing else
// with it than to ask whether it is empty, but for the use at given.
func (f *function) typed(form *types.Var, field *types.Var, given ast.Expr) bool {
	t := form.Type()
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	fields := t.Underlying().(*types.Struct)
	tag := ""
	for i := range fields.NumFields() {
		if fields.Field(i) == field {
			tag = reflect.StructTag(fields.Tag(i)).Get("json")
		}
	}
	name := ""
	if named, ok := types.Unalias(t).(*types.Named); ok {
		name = named.Obj().Name()
	}
	rules := f.rules(form, t)
	if !f.own(form) || hashed.MatchString(field.Name()) || hashed.MatchString(tag) || imported.MatchString(name) ||
		rules.Unknown || slices.Contains(rules.Odd, field.Name()) || f.forms[form].unmarshals && unmarshals(t) {
		return false
	}
	typed := true
	f.uses(form, func(id *ast.Ident, stack []ast.Node) {
		if id.Pos() >= given.Pos() && id.End() <= given.End() || slices.ContainsFunc(f.sources, func(source ast.Expr) bool {
			return source.Pos() <= id.Pos() && id.End() <= source.End()
		}) {
			return
		}
		sel, ok := stack[len(stack)-1].(*ast.SelectorExpr)
		if !ok {
			// The whole form goes somewhere.
			typed = false

			return
		}
		selection := f.pass.TypesInfo.Selections[sel]
		if selection.Kind() != types.FieldVal || selection.Obj() == field {
			typed = typed && f.asksEmpty(sel, stack[:len(stack)-1])
		}
	})

	return typed
}

// unmarshals reports whether *t reads its own JSON, and so may hash as it does. Bind and
// Validate decode field by field, and call no such method of the form.
func unmarshals(t types.Type) bool {
	methods := types.NewMethodSet(types.NewPointer(t))

	return slices.ContainsFunc([]string{"UnmarshalJSON", "UnmarshalJSONFrom", "UnmarshalText"}, func(name string) bool {
		return methods.Lookup(nil, name) != nil
	})
}

// rules gives the rules of the form: those of the call that reads it, or of its method.
func (f *function) rules(form *types.Var, t types.Type) *credential.Rules {
	if fields := f.forms[form].fields; len(fields) > 0 {
		return credential.Given(f.pass.TypesInfo, fields, form)
	}

	return f.facts.Rules(t)
}

// required reports whether the framework refuses a request without the field.
func (f *function) required(form *types.Var, field string) bool {
	t := form.Type()
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}

	return f.forms[form].checks && slices.Contains(f.rules(form, t).Required, field)
}

// asksEmpty reports whether e, inside stack, is only compared with "" or nil.
func (f *function) asksEmpty(e ast.Expr, stack []ast.Node) bool {
	for i := len(stack) - 1; ; i-- {
		switch parent := stack[i].(type) {
		case *ast.ParenExpr:
			e = parent
		case *ast.StarExpr:
			e = parent
		case *ast.BinaryExpr:
			other := parent.X
			if other == e {
				other = parent.Y
			}
			value := f.pass.TypesInfo.Types[other]

			return (parent.Op == token.EQL || parent.Op == token.NEQ) && (value.IsNil() || value.Value != nil && value.Value.ExactString() == `""`)
		default:
			return false
		}
	}
}

// visible gives the name of the variable that e is, when it stands for the same one at pos.
func (f *function) visible(e ast.Expr, pos token.Pos) string {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return ""
	}
	if _, seen := f.pass.Pkg.Scope().Innermost(pos).LookupParent(id.Name, pos); seen != f.pass.TypesInfo.Uses[id] {
		return ""
	}

	return id.Name
}

// report names the field, and says how to hash the input. A password that may be missing has
// no hash: that of "" would let in whoever types nothing.
func (f *function) report(write *ast.CallExpr, model types.Type, field *types.Var, value ast.Expr) {
	input := ast.Unparen(value)
	if u, ok := input.(*ast.UnaryExpr); ok {
		input = ast.Unparen(u.X)
	}
	if star, ok := input.(*ast.StarExpr); ok {
		input = ast.Unparen(star.X)
	}
	sel := input.(*ast.SelectorExpr)
	fix := "hash a password that was sent with hash.Make, and leave the field alone when none was"
	if f.required(f.variable(sel.X), sel.Sel.Name) {
		text := types.ExprString(input)
		if _, ok := f.pass.TypesInfo.TypeOf(input).Underlying().(*types.Pointer); ok {
			text = "*" + text
		}
		fix = fmt.Sprintf("hash %s with hash.Make, and store what that returns", text)
		// The context of the write, or the request that the form is from.
		for _, e := range []ast.Expr{write.Args[0], f.forms[f.variable(sel.X)].request} {
			if ctx := f.visible(e, value.Pos()); ctx != "" {
				fix = fmt.Sprintf("store what hash.Make(%s, %s) returns", ctx, text)

				break
			}
		}
	}
	name := types.TypeString(model, (*types.Package).Name)
	f.pass.Reportf(value.Pos(), "%s.%s is stored as the request sent it, since nothing hashes a password on a write: %s", name, field.Name(), fix)
}
