// Package input follows the text that a request sends through a function: from where the
// function reads it, through its variables, into another text. It knows such a text only
// while nothing else in the function may have checked or changed it. A comparison, a switch,
// a map, a call of any other function, or a rule of the form, such as rule.In, may have, so
// the text is unknown then.
package input

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const webPath = "go.laravel.com/web"

// An Origin is the part of a request that a text comes from.
type Origin int

const (
	// Body is the body, which no signature of a URL covers.
	Body Origin = iota
	// URL is the query string, or the query string beside the body, as FormValue reads.
	URL
	// Header is a header that the visitor's own program sets.
	Header
)

// headers are those that a visitor's own program sets. Any other may come from a proxy in
// front of the application, such as the one of a tenant.
var headers = []string{"User-Agent", "Referer", "Accept-Language", "Accept", "Origin"}

// decoders are the methods of web.Request that read a form, with the place of the pointer
// among their arguments, or -1 when they return the form.
var decoders = map[string]struct {
	at     int
	origin Origin
}{
	"Validate": {-1, Body}, "ValidateIn": {-1, Body}, "Bind": {-1, Body}, "JSON": {-1, Body}, "Query": {-1, URL},
	"ValidateInto": {0, Body}, "ValidateIntoBag": {1, Body}, "BindInto": {0, Body}, "JSONInto": {0, Body}, "QueryInto": {0, URL},
}

// same are the functions that give back the text of their first argument with what it may
// do to SQL, a shell, HTML, or a path.
var same = []string{"strings.TrimSpace", "strings.ToLower", "cmp.Or"}

// shown are the packages whose functions send or log what they are given, and tell nothing
// about it.
var shown = []string{webPath, "go.laravel.com/view", "go.laravel.com/inertia", "go.laravel.com/mail", "go.laravel.com/log", "log/slog"}

// An Input is a text that the function reads from a request.
type Input struct {
	// Name is its key in the request, or the name of the form's field.
	Name   string
	Origin Origin
	// reads are all the expressions of the function that give the text.
	reads []ast.Expr
}

// A Piece is one part of a text.
type Piece struct {
	// Expr is the expression that stands for the piece where it is joined to the others.
	Expr ast.Expr
	// Constant is what the piece holds when Known, or 0 for any number.
	Constant string
	Known    bool
	// Input is set for a text of a request, and nil for any other.
	Input *Input
}

// A Function is a declaration whose texts are followed.
type Function struct {
	// takes reports whether a call, or a conversion, uses the argument at a place as a part
	// of a query, a command, or the like, which tells nothing about it.
	takes func(call *ast.CallExpr, at int) bool

	pass    *analysis.Pass
	facts   *credential.Facts
	root    ast.Node
	parents map[ast.Node]ast.Node
	// uses are the places that name each variable.
	uses map[*types.Var][]*ast.Ident
	// reading are the variables whose texts are being read, and holding those whose uses
	// are being checked.
	reading, holding map[*types.Var]bool
}

// Of prepares the declaration root.
func Of(pass *analysis.Pass, facts *credential.Facts, root ast.Node, takes func(*ast.CallExpr, int) bool) *Function {
	f := &Function{
		takes: takes, pass: pass, facts: facts, root: root, parents: map[ast.Node]ast.Node{}, uses: map[*types.Var][]*ast.Ident{},
		reading: map[*types.Var]bool{}, holding: map[*types.Var]bool{},
	}
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]

			return true
		}
		if len(stack) > 0 {
			f.parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok {
				f.uses[v] = append(f.uses[v], id)
			}
		}

		return true
	})

	return f
}

// Parent gives the node around n, without parentheses.
func (f *Function) Parent(n ast.Node) ast.Node {
	for {
		up, ok := f.parents[n].(*ast.ParenExpr)
		if !ok {
			return f.parents[n]
		}
		n = up
	}
}

// Uses gives the variable of the function that e names, or nil, with the places that name it.
func (f *Function) Uses(e ast.Expr) (*types.Var, []*ast.Ident) {
	v := f.local(e)

	return v, f.uses[v]
}

