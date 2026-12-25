// Package credential finds, across packages, the fields that a user's AuthPassword and
// AuthRememberToken methods return, and the fields that a method with a pointer receiver
// may set.
package credential

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// The methods of auth.Authenticatable that return a secret.
const (
	Password = "AuthPassword"
	Token    = "AuthRememberToken"
)

// Returns is the fact of a method AuthPassword or AuthRememberToken that only returns a
// field of its receiver.
type Returns struct{ Field string }

// AFact marks Returns as a fact.
func (*Returns) AFact() {}

// Sets is the fact of a method with a pointer receiver that may set fields of it.
type Sets struct {
	Fields []string
	// All is set for a method that may set any field, such as one that gives its
	// receiver to another function.
	All bool
}

// AFact marks Sets as a fact.
func (*Sets) AFact() {}

// Facts are what the package and its imports say of their methods.
type Facts struct {
	returns map[*types.Func]string
	sets    map[*types.Func]*Sets
}

// Analyzer finds the facts.
var Analyzer = &analysis.Analyzer{
	Name:       "credential",
	Doc:        "find the fields that AuthPassword and AuthRememberToken return, and those that pointer methods set",
	FactTypes:  []analysis.Fact{(*Returns)(nil), (*Sets)(nil)},
	ResultType: reflect.TypeFor[*Facts](),
	Run:        run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || method.Body == nil || len(method.Recv.List[0].Names) == 0 {
				continue
			}
			fn := pass.TypesInfo.Defs[method.Name].(*types.Func)
			recv := pass.TypesInfo.Defs[method.Recv.List[0].Names[0]].(*types.Var)
			_, pointer := recv.Type().(*types.Pointer)
			if name := fn.Name(); !pointer && (name == Password || name == Token) {
				if field := returned(pass.TypesInfo, method.Body, recv); field != "" {
					pass.ExportObjectFact(fn, &Returns{field})
				}
			}
			if pointer {
				if fact := set(pass.TypesInfo, method, recv); fact.All || len(fact.Fields) > 0 {
					pass.ExportObjectFact(fn, fact)
				}
			}
		}
	}
	facts := &Facts{map[*types.Func]string{}, map[*types.Func]*Sets{}}
	for _, f := range pass.AllObjectFacts() {
		switch fact := f.Fact.(type) {
		case *Returns:
			facts.returns[f.Object.(*types.Func)] = fact.Field
		case *Sets:
			facts.sets[f.Object.(*types.Func)] = fact
		}
	}

	return facts, nil
}

// returned gives the field of recv that body returns, when it does nothing else: return
// u.F, or return *u.F beside a return of "" for a nil u.F.
func returned(info *types.Info, body *ast.BlockStmt, recv *types.Var) string {
	field := func(e ast.Expr) string {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok {
			return ""
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok || info.Uses[id] != recv || info.Selections[sel].Kind() != types.FieldVal {
			return ""
		}

		return sel.Sel.Name
	}
	result := func(s ast.Stmt) ast.Expr {
		if r, ok := s.(*ast.ReturnStmt); ok && len(r.Results) == 1 {
			return r.Results[0]
		}

		return nil
	}
	empty := func(e ast.Expr) bool {
		value := info.Types[e].Value

		return value != nil && value.ExactString() == `""`
	}
	pointed := func(e ast.Expr) string {
		if star, ok := ast.Unparen(e).(*ast.StarExpr); ok {
			return field(star.X)
		}

		return ""
	}
	// guard reads `if u.F != nil { return *u.F }` and `if u.F == nil { return "" }`.
	guard := func(s ast.Stmt) (string, token.Token, ast.Expr) {
		cond, ok := s.(*ast.IfStmt)
		if !ok || cond.Init != nil || cond.Else != nil || len(cond.Body.List) != 1 {
			return "", 0, nil
		}
		test, ok := ast.Unparen(cond.Cond).(*ast.BinaryExpr)
		if !ok || !info.Types[test.Y].IsNil() {
			return "", 0, nil
		}

		return field(test.X), test.Op, result(cond.Body.List[0])
	}
	switch len(body.List) {
	case 1:
		if e := result(body.List[0]); e != nil {
			return field(e)
		}
	case 2:
		name, op, inside := guard(body.List[0])
		after := result(body.List[1])
		if name == "" || inside == nil || after == nil {
			return ""
		}
		if op == token.EQL && empty(inside) && pointed(after) == name {
			return name
		}
		if op == token.NEQ && empty(after) && pointed(inside) == name {
			return name
		}
	}

	return ""
}

// set gives what a method with a pointer receiver may set. A Rules method gives its
// receiver to validation.For, and takes the address of a field to give it rules, which
// sets nothing.
func set(info *types.Info, method *ast.FuncDecl, recv *types.Var) *Sets {
	fact := &Sets{}
	rules := method.Name.Name == "Rules"
	isRecv := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)

		return ok && info.Uses[id] == recv
	}
	// bases are the uses of recv that only name a field or a method of it.
	bases := map[ast.Expr]bool{}
	written := func(e ast.Expr) {
		e = ast.Unparen(e)
		if star, ok := e.(*ast.StarExpr); ok {
			e = ast.Unparen(star.X)
		}
		if sel, ok := e.(*ast.SelectorExpr); ok && isRecv(sel.X) && !slices.Contains(fact.Fields, sel.Sel.Name) {
			fact.Fields = append(fact.Fields, sel.Sel.Name)
		}
	}
	ast.Inspect(method.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if star, ok := ast.Unparen(lhs).(*ast.StarExpr); ok && isRecv(star.X) {
					fact.All = true
				}
				written(lhs)
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				for _, e := range []ast.Expr{n.Key, n.Value} {
					if e != nil {
						written(e)
					}
				}
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND && !rules {
				written(n.X)
			}
		case *ast.SelectorExpr:
			if isRecv(n.X) {
				bases[ast.Unparen(n.X)] = true
			}
		case *ast.Ident:
			if info.Uses[n] == recv && !bases[n] && !rules {
				fact.All = true
			}
		}

		return true
	})

	return fact
}

