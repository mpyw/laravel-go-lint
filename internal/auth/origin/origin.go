// Package origin tells which secrets of a user, a password hash or a remember token, an
// expression is certain to hold. It knows where the value comes from: a read of the
// framework that gives every column, the logged-in user, or a literal whose password is what
// hash.Make returned. A query that a function of the program may filter gives no rows that are
// known. A value of any other origin may have an empty secret, so it holds none
// that is known.
package origin

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/program"
)

const (
	webPath        = "go.laravel.com/web"
	inertiaPath    = "go.laravel.com/inertia"
	modelPath      = "go.laravel.com/model"
	hashPath       = "go.laravel.com/hash"
	paginationPath = "go.laravel.com/pagination"
)

// reads are the functions that give whole rows. A model.Builder reads every column, since
// its Select gives a db.Query.
var reads = map[string]bool{
	modelPath + ".Find":                              true,
	modelPath + ".FindMany":                          true,
	modelPath + ".Fresh":                             true,
	"(*" + modelPath + ".Builder[T]).Get":            true,
	"(*" + modelPath + ".Builder[T]).First":          true,
	"(*" + modelPath + ".Builder[T]).Find":           true,
	"(*" + modelPath + ".Builder[T]).FindMany":       true,
	"(*" + modelPath + ".Builder[T]).Sole":           true,
	"(*" + modelPath + ".Builder[T]).FromRoute":      true,
	"(*" + modelPath + ".Builder[T]).Paginate":       true,
	"(*" + modelPath + ".Builder[T]).SimplePaginate": true,
	"(*" + modelPath + ".Builder[T]).CursorPaginate": true,
}

// logins are the functions that give the logged-in user. Each call gives the same pointer.
var logins = map[string]bool{
	"go.laravel.com/auth.User":        true,
	"(*" + webPath + ".Request).User": true,
}

// login is the function that logs a user in for the rest of the request.
const login = "go.laravel.com/auth.Login"

// hashes are the functions that hash a password.
var hashes = map[string]bool{
	hashPath + ".Make":               true,
	"(" + hashPath + ".Hasher).Make": true,
}

// copies are the methods of a page that give it, or its items, with the same models.
var copies = []string{"Items", "WithQueryString", "Appends", "WithPath", "OnEachSide"}

// wrappers are the functions that give a prop around the value that they are given, or the
// value itself.
var wrappers = map[string]bool{
	inertiaPath + ".Always":    true,
	inertiaPath + ".Merge":     true,
	inertiaPath + ".DeepMerge": true,
	inertiaPath + ".Once":      true,
	inertiaPath + ".Live":      true,

	"go.laravel.com/auth.Found": true,
}

// kinds are the methods of a user that give what no response may hold.
var kinds = []struct{ method, words string }{
	{credential.Password, "the password hash"},
	{credential.Token, "the remember token"},
}

// A Secret is a field of a user that JSON writes. Path are the embedded fields that lead to
// it from Owner, and then the field.
type Secret struct {
	Owner types.Type
	Path  []*types.Var
	// Words name what it holds.
	Words string
}

// Any is the name of every secret.
const Any = "*"

// Name tells the secret from those of other types, in every package. It is one for every
// instance of a generic type.
func (s Secret) Name() string {
	owner := types.Unalias(s.Owner)
	if named, ok := owner.(*types.Named); ok {
		return named.Obj().Pkg().Path() + "." + named.Obj().Name() + "." + s.Field().Name()
	}

	return types.TypeString(owner, nil) + "." + s.Field().Name()
}

// Field is the field itself.
func (s Secret) Field() *types.Var { return s.Path[len(s.Path)-1] }

// A Function is the body around an expression. Sent are the expressions whose values are
// sent, which changes none.
type Function struct {
	Pass  *analysis.Pass
	Facts *credential.Facts
	Body  *ast.BlockStmt
	Sent  []ast.Expr
	// Lacks are the names of the secrets that a logged-in user may be without.
	Lacks map[string]bool
	// visited are the variables that are being read, and queried those that hold a query.
	visited, queried map[*types.Var]bool
}