// Pieces gives the parts of the text e, in their order.
func (f *Function) Pieces(e ast.Expr) []Piece {
	e = ast.Unparen(e)
	if text, ok := f.text(e); ok {
		return []Piece{{Expr: e, Constant: text, Known: true}}
	}
	if in := f.read(e); in != nil {
		return []Piece{{Expr: e, Input: in}}
	}
	switch e := e.(type) {
	case *ast.BinaryExpr:
		return slices.Concat(f.Pieces(e.X), f.Pieces(e.Y))
	case *ast.Ident:
		if pieces := f.held(e); len(pieces) == 1 {
			pieces[0].Expr = e

			return pieces
		} else if len(pieces) > 1 {
			return pieces
		}
	case *ast.CallExpr:
		if f.pass.TypesInfo.Types[e.Fun].IsType() && isString(f.pass.TypesInfo.TypeOf(e.Args[0])) {
			return f.Pieces(e.Args[0])
		}
		if pieces := f.formatted(e); pieces != nil {
			return pieces
		}
		if fn := f.callee(e); fn != nil && slices.Contains(same, fn.FullName()) && len(e.Args) > 0 {
			if pieces := f.Pieces(e.Args[0]); len(pieces) == 1 && pieces[0].Input != nil {
				return []Piece{{Expr: e, Input: pieces[0].Input}}
			}
		}
	}

	return []Piece{{Expr: e}}
}

// Unchecked reports whether nothing in the function may have checked the text of in, or
// changed it, before use, which gives it to a query, a command, or the like.
func (f *Function) Unchecked(in *Input, use ast.Node) bool {
	return !slices.ContainsFunc(in.reads, func(e ast.Expr) bool { return !f.harmless(e, use) })
}

func isString(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsString != 0
}

func (f *Function) callee(call *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(f.pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil {
		return nil
	}

	return fn.Origin()
}

// text gives the constant text of e.
func (f *Function) text(e ast.Expr) (string, bool) {
	return textOf(f.pass, e)
}

func textOf(pass *analysis.Pass, e ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[e].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	return constant.StringVal(value), true
}

// formatted gives the pieces of a call of fmt.Sprintf whose format has only plain verbs, or
// nil. What another verb than %s and %v writes is unknown.
func (f *Function) formatted(call *ast.CallExpr) (pieces []Piece) {
	if fn := f.callee(call); fn == nil || fn.FullName() != "fmt.Sprintf" || call.Ellipsis.IsValid() {
		return nil
	}
	format, ok := f.text(call.Args[0])
	if !ok {
		return nil
	}
	known := func(text string) {
		pieces = append(pieces, Piece{Expr: call.Args[0], Constant: text, Known: true})
	}
	args := call.Args[1:]
	for {
		before, after, verb := strings.Cut(format, "%")
		known(before)
		if !verb {
			return pieces
		}
		if strings.HasPrefix(after, "%") {
			known("%")
			format = after[1:]

			continue
		}
		// A verb with a flag, a width, or the place of its argument isn't read.
		if after == "" || !strings.Contains("svdqtxXfgeT", after[:1]) || len(args) == 0 {
			return nil
		}
		if strings.Contains("sv", after[:1]) && isString(f.pass.TypesInfo.TypeOf(args[0])) {
			pieces = append(pieces, f.Pieces(args[0])...)
		} else if basic, ok := f.pass.TypesInfo.TypeOf(args[0]).Underlying().(*types.Basic); ok && after[0] == 'd' && basic.Info()&types.IsInteger != 0 {
			// Any number stands where 0 does.
			pieces = append(pieces, Piece{Expr: args[0], Constant: "0", Known: true})
		} else {
			pieces = append(pieces, Piece{Expr: args[0]})
		}
		format, args = after[1:], args[1:]
	}
}

// local gives the variable that e names, when the function declares it, or nil. A parameter
// holds what the caller gives.
func (f *Function) local(e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := f.pass.TypesInfo.ObjectOf(id).(*types.Var)
	if !ok || v.Kind() != types.LocalVar {
		return nil
	}

	return v
}

// A set is a place that gives a variable a text.
type set struct {
	stmt  ast.Node
	value ast.Expr
	// adds is set for +=.
	adds bool
}

// sets gives the places that give v a value, in their order. It is false when one gives a
// value that isn't written there, as a call with two results does, or takes the address of v,
// through which other code may set it. A range over v is no harmless use of the text.
func (f *Function) sets(v *types.Var) (sets []set, ok bool) {
	ok = true
	ast.Inspect(f.root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if id, isName := ast.Unparen(lhs).(*ast.Ident); !isName || f.pass.TypesInfo.ObjectOf(id) != v {
					continue
				}
				if len(n.Lhs) != len(n.Rhs) || n.Tok != token.ASSIGN && n.Tok != token.DEFINE && n.Tok != token.ADD_ASSIGN {
					ok = false

					continue
				}
				if !f.fallback(lhs, n.Rhs[i], n) {
					sets = append(sets, set{n, n.Rhs[i], n.Tok == token.ADD_ASSIGN})
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if f.pass.TypesInfo.Defs[name] != v || len(n.Values) == 0 {
					continue
				}
				if len(n.Values) != len(n.Names) {
					ok = false

					continue
				}
				sets = append(sets, set{n, n.Values[i], false})
			}
		case *ast.UnaryExpr:
			if id, isName := ast.Unparen(n.X).(*ast.Ident); isName && n.Op == token.AND && f.pass.TypesInfo.ObjectOf(id) == v {
				ok = false
			}
		}

		return true
	})

	return sets, ok
}

