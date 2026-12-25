// Package exposed checks the password hashes and remember tokens that a response sends.
package exposed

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
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/hint"
)

const (
	webPath        = "go.laravel.com/web"
	inertiaPath    = "go.laravel.com/inertia"
	modelPath      = "go.laravel.com/model"
	dbPath         = "go.laravel.com/db"
	paginationPath = "go.laravel.com/pagination"
)

// secrets are the methods of a user that give what no response may hold.
var secrets = []struct{ method, words string }{
	{credential.Password, "the password hash"},
	{credential.Token, "the remember token"},
}

// Run reports each value that a response sends with a user's secret in it.
func Run(pass *analysis.Pass, facts *credential.Facts) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	nodes := []ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil), (*ast.AssignStmt)(nil)}
	for c := range in.Root().Preorder(nodes...) {
		f := &sender{pass: pass, facts: facts}
		for outer := range c.Enclosing((*ast.FuncDecl)(nil)) {
			f.body = outer.Node().(*ast.FuncDecl).Body
		}
		switch n := c.Node().(type) {
		case *ast.CallExpr:
			f.call(n)
		case *ast.CompositeLit:
			if is(pass.TypesInfo.TypeOf(n), inertiaPath, "Props") {
				for _, element := range n.Elts {
					f.send("the page", element.(*ast.KeyValueExpr).Value)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				index, ok := ast.Unparen(lhs).(*ast.IndexExpr)
				if ok && len(n.Lhs) == len(n.Rhs) && is(pass.TypesInfo.TypeOf(index.X), inertiaPath, "Props") {
					f.send("the page", n.Rhs[i])
				}
			}
		}
	}
}

// is reports whether t is the type name of the package path.
func is(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == name && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path
}

// sender is a place that sends a value, and the body of the function around it.
type sender struct {
	pass  *analysis.Pass
	facts *credential.Facts
	body  *ast.BlockStmt
}