// Secrets gives the secrets that e is certain to hold when a request finds its user.
func (f *Function) Secrets(e ast.Expr) []Secret {
	switch e := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return f.Secrets(e.X)
		}
	case *ast.StarExpr:
		return f.Secrets(e.X)
	case *ast.CompositeLit:
		return f.literal(e)
	case *ast.CallExpr:
		return f.called(e)
	case *ast.Ident:
		return f.variable(e)
	}

	return nil
}

func (f *Function) callee(call *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(f.Pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil {
		return nil
	}

	return fn.Origin()
}

// calls reports whether call calls one of functions.
func (f *Function) calls(call *ast.CallExpr, functions map[string]bool) bool {
	fn := f.callee(call)

	return fn != nil && functions[fn.FullName()]
}

func (f *Function) called(call *ast.CallExpr) []Secret {
	fn := f.callee(call)
	if fn == nil {
		return nil
	}
	if method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && fn.Pkg().Path() == paginationPath && slices.Contains(copies, fn.Name()) {
		return f.Secrets(method.X)
	}
	switch {
	case wrappers[fn.FullName()]:
		return f.Secrets(call.Args[0])
	case logins[fn.FullName()]:
		// A second call gives the same pointer, through which its secret may be emptied.
		if f.logins() > 1 {
			return nil
		}

		return slices.DeleteFunc(f.Row(held(f.Pass.TypesInfo.TypeOf(call))), func(s Secret) bool { return f.Lacks[Any] || f.Lacks[s.Name()] })
	case !reads[fn.FullName()]:
		return nil
	}
	// A method of model.Builder reads the rows of the query that it is called on.
	if method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && fn.Signature().Recv() != nil && !f.plainQuery(method.X) {
		return nil
	}
	t := f.Pass.TypesInfo.TypeOf(call)
	if results, ok := t.(*types.Tuple); ok {
		t = results.At(0).Type()
	}

	return slices.DeleteFunc(f.Row(held(t)), f.filtered)
}

// plainQuery reports whether e is a query of a model that is the framework's alone:
// model.Query gives it, and no function of the program gets or gives it on the way. Such a
// function may filter the rows, as a scope does, out of sight of filtered.
func (f *Function) plainQuery(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		fn := f.callee(e)
		if fn == nil || fn.Pkg().Path() != modelPath {
			return false
		}
		if fn.FullName() != modelPath+".Query" {
			method, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr)
			if !ok || !f.plainQuery(method.X) {
				return false
			}
		}

		return !slices.ContainsFunc(e.Args, f.scopes)
	case *ast.Ident:
		return f.plainVariable(e)
	}

	return false
}

// plainVariable reports whether each value that the function gives the variable is a plain
// query, and nothing takes its address.
func (f *Function) plainVariable(id *ast.Ident) bool {
	v := f.local(id)
	if v == nil {
		return false
	}
	if f.queried[v] {
		// As in q = q.Latest("id"). The first value is read where q is met.
		return true
	}
	if f.queried == nil {
		f.queried = map[*types.Var]bool{}
	}
	f.queried[v] = true
	defer delete(f.queried, v)
	reached := false
	for _, a := range f.assignments(v) {
		if !f.plainQuery(a.value) {
			return false
		}
		reached = reached || f.reaches(a, v, id)
	}

	return reached && !f.uses(v, func(_ *ast.Ident, stack []ast.Node) bool {
		address, ok := stack[len(stack)-1].(*ast.UnaryExpr)

		return ok && address.Op == token.AND
	})
}

// scopes reports whether an argument of a method of a query may let a function of the
// program filter it: it is such a function, or a query that isn't plain, or code that gives
// one to such a function.
func (f *Function) scopes(arg ast.Expr) bool {
	t := f.Pass.TypesInfo.TypeOf(arg)
	if _, ok := t.Underlying().(*types.Signature); ok {
		if _, literal := ast.Unparen(arg).(*ast.FuncLit); !literal {
			return true
		}
	} else if isQuery(t) {
		return !f.plainQuery(arg)
	}
	found := false
	ast.Inspect(arg, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if fn := f.callee(call); fn != nil && program.Framework(fn.Pkg()) {
			// Such as q.Scope(active) in a function literal.
			found = found || slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
				_, function := f.Pass.TypesInfo.TypeOf(arg).Underlying().(*types.Signature)
				_, literal := ast.Unparen(arg).(*ast.FuncLit)

				return function && !literal
			})

			return true
		}
		found = found || isQuery(f.Pass.TypesInfo.TypeOf(call)) || slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
			return isQuery(f.Pass.TypesInfo.TypeOf(arg))
		})

		return true
	})

	return found
}