// fallback reports whether stmt gives target a constant only when it is empty, as in
// if sort == "" { sort = "name" }. Any other text of the request stays.
func (f *Function) fallback(target, value ast.Expr, stmt *ast.AssignStmt) bool {
	if _, ok := f.text(value); !ok || stmt.Tok != token.ASSIGN {
		return false
	}
	up, ok := f.parents[f.parents[stmt]].(*ast.IfStmt)
	if !ok || f.parents[stmt] != up.Body {
		return false
	}
	test, ok := ast.Unparen(up.Cond).(*ast.BinaryExpr)
	if !ok || test.Op != token.EQL {
		return false
	}
	other, ok := f.text(test.Y)

	return ok && other == "" && types.ExprString(ast.Unparen(test.X)) == types.ExprString(ast.Unparen(target))
}

// held gives the pieces of the text that the variable id holds there, or nil. The function
// sets it once, and may add to it. A piece that only some requests add counts.
func (f *Function) held(id *ast.Ident) (pieces []Piece) {
	v := f.local(id)
	if v == nil || f.reading[v] {
		return nil
	}
	sets, ok := f.sets(v)
	if !ok || !isString(v.Type()) {
		return nil
	}
	f.reading[v] = true
	defer delete(f.reading, v)
	for i, s := range sets {
		if i > 0 && !s.adds || !f.reaches(s.stmt, id) {
			return nil
		}
		pieces = append(pieces, f.Pieces(s.value)...)
	}

	return pieces
}

// contains reports whether n has the place of use inside.
func contains(n, use ast.Node) bool { return n.Pos() <= use.Pos() && use.End() <= n.End() }

// target gives the place of e among what assign gives a value, or -1.
func target(assign *ast.AssignStmt, e ast.Expr) int {
	return slices.IndexFunc(assign.Lhs, func(lhs ast.Expr) bool { return contains(lhs, e) })
}

// reaches reports whether a request may get from from to use: use comes later in the same
// function, or in one inside it, and no branch around from leaves the function, or can't
// go on to use.
func (f *Function) reaches(from, use ast.Node) bool {
	if from.Pos() >= use.Pos() {
		return false
	}
	child := from
	for n := f.parents[from]; ; child, n = n, f.parents[n] {
		if contains(n, use) {
			if branch, ok := n.(*ast.IfStmt); ok {
				return child == branch.Init || child == branch.Cond
			}
			// The clauses of a switch or a select are the statements of its block.
			switch child.(type) {
			case *ast.CaseClause, *ast.CommClause:
				return false
			}

			return true
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			if f.leaves(n.List, from) {
				return false
			}
		case *ast.CaseClause:
			if f.leaves(n.Body, from) {
				return false
			}
		case *ast.CommClause:
			if f.leaves(n.Body, from) {
				return false
			}
		}
	}
}

// leaves reports whether one of the statements after from leaves what is around them.
func (f *Function) leaves(list []ast.Stmt, from ast.Node) bool {
	return slices.ContainsFunc(list, func(s ast.Stmt) bool {
		if s.End() <= from.Pos() {
			return false
		}
		switch s := s.(type) {
		case *ast.ReturnStmt, *ast.BranchStmt:
			return true
		case *ast.ExprStmt:
			// Such as panic, os.Exit, and log.Fatal.
			call, ok := s.X.(*ast.CallExpr)
			if !ok {
				return false
			}
			fn := f.callee(call)

			return fn == nil || fn.FullName() == "os.Exit" || strings.HasPrefix(fn.Name(), "Fatal")
		}

		return false
	})
}

