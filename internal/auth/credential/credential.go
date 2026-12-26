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

	"github.com/mpyw/laravel-go-lint/internal/program"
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

// Rules is the fact of a Rules method, and of the rules that a call is given.
type Rules struct {
	// Required are the fields that must hold something, and Odd those with a rule that
	// may be of a hash, such as one of a length or a pattern.
	Required, Odd []string
	// Unknown is set when the rules of a field may be missing here.
	Unknown bool
}

// AFact marks Rules as a fact.
func (*Rules) AFact() {}

// Facts are what the package and its imports say of their methods.
type Facts struct {
	returns map[*types.Func]string
	sets    map[*types.Func]*Sets
	rules   map[*types.Func]*Rules
}

// Analyzer finds the facts.
var Analyzer = &analysis.Analyzer{
	Name:       "credential",
	Doc:        "find the fields that AuthPassword and AuthRememberToken return, those that pointer methods set, and those that Rules methods require",
	FactTypes:  []analysis.Fact{(*Returns)(nil), (*Sets)(nil), (*Rules)(nil)},
	ResultType: reflect.TypeFor[*Facts](),
	Run:        run,
}

func run(pass *analysis.Pass) (any, error) {
	known := secretive(pass)
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || method.Body == nil {
				continue
			}
			fn := pass.TypesInfo.Defs[method.Name].(*types.Func)
			if len(method.Recv.List[0].Names) == 0 {
				if known && Pointed(fn) {
					pass.ExportObjectFact(fn, &Sets{})
				}

				continue
			}
			recv := pass.TypesInfo.Defs[method.Recv.List[0].Names[0]].(*types.Var)
			pointer := Pointed(fn)
			if name := fn.Name(); !pointer && (name == Password || name == Token) {
				if field := returned(pass.TypesInfo, method.Body, recv); field != "" {
					pass.ExportObjectFact(fn, &Returns{field})
				}
			}
			if pointer && known {
				pass.ExportObjectFact(fn, set(pass.TypesInfo, method, recv))
			}
			if fn.Name() == "Rules" {
				pass.ExportObjectFact(fn, ruled(pass.TypesInfo, method.Body, recv))
			}
		}
	}
	facts := &Facts{map[*types.Func]string{}, map[*types.Func]*Sets{}, map[*types.Func]*Rules{}}
	for _, f := range pass.AllObjectFacts() {
		switch fact := f.Fact.(type) {
		case *Returns:
			facts.returns[f.Object.(*types.Func)] = fact.Field
		case *Sets:
			facts.sets[f.Object.(*types.Func)] = fact
		case *Rules:
			facts.rules[f.Object.(*types.Func)] = fact
		}
	}

	return facts, nil
}

// secretive reports whether a package may hold users or forms: whether it imports the
// framework, or has a method that returns a secret. Each package gets a copy of every fact
// below it, so one for each pointer method of the standard library would take most of the
// time of a run. A method without a fact may set any field.
func secretive(pass *analysis.Pass) bool {
	if program.Framework(pass.Pkg) {
		return false
	}
	if slices.ContainsFunc(pass.Pkg.Imports(), program.Framework) {
		return true
	}
	for id := range pass.TypesInfo.Defs {
		if id.Name == Password || id.Name == Token {
			return true
		}
	}

	return false
}