// Authenticatable reports whether t has the methods of auth.Authenticatable, with value
// receivers, as the type that auth logs in has.
func Authenticatable(t types.Type) bool {
	methods := types.NewMethodSet(t)
	for _, name := range []string{"AuthIdentifier", Password, Token} {
		method := methods.Lookup(nil, name)
		if method == nil {
			return false
		}
		signature, ok := method.Type().(*types.Signature)
		if !ok || signature.Params().Len() != 0 || signature.Results().Len() != 1 || !types.Identical(signature.Results().At(0).Type(), types.Typ[types.String]) {
			return false
		}
	}

	return true
}

// A Field is a field of a struct, with the embedded fields that reach it.
type Field struct {
	// Path are the embedded fields, from the struct, and then the field.
	Path []*types.Var
	// Tags are the tag of each field of Path.
	Tags []string
}

// Var is the field itself.
func (f Field) Var() *types.Var { return f.Path[len(f.Path)-1] }

// Field gives the field that the method name of t, which t has, returns, when a fact says
// which.
func (f *Facts) Field(t types.Type, name string) (Field, bool) {
	method := types.NewMethodSet(t).Lookup(nil, name)
	fn := method.Obj().(*types.Func).Origin()
	field, ok := f.returns[fn]
	if !ok {
		return Field{}, false
	}
	// The embedded fields that reach the method, and then the field from the type
	// that declares it.
	path := method.Index()[:len(method.Index())-1]
	recv := fn.Signature().Recv().Type()
	_, index, _ := types.LookupFieldOrMethod(recv, true, fn.Pkg(), field)
	var found Field
	current := t
	for _, i := range slices.Concat(path, index) {
		if pointer, ok := current.Underlying().(*types.Pointer); ok {
			current = pointer.Elem()
		}
		fields := current.Underlying().(*types.Struct)
		found.Path = append(found.Path, fields.Field(i))
		found.Tags = append(found.Tags, fields.Tag(i))
		current = fields.Field(i).Type()
	}

	return found, len(found.Path) > 0
}

// MaySet reports whether a method of *t with a pointer receiver may set the field name.
func (f *Facts) MaySet(t types.Type, name string) bool {
	methods := types.NewMethodSet(types.NewPointer(t))
	for method := range methods.Methods() {
		fn := method.Obj().(*types.Func).Origin()
		if f.SetsField(fn, name) {
			return true
		}
	}

	return false
}

// SetsField reports whether the method fn may set the field name of its receiver.
func (f *Facts) SetsField(fn *types.Func, name string) bool {
	fact := f.sets[fn]

	return fact != nil && (fact.All || slices.Contains(fact.Fields, name))
}