// request gives the variable of type *web.Request that e names, or nil.
func (f *Function) request(e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := f.pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || !isRequest(v.Type()) {
		return nil
	}

	return v
}

func isRequest(t types.Type) bool {
	return typename.Is(t, "*"+webPath+".Request")
}

// read gives the text of a request that e reads, or nil.
func (f *Function) read(e ast.Expr) *Input {
	if sel, ok := e.(*ast.SelectorExpr); ok {
		return f.field(sel)
	}
	r, key, origin := f.direct(e)
	if r == nil || !f.answers(r) || !f.untouched(r) {
		return nil
	}
	in := &Input{Name: key, Origin: origin}
	known := true
	ast.Inspect(f.root, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			switch other, name, from := f.direct(e); {
			case other != r || (from == Header) != (origin == Header):
			case name == "":
				known = false
			case name == key:
				in.reads = append(in.reads, e)
			}
		}

		return true
	})
	if !known {
		return nil
	}

	return in
}

// direct gives the request that e reads one text of, and its key, which is "" when it isn't
// known.
func (f *Function) direct(e ast.Expr) (r *types.Var, key string, origin Origin) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, "", 0
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fn := f.callee(call)
	if !ok || fn == nil {
		return nil, "", 0
	}
	named := func() string {
		key, _ := f.text(call.Args[0])

		return key
	}
	switch fn.FullName() {
	case "(*net/http.Request).FormValue":
		return f.request(sel.X), named(), URL
	case "(*net/http.Request).PostFormValue":
		return f.request(sel.X), named(), Body
	case "(net/url.Values).Get":
		return f.queried(sel.X), named(), URL
	case "(*net/http.Request).UserAgent":
		return f.request(sel.X), "User-Agent", Header
	case "(*net/http.Request).Referer":
		return f.request(sel.X), "Referer", Header
	case "(net/http.Header).Get":
		if of, ok := ast.Unparen(sel.X).(*ast.SelectorExpr); ok && of.Sel.Name == "Header" {
			if key := http.CanonicalHeaderKey(named()); key == "" || slices.Contains(headers, key) {
				return f.request(of.X), key, Header
			}
		}
	}

	return nil, "", 0
}

// queried gives the request whose query string e is, as r.URL.Query() or in a variable.
func (f *Function) queried(e ast.Expr) *types.Var {
	e = ast.Unparen(e)
	if v := f.local(e); v != nil {
		sets, ok := f.sets(v)
		if !ok || len(sets) != 1 || f.reading[v] {
			return nil
		}
		f.reading[v] = true
		defer delete(f.reading, v)

		return f.queried(sets[0].value)
	}
	if call, ok := e.(*ast.CallExpr); ok {
		if fn := f.callee(call); fn != nil && fn.FullName() == "(*net/url.URL).Query" {
			// Only a selector names the method.
			if url, ok := ast.Unparen(ast.Unparen(call.Fun).(*ast.SelectorExpr).X).(*ast.SelectorExpr); ok && url.Sel.Name == "URL" {
				return f.request(url.X)
			}
		}
	}

	return nil
}

// answers reports whether r is the parameter of a handler that only the framework calls. A
// function that calls another with its request may have checked it first.
func (f *Function) answers(r *types.Var) bool {
	handles := func(signature *types.Signature) bool {
		return signature.Params().Len() == 1 && signature.Params().At(0) == r && signature.Results().Len() == 1 &&
			typename.Is(signature.Results().At(0).Type(), "*"+webPath+".Response")
	}
	found := false
	ast.Inspect(f.root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			fn := f.pass.TypesInfo.Defs[n.Name].(*types.Func)
			found = found || handles(fn.Signature()) && !f.called(fn)
		case *ast.FuncLit:
			found = found || handles(f.pass.TypesInfo.TypeOf(n).(*types.Signature)) && f.registered(n)
		}

		return !found
	})

	return found
}