// Pointed reports whether the method fn has a pointer receiver, by its type or by an alias.
func Pointed(fn *types.Func) bool {
	_, pointer := types.Unalias(fn.Signature().Recv().Type()).(*types.Pointer)

	return pointer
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
	// written adds each field on the way from recv to e, such as both of u.Login.Password.
	written := func(e ast.Expr) {
		var names []string
		for {
			switch at := ast.Unparen(e).(type) {
			case *ast.StarExpr:
				e = at.X
			case *ast.IndexExpr:
				e = at.X
			case *ast.SelectorExpr:
				names = append(names, at.Sel.Name)
				e = at.X
			default:
				if isRecv(at) {
					fact.Fields = append(fact.Fields, names...)
				}

				return
			}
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
			// Another method with a pointer receiver may set what it is called on.
			selection := info.Selections[n]
			if selection == nil || selection.Kind() != types.MethodVal || rules {
				break
			}
			if Pointed(selection.Obj().(*types.Func)) {
				fact.All = fact.All || isRecv(n.X)
				written(n.X)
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

// typed are the rules that say nothing of a hash: those of a password that a person types.
var typed = []string{"rule.Required", "rule.Filled", "rule.Min", "rule.Max", "rule.Confirmed", "rule.Password", "rule.Same", "rule.Different", "hash.Password"}

// ruled reads a Rules method that only returns what validation.For gives for its receiver.
func ruled(info *types.Info, body *ast.BlockStmt, recv *types.Var) *Rules {
	if len(body.List) != 1 {
		return &Rules{Unknown: true}
	}
	result, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return &Rules{Unknown: true}
	}
	call, ok := ast.Unparen(result.Results[0]).(*ast.CallExpr)
	if !ok || called(info, call) != "validation.For" || call.Ellipsis.IsValid() {
		return &Rules{Unknown: true}
	}

	return Given(info, call.Args[1:], recv)
}

// Given reads the rules of fields, each a rule.Field, of the form that v is or points to.
func Given(info *types.Info, fields []ast.Expr, v *types.Var) *Rules {
	rules := &Rules{}
	for _, e := range fields {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		for ok {
			method, isMethod := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !isMethod || info.Selections[method] == nil {
				break
			}
			// The methods Label and Invalid change words.
			call, ok = ast.Unparen(method.X).(*ast.CallExpr)
		}
		if !ok || called(info, call) != "rule.Field" || call.Ellipsis.IsValid() {
			rules.Unknown = true

			continue
		}
		address, ok := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
		if !ok {
			rules.Unknown = true

			continue
		}
		field, ok := ast.Unparen(address.X).(*ast.SelectorExpr)
		if !ok {
			rules.Unknown = true

			continue
		}
		form, ok := ast.Unparen(field.X).(*ast.Ident)
		if !ok || info.Uses[form] != v {
			// A field of a field, or of another form. A form of the same type may be this one,
			// under another name.
			rules.Unknown = rules.Unknown || types.Identical(pointed(info.TypeOf(field.X)), pointed(v.Type()))

			continue
		}
		for _, rule := range call.Args[1:] {
			name := called(info, rule)
			if name == "rule.Required" {
				rules.Required = append(rules.Required, field.Sel.Name)
			}
			if !slices.Contains(typed, name) {
				rules.Odd = append(rules.Odd, field.Sel.Name)
			}
		}
	}

	return rules
}

// pointed gives the type that t points to, or t.
func pointed(t types.Type) types.Type {
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		return pointer.Elem()
	}

	return t
}

// called gives the variable or the function of the framework that e starts with, such as
// rule.Password for rule.Password.Min(12), or "".
func called(info *types.Info, e ast.Expr) string {
	for {
		switch at := ast.Unparen(e).(type) {
		case *ast.CallExpr:
			e = at.Fun
		case *ast.IndexExpr:
			e = at.X
		case *ast.SelectorExpr:
			if info.Selections[at] != nil {
				e = at.X

				continue
			}
			object := info.Uses[at.Sel]
			if path := object.Pkg().Path(); path != "go.laravel.com/validation" && path != "go.laravel.com/validation/rule" && path != "go.laravel.com/hash" {
				return ""
			}

			return object.Pkg().Name() + "." + object.Name()
		default:
			return ""
		}
	}
}

// Rules gives the rules that the framework finds on the form of type t: those of a Rules
// method of its own, which are unknown when no fact has them. A form without the method,
// or with one that it embeds, has none.
func (f *Facts) Rules(t types.Type) *Rules {
	method := types.NewMethodSet(types.NewPointer(t)).Lookup(nil, "Rules")
	if method == nil || len(method.Index()) > 1 {
		return &Rules{}
	}
	if rules := f.rules[method.Obj().(*types.Func).Origin()]; rules != nil {
		return rules
	}

	return &Rules{Unknown: true}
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

// SetsField reports whether the method fn, which has a pointer receiver, may set the field
// name of it. One without a fact may set any.
func (f *Facts) SetsField(fn *types.Func, name string) bool {
	fact := f.sets[fn]

	return fact == nil || fact.All || slices.Contains(fact.Fields, name)
}