// isQuery reports whether t is a query of the framework.
func isQuery(t types.Type) bool {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	name := named.Obj().Pkg().Path() + "." + named.Obj().Name()

	return name == modelPath+".Builder" || name == "go.laravel.com/db.Query"
}

// filtered reports whether the function gives a method of a query the name of the column of
// s, as WhereNull("password") does, so that the rows may be those without it.
func (f *Function) filtered(s Secret) bool {
	found := false
	if f.Body != nil {
		ast.Inspect(f.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if fn := f.callee(call); fn == nil || fn.Pkg().Path() != modelPath {
				return true
			}
			for _, arg := range call.Args {
				value := f.Pass.TypesInfo.Types[arg].Value
				found = found || value != nil && value.Kind() == constant.String && strings.EqualFold(strings.ReplaceAll(constant.StringVal(value), "_", ""), s.Field().Name())
			}

			return true
		})
	}

	return found
}

// logins counts the reads of the logged-in user, and the calls that log one in.
func (f *Function) logins() int {
	count := 0
	if f.Body != nil {
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && (f.calls(call, logins) || f.calls(call, map[string]bool{login: true})) {
				count++
			}

			return true
		})
	}

	return count
}

// held gives the type of the models that a value of t is, points to, or lists.
func held(t types.Type) types.Type {
	for {
		switch at := types.Unalias(t).(type) {
		case *types.Pointer:
			t = at.Elem()
		case *types.Slice:
			t = at.Elem()
		case *types.Named:
			if at.Obj().Pkg() == nil || at.Obj().Pkg().Path() != paginationPath || at.TypeArgs().Len() == 0 {
				return t
			}
			t = at.TypeArgs().At(0)
		default:
			return t
		}
	}
}

// Row gives the secrets of a model that was read whole from its row.
func (f *Function) Row(t types.Type) []Secret {
	if marshals(t) || !credential.Authenticatable(t) {
		return nil
	}
	var secrets []Secret
	for _, kind := range kinds {
		field, ok := f.written(t, kind.method)
		if ok && !indirect(field.Path) && !slices.ContainsFunc(field.Tags, func(tag string) bool { return reflect.StructTag(tag).Get("db") == "-" }) {
			secrets = append(secrets, Secret{t, field.Path, kind.words})
		}
	}

	return secrets
}

// indirect reports whether an embedded pointer leads to the field.
func indirect(path []*types.Var) bool {
	return slices.ContainsFunc(path[:len(path)-1], func(v *types.Var) bool {
		_, ok := v.Type().Underlying().(*types.Pointer)

		return ok
	})
}

// literal gives the secrets of a literal, by what it sets: a field that it leaves out is
// empty.
func (f *Function) literal(lit *ast.CompositeLit) []Secret {
	t := f.Pass.TypesInfo.TypeOf(lit)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if marshals(t) {
		return nil
	}
	fields, _ := t.Underlying().(*types.Struct)
	user := fields != nil && credential.Authenticatable(t)
	values := map[*types.Var]ast.Expr{}
	var secrets []Secret
	for i, value := range lit.Elts {
		kv, keyed := value.(*ast.KeyValueExpr)
		if keyed {
			value = kv.Value
		}
		if fields != nil {
			field := fields.Field(i)
			if keyed {
				field = f.Pass.TypesInfo.Uses[kv.Key.(*ast.Ident)].(*types.Var)
			}
			values[field.Origin()] = value
			// The secrets of an embedded user are those of the struct around it, which
			// has its methods. One with a field in the place of a method may have one in
			// the place of a secret too.
			if !field.Exported() && !field.Embedded() || dropped(fields, field) || field.Embedded() && (user || credential.Authenticatable(field.Type())) {
				continue
			}
		}
		secrets = append(secrets, f.Secrets(value)...)
	}
	if !user {
		return secrets
	}
	for _, kind := range kinds {
		field, ok := f.written(t, kind.method)
		if !ok {
			continue
		}
		value := values[field.Path[0].Origin()]
		if value == nil {
			continue
		}
		if len(field.Path) == 1 && f.hash(value) || slices.ContainsFunc(f.Secrets(value), func(s Secret) bool { return s.Field().Origin() == field.Var().Origin() }) {
			secrets = append(secrets, Secret{t, field.Path, kind.words})
		}
	}

	return secrets
}