func (f *sender) callee(call *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(f.pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil {
		return nil
	}

	return fn.Origin()
}

func (f *sender) call(call *ast.CallExpr) {
	fn := f.callee(call)
	if fn == nil || fn.Signature().Recv() != nil {
		return
	}
	switch path, name := fn.Pkg().Path(), fn.Name(); {
	case path == webPath && (name == "JSON" || name == "Created") && len(call.Args) == 1:
		f.send("web."+name, call.Args[0])
	case path == inertiaPath && name == "Share" && len(call.Args) == 3:
		f.send("the page", call.Args[2])
	case path == inertiaPath && name == "RenderPage" && len(call.Args) == 1:
		f.send("the page", call.Args[0])
	}
}

// A leak is a field with a secret that JSON writes.
type leak struct {
	owner types.Type
	field *types.Var
	words string
}

// send reports the secrets that the value e holds, sent by what.
func (f *sender) send(what string, e ast.Expr) {
	found := f.value(e, map[types.Type]bool{})
	var reported []*types.Var
	for _, l := range found {
		if slices.Contains(reported, l.field) || f.cleared(e, l) {
			continue
		}
		reported = append(reported, l.field)
		owner := types.TypeString(l.owner, (*types.Package).Name)
		words := what + " sends " + l.words + " in " + owner + "." + l.field.Name() + `, since JSON keeps every exported field`
		if hint.Ours(f.pass, l.field.Pkg()) {
			words += `: tag it json:"-"`
		}
		f.pass.Report(analysis.Diagnostic{Pos: e.Pos(), Message: words})
	}
}

// value gives the secrets in the value of e: those of its type, and those of what a
// literal puts in a place of an interface type.
func (f *sender) value(e ast.Expr, seen map[types.Type]bool) []leak {
	e = ast.Unparen(e)
	inner := e
	if u, ok := inner.(*ast.UnaryExpr); ok && u.Op == token.AND {
		inner = ast.Unparen(u.X)
	}
	switch v := inner.(type) {
	case *ast.CallExpr:
		// A prop's wrapper holds the value that it was given.
		if fn := f.callee(v); fn != nil && fn.Pkg().Path() == inertiaPath && slices.Contains([]string{"Always", "Merge", "DeepMerge", "Once", "Live"}, fn.Name()) && fn.Signature().Recv() == nil {
			return f.value(v.Args[0], seen)
		}
	case *ast.CompositeLit:
		return f.literal(v, seen)
	}

	return f.walk(f.pass.TypesInfo.TypeOf(e), seen)
}

// literal gives the secrets of a literal, by what it sets: a field that it leaves out is
// empty.
func (f *sender) literal(lit *ast.CompositeLit, seen map[types.Type]bool) []leak {
	t := f.pass.TypesInfo.TypeOf(lit)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if marshals(t) {
		return nil
	}
	fields, _ := t.Underlying().(*types.Struct)
	set := map[*types.Var]bool{}
	var leaks []leak
	for i, element := range lit.Elts {
		value := element
		var field *types.Var
		if fields != nil && i < fields.NumFields() {
			field = fields.Field(i)
		}
		if kv, ok := element.(*ast.KeyValueExpr); ok {
			value = kv.Value
			if fields != nil {
				field, _ = f.pass.TypesInfo.Uses[kv.Key.(*ast.Ident)].(*types.Var)
			}
		}
		if fields != nil {
			set[field] = true
			// The secrets of an embedded user are those of the struct around it,
			// which has its methods.
			if !field.Exported() && !field.Embedded() || tagged(fields, field) || field.Embedded() && credential.Authenticatable(t) {
				continue
			}
		}
		leaks = append(leaks, f.value(value, seen)...)
	}
	if credential.Authenticatable(t) {
		for _, secret := range secrets {
			if field, ok := f.secret(t, secret.method); ok && set[field.Path[0]] {
				leaks = append(leaks, leak{t, field.Var(), secret.words})
			}
		}
	}

	return leaks
}

// tagged reports whether the tag of field drops it.
func tagged(fields *types.Struct, field *types.Var) bool {
	i := 0
	for fields.Field(i) != field {
		i++
	}

	return reflect.StructTag(fields.Tag(i)).Get("json") == "-"
}

// marshals reports whether t writes its own JSON.
func marshals(t types.Type) bool {
	if _, ok := t.Underlying().(*types.Pointer); !ok && !types.IsInterface(t) {
		t = types.NewPointer(t)
	}
	methods := types.NewMethodSet(t)

	return slices.ContainsFunc([]string{"MarshalJSON", "MarshalJSONTo", "MarshalText", "AppendText"}, func(name string) bool {
		return methods.Lookup(nil, name) != nil
	})
}

// walk gives the secrets that a value of t holds.
func (f *sender) walk(t types.Type, seen map[types.Type]bool) []leak {
	// A type is walked once, since each secret is reported once. That ends the walk of a
	// type that holds itself too.
	if seen[t] {
		return nil
	}
	seen[t] = true
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		return f.walk(pointer.Elem(), seen)
	}
	if named, ok := types.Unalias(t).(*types.Named); ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == paginationPath {
		var leaks []leak
		for arg := range named.TypeArgs().Types() {
			leaks = append(leaks, f.walk(arg, seen)...)
		}

		return leaks
	}
	if marshals(t) {
		return nil
	}
	switch under := types.Unalias(t).Underlying().(type) {
	case *types.Slice:
		return f.walk(under.Elem(), seen)
	case *types.Array:
		return f.walk(under.Elem(), seen)
	case *types.Map:
		return f.walk(under.Elem(), seen)
	case *types.Struct:
		return f.fields(t, under, seen)
	}

	return nil
}

func (f *sender) fields(t types.Type, fields *types.Struct, seen map[types.Type]bool) []leak {
	var leaks []leak
	if credential.Authenticatable(t) {
		for _, secret := range secrets {
			if field, ok := f.secret(t, secret.method); ok {
				leaks = append(leaks, leak{t, field.Var(), secret.words})
			}
		}
	}
	model := isModel(fields)
	for i := range fields.NumFields() {
		field := fields.Field(i)
		if !field.Exported() && !field.Embedded() || reflect.StructTag(fields.Tag(i)).Get("json") == "-" {
			continue
		}
		// A relationship of a model is empty until it is loaded.
		if model && !field.Embedded() {
			switch field.Type().Underlying().(type) {
			case *types.Pointer, *types.Slice, *types.Map:
				continue
			}
		}
		// The secrets of an embedded user are those of the struct around it, which
		// has its methods.
		if field.Embedded() && credential.Authenticatable(t) {
			continue
		}
		leaks = append(leaks, f.walk(field.Type(), seen)...)
	}

	return leaks
}

// isModel reports whether a struct is a model's: it embeds model.Model, or has an ID.
func isModel(fields *types.Struct) bool {
	for field := range fields.Fields() {
		if field.Name() == "ID" || field.Embedded() && is(field.Type(), modelPath, "Model") {
			return true
		}
	}

	return false
}