// Answers reports whether stmt returns the response of a handler, not the result of a function
// inside one, which may change it.
func (f *Function) Answers(stmt *ast.ReturnStmt) bool {
	for n := f.parents[stmt]; ; n = f.parents[n] {
		var signature *types.Signature
		switch n := n.(type) {
		case *ast.FuncDecl:
			signature = f.pass.TypesInfo.Defs[n.Name].(*types.Func).Signature()
		case *ast.FuncLit:
			signature = f.pass.TypesInfo.TypeOf(n).(*types.Signature)
		default:
			continue
		}

		return signature.Params().Len() == 1 && f.answers(signature.Params().At(0))
	}
}

// registered reports whether a function literal is given to the framework, or returned, as
// one that makes a handler does.
func (f *Function) registered(lit *ast.FuncLit) bool {
	switch up := f.Parent(lit).(type) {
	case *ast.CallExpr:
		fn := f.callee(up)

		return fn != nil && program.Framework(fn.Pkg())
	case *ast.ReturnStmt:
		return true
	}

	return false
}

// called reports whether the package calls fn itself.
func (f *Function) called(fn *types.Func) bool {
	found := false
	for _, file := range f.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && f.callee(call) == fn {
				found = true
			}

			return !found
		})
	}

	return found
}

// touching are the methods and the fields of a request that may check its input, such as by
// the rules of a form or a signature, change it, or give it under another name.
var touching = []string{
	"Transform", "Validate", "ValidateIn", "ValidateInto", "ValidateIntoBag", "Query", "QueryInto", "Bind", "BindInto", "JSON", "JSONInto",
	"HasValidSignature", "FullURL", "FullURLWithQuery", "FullURLWithoutQuery", "PeekBody", "WithHTTP", "WithContext", "Clone",
	"Request", "Form", "PostForm", "MultipartForm", "Body", "RequestURI", "MultipartReader", "Write", "WriteProxy",
}

// untouched reports whether the function uses the request only to read it, or as a context,
// so that no other code of the program may check or change its input.
func (f *Function) untouched(r *types.Var) bool {
	return !slices.ContainsFunc(f.uses[r], func(id *ast.Ident) bool {
		switch up := f.Parent(id).(type) {
		case *ast.SelectorExpr:
			switch up.Sel.Name {
			case "URL":
				return !f.reads(up, "Query", "Path", "Host", "Scheme")
			case "Header":
				return !f.reads(up, "Get")
			}
			if slices.Contains(touching, up.Sel.Name) {
				return true
			}
			// A method that isn't called there may be called anywhere.
			call, ok := f.Parent(up).(*ast.CallExpr)

			return f.pass.TypesInfo.Selections[up].Kind() != types.FieldVal && (!ok || ast.Unparen(call.Fun) != up)
		case *ast.CallExpr:
			return !f.lends(up, id)
		}

		return true
	})
}

// reads reports whether what is around e only reads one of its fields or calls one of its
// methods.
func (f *Function) reads(e ast.Expr, names ...string) bool {
	sel, ok := f.Parent(e).(*ast.SelectorExpr)
	if !ok || !slices.Contains(names, sel.Sel.Name) {
		return false
	}
	if f.pass.TypesInfo.Selections[sel].Kind() != types.FieldVal {
		// A method that isn't called there may be called anywhere.
		call, ok := f.Parent(sel).(*ast.CallExpr)

		return ok && ast.Unparen(call.Fun) == sel && (sel.Sel.Name != "Query" || f.onlyRead(call))
	}
	assign, ok := f.Parent(sel).(*ast.AssignStmt)

	return !ok || target(assign, sel) < 0
}

// onlyRead reports whether the function only reads single texts of what query, a call of
// r.URL.Query(), gives, there or by a variable.
func (f *Function) onlyRead(query *ast.CallExpr) bool {
	assign, ok := f.Parent(query).(*ast.AssignStmt)
	if !ok || len(assign.Lhs) != 1 {
		return f.reads(query, "Get", "Has")
	}
	v := f.local(assign.Lhs[0])

	return v != nil && !slices.ContainsFunc(f.uses[v], func(id *ast.Ident) bool { return !f.reads(id, "Get", "Has") })
}

// lends reports whether call takes the request at id as a context, or is one of the
// framework's.
func (f *Function) lends(call *ast.CallExpr, id *ast.Ident) bool {
	fn := f.callee(call)
	if fn == nil {
		return false
	}
	if program.Framework(fn.Pkg()) {
		return true
	}
	at := slices.IndexFunc(call.Args, func(arg ast.Expr) bool { return contains(arg, id) })
	params := fn.Signature().Params()
	if at >= params.Len() {
		return false
	}

	return typename.Is(params.At(at).Type(), "context.Context")
}