// hash reports whether value is a variable with what hash.Make returned, or its address.
func (f *Function) hash(value ast.Expr) bool {
	value = ast.Unparen(value)
	address, _ := value.(*ast.UnaryExpr)
	if address != nil {
		value = ast.Unparen(address.X)
	}
	id, ok := value.(*ast.Ident)
	if !ok {
		return false
	}
	v := f.local(id)
	if v == nil {
		return false
	}
	set := false
	for _, a := range f.assignments(v) {
		call, ok := ast.Unparen(a.value).(*ast.CallExpr)
		if !ok || !f.calls(call, hashes) {
			return false
		}
		set = set || f.reaches(a, v, id)
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if u, ok := n.(*ast.UnaryExpr); ok && u != address && u.Op == token.AND && f.names(u.X, v) {
			set = false
		}

		return true
	})

	return set
}

func (f *Function) names(e ast.Expr, v *types.Var) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && v != nil && f.Pass.TypesInfo.ObjectOf(id) == v
}

// local gives the variable of the function that id names, or nil for a parameter, a
// result, or a variable of a package, whose value comes from elsewhere.
func (f *Function) local(id *ast.Ident) *types.Var {
	v, ok := f.Pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || f.Body == nil || v.Pos() < f.Body.Pos() || v.Pos() > f.Body.End() {
		return nil
	}

	return v
}

// variable gives the secrets that each value that the function gives a variable has, when
// nothing may change them.
func (f *Function) variable(id *ast.Ident) []Secret {
	v := f.local(id)
	if v == nil || f.visited[v] {
		return nil
	}
	if f.visited == nil {
		f.visited = map[*types.Var]bool{}
	}
	f.visited[v] = true
	defer delete(f.visited, v)
	var secrets []Secret
	reached := false
	for i, a := range f.assignments(v) {
		given := f.Secrets(a.value)
		if i == 0 {
			secrets = given
		}
		secrets = slices.DeleteFunc(secrets, func(s Secret) bool {
			return !slices.ContainsFunc(given, func(other Secret) bool { return other.Field() == s.Field() })
		})
		reached = reached || f.reaches(a, v, id)
	}
	if !reached {
		return nil
	}

	return slices.DeleteFunc(secrets, func(s Secret) bool { return f.changes(v, s) || f.asks(v, s) })
}

// An assignment gives a variable a value, which is a bad expression when it isn't known,
// and err the error that comes with it.
type assignment struct {
	at    ast.Node
	value ast.Expr
	err   *types.Var
}

// assignments gives each assignment to v. A declaration without a value is none.
func (f *Function) assignments(v *types.Var) (all []assignment) {
	add := func(at ast.Node, lhs, rhs []ast.Expr) {
		for i, target := range lhs {
			if !f.names(target, v) {
				continue
			}
			a := assignment{at: at, value: &ast.BadExpr{}}
			switch {
			case len(lhs) == len(rhs):
				a.value = rhs[i]
			case i == 0 && len(rhs) == 1:
				a.value = rhs[0]
				if id, ok := ast.Unparen(lhs[1]).(*ast.Ident); ok {
					a.err, _ = f.Pass.TypesInfo.ObjectOf(id).(*types.Var)
				}
			}
			all = append(all, a)
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
				add(n, n.Lhs, n.Rhs)
			} else {
				add(n, n.Lhs, nil)
			}
		case *ast.RangeStmt:
			add(n, []ast.Expr{n.Key, n.Value}, nil)
		case *ast.ValueSpec:
			var names []ast.Expr
			for _, name := range n.Names {
				names = append(names, name)
			}
			if len(n.Values) > 0 {
				add(n, names, n.Values)
			}
		}

		return true
	})

	return all
}