// secret gives the field of t that the method returns, when JSON writes it.
func (f *sender) secret(t types.Type, method string) (credential.Field, bool) {
	field, ok := f.facts.Field(t, method)
	if !ok || !field.Var().Exported() {
		return field, false
	}
	// An embedded field with a name of its own holds an object, and one that is
	// promoted gives way to a field of the same name above it.
	var names []string
	for i, v := range field.Path {
		name, _, _ := strings.Cut(reflect.StructTag(field.Tags[i]).Get("json"), ",")
		if reflect.StructTag(field.Tags[i]).Get("json") == "-" || !v.Exported() && !v.Embedded() {
			return field, false
		}
		if name == "" {
			name = v.Name()
		}
		names = append(names, name)
	}
	current := t
	for i := range field.Path[:len(field.Path)-1] {
		if pointer, ok := current.Underlying().(*types.Pointer); ok {
			current = pointer.Elem()
		}
		if shadowed(current.Underlying().(*types.Struct), names[len(names)-1]) {
			return field, false
		}
		current = field.Path[i].Type()
	}

	return field, true
}

// shadowed reports whether a field of fields that isn't embedded has the JSON name.
func shadowed(fields *types.Struct, name string) bool {
	for i := range fields.NumFields() {
		field := fields.Field(i)
		tag, _, _ := strings.Cut(reflect.StructTag(fields.Tag(i)).Get("json"), ",")
		if tag == "" {
			tag = field.Name()
		}
		if !field.Embedded() && field.Exported() && tag == name {
			return true
		}
	}

	return false
}

// cleared reports whether the function around e may empty the secret before it sends the
// value: it assigns the field, calls a method that does, selects the columns of a query,
// or gives the value to a function that can change it.
func (f *sender) cleared(e ast.Expr, l leak) bool {
	if f.body == nil {
		return false
	}
	root := f.root(e)
	isField := func(x ast.Expr) bool {
		x = ast.Unparen(x)
		if star, ok := x.(*ast.StarExpr); ok {
			x = ast.Unparen(star.X)
		}
		sel, ok := x.(*ast.SelectorExpr)

		return ok && f.pass.TypesInfo.Uses[sel.Sel] == l.field
	}
	cleared := false
	ast.Inspect(f.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			cleared = cleared || slices.ContainsFunc(n.Lhs, isField)
		case *ast.UnaryExpr:
			cleared = cleared || n.Op == token.AND && isField(n.X)
		case *ast.CallExpr:
			cleared = cleared || f.clears(n, l.field, root)
		}

		return !cleared
	})

	return cleared
}

// root gives the variable that e reads from, or nil.
func (f *sender) root(e ast.Expr) *types.Var {
	for {
		switch v := ast.Unparen(e).(type) {
		case *ast.UnaryExpr:
			e = v.X
		case *ast.SelectorExpr:
			e = v.X
		case *ast.IndexExpr:
			e = v.X
		case *ast.Ident:
			root, _ := f.pass.TypesInfo.Uses[v].(*types.Var)

			return root
		default:
			return nil
		}
	}
}

func (f *sender) clears(call *ast.CallExpr, field, root *types.Var) bool {
	fn := f.callee(call)
	if fn != nil {
		path := fn.Pkg().Path()
		if (path == modelPath || path == dbPath) && strings.HasPrefix(fn.Name(), "Select") {
			return true
		}
		if f.facts.SetsField(fn, field.Name()) && fn.Signature().Recv() != nil && field.Pkg() == fn.Pkg() {
			return true
		}
		if path == "go.laravel.com" || strings.HasPrefix(path, "go.laravel.com/") {
			return false
		}
	}
	if f.pass.TypesInfo.Types[call.Fun].IsBuiltin() || f.pass.TypesInfo.Types[call.Fun].IsType() {
		return false
	}

	return root != nil && slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
		x := ast.Unparen(arg)
		if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.AND {
			id, ok := ast.Unparen(u.X).(*ast.Ident)

			return ok && f.pass.TypesInfo.Uses[id] == root
		}
		id, ok := x.(*ast.Ident)
		if !ok || f.pass.TypesInfo.Uses[id] != root {
			return false
		}
		switch root.Type().Underlying().(type) {
		case *types.Pointer, *types.Slice, *types.Map:
			return true
		}

		return false
	})
}