// field gives the text of a request that a field of a form holds, or nil: a plain string,
// whose rules, if any, leave any character in it.
func (f *Function) field(sel *ast.SelectorExpr) *Input {
	form := f.local(sel.X)
	selection := f.pass.TypesInfo.Selections[sel]
	if form == nil || selection == nil || selection.Kind() != types.FieldVal || len(selection.Index()) != 1 || types.Unalias(selection.Type()) != types.Typ[types.String] {
		return nil
	}
	if _, ok := form.Type().Underlying().(*types.Struct); !ok {
		return nil
	}
	read, origin, rules := f.decoded(form)
	if read == nil || rules.Unknown || slices.Contains(rules.Odd, sel.Sel.Name) || !f.reaches(read, sel) || acts(form.Type()) {
		return nil
	}
	in := &Input{Name: sel.Sel.Name, Origin: origin}
	for _, id := range f.uses[form] {
		if contains(read, id) {
			continue
		}
		up, ok := f.Parent(id).(*ast.SelectorExpr)
		if !ok || f.pass.TypesInfo.Selections[up].Kind() != types.FieldVal {
			// The whole form goes somewhere, or a method of it runs.
			return nil
		}
		if f.pass.TypesInfo.Selections[up].Obj() != selection.Obj() {
			continue
		}
		if assign, ok := f.Parent(up).(*ast.AssignStmt); ok {
			if at := target(assign, up); at >= 0 {
				if len(assign.Lhs) != len(assign.Rhs) || !f.fallback(up, assign.Rhs[at], assign) {
					return nil
				}

				continue
			}
		}
		in.reads = append(in.reads, up)
	}

	return in
}

// decoded gives the call that reads the input into form, or nil, with the rules that the
// framework then checks. Another call that reads into it, or another value that it is given,
// uses the whole form.
func (f *Function) decoded(form *types.Var) (read ast.Node, origin Origin, rules *credential.Rules) {
	ast.Inspect(f.root, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		fn := f.callee(call)
		if fn == nil || fn.Signature().Recv() == nil || !isRequest(fn.Signature().Recv().Type()) {
			return true
		}
		decoder, ok := decoders[fn.Name()]
		if !ok {
			return true
		}
		if decoder.at < 0 {
			assign, ok := f.Parent(call).(*ast.AssignStmt)
			if !ok || f.local(assign.Lhs[0]) != form {
				return true
			}
			read, origin, rules = assign, decoder.origin, f.facts.Rules(form.Type())

			return true
		}
		if decoder.at >= len(call.Args) {
			return true
		}
		address, ok := ast.Unparen(call.Args[decoder.at]).(*ast.UnaryExpr)
		if !ok || f.local(address.X) != form {
			return true
		}
		read, origin, rules = call, decoder.origin, f.facts.Rules(form.Type())
		if given := call.Args[decoder.at+1:]; len(given) > 0 {
			rules = credential.Given(f.pass.TypesInfo, given, form)
		}

		return true
	})

	return read, origin, rules
}

// acts reports whether a form of type t has a method that may check or change its fields.
// Its Rules are read, and its Authorize runs before it has any input.
func acts(t types.Type) bool {
	methods := types.NewMethodSet(types.NewPointer(t))

	return slices.ContainsFunc(slices.Collect(methods.Methods()), func(m *types.Selection) bool {
		return m.Obj().Name() != "Rules" && m.Obj().Name() != "Authorize"
	})
}