// around gives the nodes of the function that hold n, from the outermost.
func (f *Function) around(n ast.Node) (nodes []ast.Node) {
	ast.Inspect(f.Body, func(other ast.Node) bool {
		if other == nil || other == n || other.Pos() > n.Pos() || other.End() < n.End() {
			return false
		}
		nodes = append(nodes, other)

		return true
	})

	return nodes
}

// reaches reports whether v has the value of a when the function gets to use: a is before
// it, in a block around it, and no condition around it says that there is no value.
func (f *Function) reaches(a assignment, v *types.Var, use *ast.Ident) bool {
	if a.at.End() > use.Pos() {
		return false
	}
	around := f.around(a.at)
	for i := len(around) - 1; ; i-- {
		if _, ok := around[i].(*ast.DeclStmt); ok {
			continue
		}
		if _, ok := around[i].(*ast.GenDecl); ok {
			continue
		}
		if use.End() > around[i].End() {
			return false
		}

		break
	}
	// bare reports whether e names v or the error, and not only a field of v.
	bare := func(e ast.Expr) bool {
		found := false
		ast.Inspect(e, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && f.names(sel.X, v) {
				return false
			}
			if e, ok := n.(ast.Expr); ok {
				found = found || f.names(e, v) || f.names(e, a.err)
			}

			return true
		})

		return found
	}
	for _, n := range f.around(use) {
		switch n := n.(type) {
		case *ast.IfStmt:
			if use.Pos() < n.Body.Pos() || !bare(n.Cond) {
				continue
			}
			test, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
			if !ok || !f.Pass.TypesInfo.Types[test.Y].IsNil() {
				return false
			}
			// The error is nil where there is a value.
			there := test.Op == token.NEQ
			if f.names(test.X, a.err) {
				there = !there
			}
			if there != (use.End() <= n.Body.End()) {
				return false
			}
		case *ast.CaseClause:
			if slices.ContainsFunc(n.List, bare) {
				return false
			}
		}
	}

	return true
}

// changes reports whether the function may empty the secret s of what v holds: it assigns
// something on the way to it, calls a method that does, or gives a pointer, a slice, or an
// address to code that may.
func (f *Function) changes(v *types.Var, s Secret) bool {
	return f.uses(v, func(id *ast.Ident, stack []ast.Node) bool { return f.mayChange(id, stack, s, plain(v, s)) })
}

// plain reports whether a copy of what v holds has a secret of its own.
func plain(v *types.Var, s Secret) bool {
	return types.Identical(held(v.Type()), s.Owner) && !indirect(s.Path)
}

// uses reports whether is holds for a place where the function names v, with the nodes
// around it, but for the values that are sent.
func (f *Function) uses(v *types.Var, is func(id *ast.Ident, stack []ast.Node) bool) bool {
	found := false
	var stack []ast.Node
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]

			return true
		}
		if id, ok := n.(*ast.Ident); ok && f.Pass.TypesInfo.Uses[id] == v && !f.sent(id) {
			found = found || is(id, stack)
		}
		stack = append(stack, n)

		return true
	})

	return found
}

// asks reports whether the function may know if the secret s of what v holds is empty: it
// compares the field, of v or of a copy of it, keeps it or an answer about it, or has a
// condition on it or on what its own code says of the user. Where the value is sent, the
// secret may then be empty.
func (f *Function) asks(v *types.Var, s Secret) bool {
	for _, v := range append(f.copies(v), v) {
		if f.uses(v, func(id *ast.Ident, stack []ast.Node) bool { return f.asked(id, stack, s, plain(v, s)) }) {
			return true
		}
	}

	return false
}

// copies gives the variables that the function gives v, what v points to, or an item of v.
func (f *Function) copies(v *types.Var) (all []*types.Var) {
	add := func(target, value ast.Expr) {
		for {
			switch at := ast.Unparen(value).(type) {
			case *ast.StarExpr:
				value = at.X

				continue
			case *ast.IndexExpr:
				value = at.X

				continue
			}

			break
		}
		if id, ok := target.(*ast.Ident); ok && f.names(value, v) {
			if other, ok := f.Pass.TypesInfo.ObjectOf(id).(*types.Var); ok && types.Identical(held(other.Type()), held(v.Type())) {
				all = append(all, other)
			}
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, target := range n.Lhs {
				if len(n.Lhs) == len(n.Rhs) {
					add(target, n.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			for i, target := range n.Names {
				if len(n.Names) == len(n.Values) {
					add(target, n.Values[i])
				}
			}
		case *ast.RangeStmt:
			add(n.Value, n.X)
		}

		return true
	})

	return all
}

// asked reads one use of a variable, inside stack.
func (f *Function) asked(id *ast.Ident, stack []ast.Node, s Secret, plain bool) bool {
	info := f.Pass.TypesInfo
	var x ast.Expr = id
	// tells is whether x says something of the secret.
	tells := false
	for i := len(stack) - 1; ; i-- {
		switch at := stack[i].(type) {
		case *ast.SelectorExpr:
			switch object := info.Uses[at.Sel].(type) {
			case *types.Func:
				if program.Framework(object.Pkg()) {
					return false
				}
				tells = true
			case *types.Var:
				if !slices.ContainsFunc(s.Path, func(v *types.Var) bool { return v.Origin() == object.Origin() }) {
					if plain {
						return false
					}

					break
				}
				tells = true
			}
		case *ast.CallExpr:
			if at.Fun == x {
				break
			}
			if fn := f.callee(at); fn != nil && program.Framework(fn.Pkg()) {
				// Such as hash.Check, which an empty secret fails.
				return false
			}
			// A function of the program may look at a user, and only len at a list.
			if _, isStruct := info.TypeOf(x).Underlying().(*types.Struct); isStruct {
				tells = true
			}
		case *ast.IndexExpr:
			if at.X != x {
				return false
			}
		case *ast.BinaryExpr, *ast.IfStmt, *ast.SwitchStmt, *ast.CaseClause, *ast.ForStmt:
			return tells
		case *ast.AssignStmt, *ast.ValueSpec:
			if assign, ok := at.(*ast.AssignStmt); ok && slices.Contains(assign.Lhs, x) {
				// Only what a pointer leads to is that of the user too, and not of a copy.
				_, through := ast.Unparen(x).(*ast.StarExpr)

				return tells && through
			}
			_, basic := info.TypeOf(x).Underlying().(*types.Basic)

			return tells && basic
		case *ast.ParenExpr, *ast.StarExpr, *ast.UnaryExpr, *ast.SliceExpr:
		default:
			return false
		}
		x, _ = stack[i].(ast.Expr)
	}
}

func (f *Function) sent(id *ast.Ident) bool {
	return slices.ContainsFunc(f.Sent, func(e ast.Expr) bool { return e.Pos() <= id.Pos() && id.End() <= e.End() })
}

// mayChange reads one use of a variable, inside stack.
func (f *Function) mayChange(id *ast.Ident, stack []ast.Node, s Secret, plain bool) bool {
	info := f.Pass.TypesInfo
	var x ast.Expr = id
	// parent gives the node around x, but for parentheses.
	parent := func() ast.Node {
		for {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			paren, ok := p.(*ast.ParenExpr)
			if !ok {
				return p
			}
			x = paren
		}
	}
	p := parent()
	if assign, ok := p.(*ast.AssignStmt); ok && slices.Contains(assign.Lhs, x) {
		// The values that the variable gets are read elsewhere.
		return false
	}
	for climbs := true; climbs; {
		switch at := p.(type) {
		case *ast.StarExpr:
			x = at
			p = parent()
		case *ast.SliceExpr:
			x = at
			p = parent()
		case *ast.IndexExpr:
			if at.X != x {
				return false
			}
			x = at
			p = parent()
		case *ast.SelectorExpr:
			selection := info.Selections[at]
			if selection.Kind() != types.FieldVal {
				call, _ := parent().(*ast.CallExpr)

				return f.methodMayChange(selection.Obj().(*types.Func).Origin(), call, s, plain)
			}
			if plain && !slices.ContainsFunc(s.Path, func(v *types.Var) bool { return v.Origin() == selection.Obj().(*types.Var).Origin() }) {
				// Another field of the user.
				return false
			}
			x = at
			p = parent()
		default:
			climbs = false
		}
	}
	t := info.TypeOf(x)
	switch at := p.(type) {
	case *ast.AssignStmt:
		if slices.Contains(at.Lhs, x) {
			return true
		}
	case *ast.RangeStmt:
		if at.X != x {
			return true
		}
		slice, ok := t.Underlying().(*types.Slice)
		if !ok {
			return true
		}
		t = slice.Elem()
	case *ast.BinaryExpr:
		return false
	case *ast.UnaryExpr:
		// An address.
		call, ok := parent().(*ast.CallExpr)

		return !ok || !f.keeps(call)
	case *ast.CallExpr:
		if f.keeps(at) {
			return false
		}
	}
	switch t.Underlying().(type) {
	case *types.Basic:
		return false
	case *types.Struct:
		return !plain
	}

	return true
}

// methodMayChange reads a method of what a variable holds, called by call, or by nothing.
func (f *Function) methodMayChange(fn *types.Func, call *ast.CallExpr, s Secret, plain bool) bool {
	if program.Framework(fn.Pkg()) {
		return call == nil || !f.keeps(call)
	}
	if !credential.Pointed(fn) {
		return !plain
	}

	return slices.ContainsFunc(s.Path, func(v *types.Var) bool { return f.Facts.SetsField(fn, v.Name()) })
}

// keeps reports whether call is one of the framework's that neither empties what it is
// given, nor gives it to a function of the program, nor returns it.
func (f *Function) keeps(call *ast.CallExpr) bool {
	info := f.Pass.TypesInfo
	if info.Types[call.Fun].IsBuiltin() {
		name := types.ExprString(ast.Unparen(call.Fun))

		return name == "len" || name == "cap"
	}
	fn := f.callee(call)
	if fn == nil || !program.Framework(fn.Pkg()) {
		return false
	}
	for _, arg := range call.Args {
		if _, ok := info.TypeOf(arg).Underlying().(*types.Signature); ok {
			return false
		}
	}
	for result := range fn.Signature().Results().Variables() {
		t := result.Type()
		_, basic := t.Underlying().(*types.Basic)
		// A request reads its input into what it is given, and returns an error.
		failure := types.Identical(t, types.Universe.Lookup("error").Type()) && fn.Pkg().Path() != webPath
		if !basic && !failure && t.String() != "*"+webPath+".Response" {
			return false
		}
	}

	return true
}

// dropped reports whether the tag of field leaves it out of the JSON.
func dropped(fields *types.Struct, field *types.Var) bool {
	i := 0
	for fields.Field(i).Origin() != field.Origin() {
		i++
	}

	return reflect.StructTag(fields.Tag(i)).Get("json") == "-"
}

// marshals reports whether t writes its own JSON.
func marshals(t types.Type) bool {
	if !types.IsInterface(t) {
		t = types.NewPointer(t)
	}
	methods := types.NewMethodSet(t)

	return slices.ContainsFunc([]string{"MarshalJSON", "MarshalJSONTo", "MarshalText", "AppendText"}, func(name string) bool {
		return methods.Lookup(nil, name) != nil
	})
}

// written gives the field of t that the method returns, when JSON writes it.
func (f *Function) written(t types.Type, method string) (credential.Field, bool) {
	field, ok := f.Facts.Field(t, method)
	if !ok || !field.Var().Exported() {
		return field, false
	}
	// An embedded field with a name of its own holds an object, and one that is
	// promoted gives way to a field of the same name above it.
	name := ""
	for i, v := range field.Path {
		tag := reflect.StructTag(field.Tags[i]).Get("json")
		if tag == "-" || !v.Exported() && !v.Embedded() {
			return field, false
		}
		if name, _, _ = strings.Cut(tag, ","); name == "" {
			name = v.Name()
		}
	}
	current := t
	for _, v := range field.Path[:len(field.Path)-1] {
		if pointer, ok := current.Underlying().(*types.Pointer); ok {
			current = pointer.Elem()
		}
		if shadowed(current.Underlying().(*types.Struct), name) {
			return field, false
		}
		current = v.Type()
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