// harmless reports whether the function does nothing with the text e, or a text that holds
// it, that may tell whether it is safe.
func (f *Function) harmless(e ast.Expr, use ast.Node) bool {
	var n ast.Node = e
	for {
		up := f.parents[n]
		switch up := up.(type) {
		case *ast.ParenExpr, *ast.KeyValueExpr:
		case *ast.CompositeLit:
			if named, ok := types.Unalias(f.pass.TypesInfo.TypeOf(up)).(*types.Named); ok && named.Obj().Pkg() != nil && slices.Contains(shown, named.Obj().Pkg().Path()) {
				return true
			}
		case *ast.BinaryExpr:
			if up.Op != token.ADD {
				return f.asksEmpty(up, use)
			}
		case *ast.CallExpr:
			if f.pass.TypesInfo.Types[up.Fun].IsType() {
				if f.takes(up, 0) {
					return true
				}

				break
			}
			fn := f.callee(up)
			if fn == nil {
				return false
			}
			if at := slices.IndexFunc(up.Args, func(arg ast.Expr) bool { return contains(arg, n) }); at < 0 || f.takes(up, at) {
				return at >= 0
			}
			if fn.FullName() == "fmt.Sprintf" || fn.FullName() == "fmt.Errorf" || slices.Contains(same, fn.FullName()) {
				break
			}

			return f.shows(up, fn)
		case *ast.AssignStmt:
			at := slices.IndexFunc(up.Rhs, func(rhs ast.Expr) bool { return contains(rhs, n) })

			return len(up.Lhs) == len(up.Rhs) && f.holds(up.Lhs[at], use)
		case *ast.ValueSpec:
			at := slices.IndexFunc(up.Values, func(value ast.Expr) bool { return contains(value, n) })

			return len(up.Names) == len(up.Values) && f.holds(up.Names[at], use)
		default:
			return false
		}
		n = up
	}
}

// shows reports whether call, of fn, sends, logs, or prints its arguments, and tells nothing
// about them. A result such as the bool of view.Exists may tell something, and so may what
// fmt.Fprint writes to, such as a hash that a signature is compared with.
func (f *Function) shows(call *ast.CallExpr, fn *types.Func) bool {
	if fn.Pkg().Path() == "fmt" {
		return strings.HasPrefix(fn.Name(), "Print") || strings.HasPrefix(fn.Name(), "Fprint") && f.standard(call.Args[0])
	}
	for result := range fn.Signature().Results().Variables() {
		switch result.Type().Underlying().(type) {
		case *types.Basic, *types.Slice:
			return false
		}
	}

	return slices.Contains(shown, fn.Pkg().Path())
}

// standard reports whether e is os.Stdout or os.Stderr.
func (f *Function) standard(e ast.Expr) bool {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	v := f.pass.TypesInfo.Uses[sel.Sel]

	return v.Pkg() != nil && v.Pkg().Path() == "os" && (v.Name() == "Stdout" || v.Name() == "Stderr")
}

// holds reports whether e is a variable of the function that holds the text, and each use of
// it is harmless.
func (f *Function) holds(e ast.Expr, use ast.Node) bool {
	if id, ok := ast.Unparen(e).(*ast.Ident); ok && id.Name == "_" {
		return true
	}
	v := f.local(e)
	if v == nil {
		return false
	}
	if f.holding[v] {
		return true
	}
	f.holding[v] = true
	defer delete(f.holding, v)

	return !slices.ContainsFunc(f.uses[v], func(id *ast.Ident) bool {
		if assign, ok := f.Parent(id).(*ast.AssignStmt); ok && target(assign, id) >= 0 {
			return false
		}

		return !f.harmless(id, use)
	})
}

// asksEmpty reports whether test compares a text with "" in the condition of an if that
// doesn't keep every text but "" from use.
func (f *Function) asksEmpty(test *ast.BinaryExpr, use ast.Node) bool {
	x, isX := f.text(test.X)
	y, isY := f.text(test.Y)
	with := isX && x == "" || isY && y == ""
	if test.Op != token.EQL && test.Op != token.NEQ || !with {
		return false
	}
	var n ast.Node = test
	for {
		up := f.Parent(n)
		if both, ok := up.(*ast.BinaryExpr); ok && (both.Op == token.LAND || both.Op == token.LOR) {
			n = up

			continue
		}
		branch, ok := up.(*ast.IfStmt)
		if !ok {
			return false
		}
		empty, filled := ast.Stmt(branch.Body), branch.Else
		if test.Op == token.NEQ {
			empty, filled = filled, empty
		}
		if empty != nil && contains(empty, use) {
			return false
		}

		return filled == nil || contains(filled, use) || !f.stops(filled)
	}
}

// stops reports whether a branch leaves the function, itself or in the first of its own
// branches.
func (f *Function) stops(s ast.Stmt) bool {
	if branch, ok := s.(*ast.IfStmt); ok {
		s = branch.Body
	}

	return f.leaves(s.(*ast.BlockStmt).List, s)
}

// Constant gives the constant text of e, or "".
func Constant(pass *analysis.Pass, e ast.Expr) string {
	text, _ := textOf(pass, e)

	return text
}
