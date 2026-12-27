// Package change lists the odd forms that code is written in, for the tests that no
// analyzer panics on.
package change

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/oddcode/rewrite"
)

// A Change rewrites the nodes of a package that it knows.
type Change struct {
	Name string
	at   func(c code, n ast.Node, up []ast.Node) bool
}

// Make makes the change at every place of a package.
func (change Change) Make(r *rewrite.Rewrite) {
	for _, f := range r.Syntax {
		walk(f, nil, func(n ast.Node, up []ast.Node) bool { return change.at(code{r}, n, up) })
	}
}

// code is a package that a change reads and rewrites.
type code struct{ *rewrite.Rewrite }

// The names of the changes that write a type under another name of the same type, which
// internal/correct makes too: one of a whole type, such as *web.Request, and one of each
// name in a type, such as the Request in it.
const (
	Alias       = "aliases"
	AliasInside = "aliases inside types"
)

// Promoted is the name of the change that writes the fields of an embedded struct as those of
// the literal around it, which Go 1.27 allows. internal/correct makes it too.
const Promoted = "promoted fields"

// All are the changes.
var All = slices.Concat([]Change{
	{"calls of a call with several results", func(c code, n ast.Node, _ []ast.Node) bool {
		if call, sig := c.call(n); sig != nil {
			c.Begin(n)
			c.pair(call, sig, nil)
		}

		return true
	}},
	{"method expressions", func(c code, n ast.Node, _ []ast.Node) bool { return c.methodExpression(n, false) }},
	{"method expressions of a call with several results", func(c code, n ast.Node, _ []ast.Node) bool { return c.methodExpression(n, true) }},
	{"functions as values", func(c code, n ast.Node, up []ast.Node) bool {
		if call, sig := c.call(n); sig != nil {
			c.Begin(n)
			c.Before(call.Fun, "odd(")
			c.After(call.Fun, ")")
		}
		if stmt, ok := n.(*ast.ExprStmt); ok && inBlock(stmt, up) {
			if call, sig := c.call(ast.Unparen(stmt.X)); sig != nil {
				c.Begin(n)
				c.Before(n, "_ = "+c.Text(call.Fun)+c.instance(call)+"; ")
			}
		}

		return true
	}},
	{"calls in a function that another function gets", func(c code, n ast.Node, up []ast.Node) bool {
		if call, sig := c.call(n); sig != nil && sig.Results().Len() == 1 && c.isValue(call, up) {
			c.Begin(n)
			c.Before(n, "oddly(func() "+c.Spell(n, c.TypesInfo.TypeOf(call))+" { return ")
			c.After(n, " })")
		}

		return true
	}},
	{"explicit type arguments", func(c code, n ast.Node, _ []ast.Node) bool {
		if call, sig := c.call(n); sig != nil && c.instance(call) != "" {
			c.Begin(n)
			c.After(call.Fun, c.instance(call))
		}

		return true
	}},
	{"parentheses", func(c code, n ast.Node, up []ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && c.isValue(e, up) {
			c.Begin(n)
			c.Before(n, "(")
			c.After(n, ")")
		}

		return true
	}},
	{"receivers behind an embedded field", func(c code, n ast.Node, _ []ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && c.TypesInfo.Selections[sel] != nil {
			c.Begin(n)
			c.Before(sel.X, "(&struct { "+c.Spell(n, c.TypesInfo.TypeOf(sel.X))+" }{")
			c.After(sel.X, "})")
		}

		return true
	}},
	{"receivers in an interface", func(c code, n ast.Node, _ []ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || c.TypesInfo.Selections[sel] == nil {
			return true
		}
		if sig, ok := c.TypesInfo.TypeOf(sel).(*types.Signature); ok {
			c.Begin(n)
			c.Before(sel.X, "interface { "+sel.Sel.Name+strings.TrimPrefix(c.Spell(n, sig), "func")+" }(")
			c.After(sel.X, ")")
		}

		return true
	}},
	{"nil arguments", func(c code, n ast.Node, _ []ast.Node) bool {
		return c.arguments(n, func(e ast.Expr, _ types.Type) { c.Replace(e, "nil") })
	}},
	{"no variadic arguments", func(c code, n ast.Node, _ []ast.Node) bool {
		call, sig := c.call(n)
		if sig == nil || !sig.Variadic() || len(call.Args) < sig.Params().Len() {
			return true
		}
		from := call.Lparen + 1
		if fixed := sig.Params().Len() - 1; fixed > 0 {
			from = call.Args[fixed-1].End()
		}
		c.Begin(n)
		c.Swap(n, from, call.Rparen, "")

		return true
	}},
	{"variadic arguments in a slice", func(c code, n ast.Node, _ []ast.Node) bool {
		call, sig := c.call(n)
		if sig == nil || !sig.Variadic() || len(call.Args) < sig.Params().Len() || call.Ellipsis.IsValid() {
			return true
		}
		c.Begin(n)
		last := sig.Params().Len() - 1
		c.Before(call.Args[last], "[]"+c.Spell(n, sig.Params().At(last).Type().(*types.Slice).Elem())+"{")
		c.After(call.Args[len(call.Args)-1], "}...")

		return true
	}},
	{"assignments of a call with several results", func(c code, n ast.Node, up []ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
				c.several(n, exprs(n.Lhs), n.Rhs, c.typesOf(n.Lhs))
			}
		case *ast.ValueSpec:
			if len(n.Values) > 0 && n.Type == nil {
				c.several(n, exprs(n.Names), n.Values, c.typesOf(exprs(n.Names)))
			}
		case *ast.ReturnStmt:
			if sig := c.function(up); sig != nil && len(n.Results) > 1 && len(n.Results) == sig.Results().Len() {
				c.several(n, exprs(n.Results), n.Results, typesIn(sig.Results()))
			}
		}

		return true
	}},
	{"the two values of a map", func(c code, n ast.Node, up []ast.Node) bool { return c.pairs(n, up, "map[int]%s", "%s[0]") }},
	{"the two values of an assertion", func(c code, n ast.Node, up []ast.Node) bool { return c.pairs(n, up, "any", "%s.(%s)") }},
	{"the two values of a channel", func(c code, n ast.Node, up []ast.Node) bool { return c.pairs(n, up, "chan %s", "<-%s") }},
	{"variables for what is assigned", func(c code, n ast.Node, up []ast.Node) bool {
		if stmt, ok := n.(*ast.AssignStmt); ok && stmt.Tok == token.DEFINE && inBlock(stmt, up) {
			c.Begin(n)
			c.Before(n, "var ")
			c.Swap(n, stmt.TokPos, stmt.TokPos+2, "=")
		}

		return true
	}},
	{"empty bodies", func(c code, n ast.Node, _ []ast.Node) bool {
		return c.body(n, func(typ *ast.FuncType, body *ast.BlockStmt) {
			if c.nameResults(typ) {
				c.Replace(body, "{ return }")
			} else {
				c.Replace(body, "{}")
			}
		})
	}},
	{"bodies without a return", func(c code, n ast.Node, _ []ast.Node) bool {
		return c.body(n, func(_ *ast.FuncType, body *ast.BlockStmt) { c.Replace(body, "{ for {} }") })
	}},
	{"no bodies", func(c code, n ast.Node, _ []ast.Node) bool {
		decl, ok := n.(*ast.FuncDecl)
		if ok && decl.Body != nil {
			c.Begin(n)
			c.Replace(decl.Body, "")
		}

		return !ok
	}},
	{"parameters without a name", func(c code, n ast.Node, _ []ast.Node) bool {
		decl, ok := n.(*ast.FuncDecl)
		if !ok || decl.Body == nil {
			return true
		}
		c.Begin(n)
		if decl.Recv != nil {
			c.unname(decl.Recv.List)
		}
		c.unname(decl.Type.Params.List)
		c.Replace(decl.Body, `{ panic("odd") }`)

		return false
	}},
	{"naked returns", func(c code, n ast.Node, up []ast.Node) bool {
		if stmt, ok := n.(*ast.ReturnStmt); ok && len(stmt.Results) > 0 {
			names := make([]string, c.function(up).Results().Len())
			for i := range names {
				names[i] = fmt.Sprintf("oddResult%d", i)
			}
			c.Begin(n)
			c.Before(n, "{ "+strings.Join(names, ", ")+" = ")
			c.Swap(n, stmt.Return, stmt.Results[0].Pos(), "")
			c.After(n, "; return }")
		}
		if typ, ok := n.(*ast.FuncType); ok && isBody(up) {
			c.Begin(n)
			c.nameResults(typ)
		}

		return true
	}},
	{"constants in variables", func(c code, n ast.Node, up []ast.Node) bool {
		switch n := n.(type) {
		case *ast.GenDecl:
			if n.Tok == token.CONST {
				c.Begin(n)
				c.Swap(n, n.TokPos, n.TokPos+token.Pos(len("const")), "var")
				return false
			}
		case *ast.BasicLit:
			if e, ok := up[len(up)-1].(ast.Expr); ok && c.isValue(n, up) && e != nil {
				name := fmt.Sprintf("oddValue%d", n.Pos())
				c.Begin(n)
				c.Replace(n, name)
				c.Declare(n, "var "+name+" "+c.Spell(n, c.TypesInfo.TypeOf(n))+" = "+n.Value)
			}
		}

		return true
	}},
	{"positional literals", func(c code, n ast.Node, _ []ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		st, ok := c.TypesInfo.TypeOf(lit).Underlying().(*types.Struct)
		if !ok || len(lit.Elts) == 0 {
			return true
		}
		if _, keyed := lit.Elts[0].(*ast.KeyValueExpr); !keyed {
			c.Begin(n)
			for i, e := range lit.Elts {
				c.Before(e, st.Field(i).Name()+": ")
			}

			return true
		}
		given := map[string]ast.Expr{}
		for _, e := range lit.Elts {
			pair := e.(*ast.KeyValueExpr)
			given[pair.Key.(*ast.Ident).Name] = pair.Value
		}
		values := make([]string, st.NumFields())
		for i := range values {
			if e := given[st.Field(i).Name()]; e != nil {
				values[i] = c.Text(e)
			} else {
				values[i] = "*new(" + c.Spell(n, st.Field(i).Type()) + ")"
			}
		}
		c.Begin(n)
		c.Swap(n, lit.Lbrace+1, lit.Rbrace, strings.Join(values, ", "))

		return false
	}},
	{Promoted, func(c code, n ast.Node, _ []ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		of := c.TypesInfo.TypeOf(lit)
		if _, ok := of.Underlying().(*types.Struct); !ok {
			return true
		}
		for _, e := range lit.Elts {
			pair, ok := e.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			field, _ := c.TypesInfo.Uses[pair.Key.(*ast.Ident)].(*types.Var)
			inner, ok := pair.Value.(*ast.CompositeLit)
			if !ok || !field.Embedded() || len(inner.Elts) == 0 || slices.ContainsFunc(inner.Elts, func(e ast.Expr) bool {
				pair, ok := e.(*ast.KeyValueExpr)
				if !ok {
					return true
				}
				// The struct around it may have a field of the name too.
				name := pair.Key.(*ast.Ident)
				promoted, _, _ := types.LookupFieldOrMethod(of, true, c.Types, name.Name)

				return promoted != c.TypesInfo.Uses[name]
			}) {
				continue
			}
			last := inner.Elts[len(inner.Elts)-1].End()
			// Each line stays where it is, for internal/correct.
			if c.Fset.Position(last).Line != c.Fset.Position(inner.End()).Line {
				continue
			}
			c.Begin(n)
			c.Swap(n, pair.Pos(), inner.Lbrace+1, "")
			c.Swap(n, last, inner.End(), "")
		}

		return true
	}},
	{"list literals with indexes", func(c code, n ast.Node, _ []ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok {
			switch c.TypesInfo.TypeOf(lit).Underlying().(type) {
			case *types.Slice, *types.Array:
				c.Begin(n)
				for i, e := range lit.Elts {
					c.Before(e, strconv.Itoa(i)+": ")
				}
			}
		}

		return true
	}},
	{"empty literals", func(c code, n ast.Node, _ []ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if ok && len(lit.Elts) > 0 && c.Site%3 < 2 {
			c.Begin(n)
			c.Swap(n, lit.Lbrace+1, lit.Rbrace, "")

			return false
		}
		c.Site++

		return true
	}},
	{"elements without their type", func(c code, n ast.Node, _ []ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok {
			for _, e := range lit.Elts {
				if pair, ok := e.(*ast.KeyValueExpr); ok {
					e = pair.Value
				}
				if inner, ok := e.(*ast.CompositeLit); ok && inner.Type != nil {
					c.Begin(e)
					c.Swap(e, inner.Type.Pos(), inner.Type.End(), "")
				}
			}
		}

		return true
	}},
	{Alias, func(c code, n ast.Node, up []ast.Node) bool { return c.typeName(n, up, "type %s = %s") }},
	{AliasInside, code.innerName},
	{"types defined by another", func(c code, n ast.Node, _ []ast.Node) bool {
		if spec, ok := n.(*ast.TypeSpec); ok && spec.TypeParams == nil && !spec.Assign.IsValid() {
			c.Begin(n)
			c.Before(spec.Type, "odd"+spec.Name.Name+"; type odd"+spec.Name.Name+" ")
		}

		return true
	}},
	{"imports into the file", func(c code, n ast.Node, _ []ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			if strings.HasPrefix(n.Path.Value, `"go.laravel.com`) {
				c.Begin(c.File(n))
				c.Swap(n, n.Pos(), n.Path.Pos(), ". ")
			}
		case *ast.SelectorExpr:
			id, _ := n.X.(*ast.Ident)
			if name, ok := c.TypesInfo.Uses[id].(*types.PkgName); ok && strings.HasPrefix(name.Imported().Path(), "go.laravel.com") {
				c.Begin(n)
				c.Swap(n, n.Pos(), n.Sel.Pos(), "")
			}
		}

		return true
	}},
	{"generic functions", func(c code, n ast.Node, _ []ast.Node) bool {
		decl, ok := n.(*ast.FuncDecl)
		if ok && decl.Type.TypeParams == nil && decl.Name.Name != "init" && decl.Name.Name != "main" {
			c.Begin(n)
			c.After(decl.Name, "[OddT any]")
			c.uses(decl.Name, func(*ast.Ident) string { return "[int]" })
		}

		return true
	}},
	{"local types with a type parameter", func(c code, n ast.Node, _ []ast.Node) bool {
		decl, ok := n.(*ast.FuncDecl)
		if !ok || decl.Recv != nil || decl.Body == nil || decl.Type.TypeParams != nil {
			return true
		}
		var local []*ast.StructType
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			if st, ok := n.(*ast.StructType); ok && len(st.Fields.List) > 0 {
				local = append(local, st)
			}

			return true
		})
		if len(local) == 0 {
			return true
		}
		c.Begin(n)
		c.Replace(decl.Name, "_[OddT any]")
		for _, st := range local {
			c.Replace(st.Fields.List[0].Type, "OddT")
		}

		return true
	}},
	{"generic types", func(c code, n ast.Node, _ []ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok || spec.TypeParams != nil {
			return true
		}
		inside := func(id *ast.Ident) bool {
			if spec.Pos() <= id.Pos() && id.Pos() < spec.End() {
				return true
			}

			return slices.ContainsFunc(c.File(id).Decls, func(d ast.Decl) bool {
				method, ok := d.(*ast.FuncDecl)

				return ok && method.Recv != nil && d.Pos() <= id.Pos() && id.Pos() < d.End() && c.receives(method, spec.Name)
			})
		}
		c.Begin(n)
		c.After(spec.Name, "[OddT any]")
		c.uses(spec.Name, func(id *ast.Ident) string {
			if inside(id) {
				return "[OddT]"
			}

			return "[int]"
		})

		return true
	}},
	{"parameters of a type parameter", func(c code, n ast.Node, _ []ast.Node) bool {
		decl, ok := n.(*ast.FuncDecl)
		if !ok || decl.Type.TypeParams != nil || decl.Name.Name == "init" || decl.Name.Name == "main" {
			return !ok
		}
		var params []string
		c.Begin(n)
		for i, field := range decl.Type.Params.List {
			if _, variadic := field.Type.(*ast.Ellipsis); variadic {
				continue
			}
			params = append(params, fmt.Sprintf("OddT%d interface { %s }", i, c.Text(field.Type)))
			c.Replace(field.Type, fmt.Sprintf("OddT%d", i))
		}
		if len(params) > 0 {
			c.After(decl.Name, "["+strings.Join(params, ", ")+"]")
		}

		return true
	}},
	{"functions in variables", func(c code, n ast.Node, _ []ast.Node) bool {
		if decl, ok := n.(*ast.FuncDecl); ok && decl.Recv == nil && decl.Body != nil {
			c.Begin(n)
			c.Swap(n, decl.Pos(), decl.Name.End(), "var "+decl.Name.Name+" = func")
		}

		return true
	}},
	{"bodies in init", func(c code, n ast.Node, _ []ast.Node) bool {
		decl, ok := n.(*ast.FuncDecl)
		if !ok || decl.Recv != nil || decl.Body == nil || decl.Type.Results != nil {
			return true
		}
		vars := ""
		for _, field := range decl.Type.Params.List {
			for _, name := range field.Names {
				vars += "var " + name.Name + " " + c.Text(field.Type) + "; "
			}
		}
		c.Begin(n)
		c.Swap(n, decl.Name.Pos(), decl.Body.Lbrace+1, "init() { "+vars)

		return true
	}},
	{"recursive types", func(c code, n ast.Node, _ []ast.Node) bool {
		if spec, ok := n.(*ast.TypeSpec); ok && spec.TypeParams == nil {
			if st, ok := spec.Type.(*ast.StructType); ok {
				c.Begin(n)
				field := []string{"*%s; ", "Odd *%s; ", "Odd []%s; ", "Odd map[string]*%s; "}[c.Site%4]
				c.Swap(st, st.Fields.Opening+1, st.Fields.Opening+1, fmt.Sprintf(field, spec.Name.Name))
			}
		}

		return true
	}},
	{"no fields", func(c code, n ast.Node, _ []ast.Node) bool {
		if st, ok := n.(*ast.StructType); ok && st.Fields.NumFields() > 0 {
			c.Begin(n)
			c.Swap(n, st.Fields.Opening+1, st.Fields.Closing, "")
			return false
		}

		return true
	}},
	{"blank names", func(c code, n ast.Node, _ []ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			c.Begin(n)
			c.Replace(n.Name, "_")
		case *ast.TypeSpec:
			c.Begin(n)
			c.Replace(n.Name, "_")
		case *ast.StructType:
			for _, field := range n.Fields.List {
				for _, name := range field.Names {
					c.Begin(name)
					c.Replace(name, "_")
				}
			}
		}

		return true
	}},
}, blocks(), values(), forms())

// blocks gives the changes that put the statements of a function somewhere
// else.
func blocks() (all []Change) {
	for _, block := range []struct{ name, open, close string }{
		{"bodies in a closure", "%s func() %s {", "}()"},
		{"bodies in a goroutine", "go func() {", "}()"},
		{"bodies in a deferred call", "defer func() {", "}()"},
		{"bodies after a goto", "goto odd; odd: {", "}"},
		{"bodies in a select", "select { default: ", "}"},
		{"bodies in a switch", "switch { default: ", "}"},
		{"bodies in a type switch", "switch any(nil).(type) { default: ", "}"},
		{"bodies in a loop", "for range 1 {", "}"},
		{"bodies after a statement", "if false { }; var _ = 0; ", ""},
		{"bodies in a branch", "if true {", "} else { for {} }"},
	} {
		all = append(all, Change{block.name, func(c code, n ast.Node, _ []ast.Node) bool {
			return c.body(n, func(typ *ast.FuncType, body *ast.BlockStmt) {
				open, results, start := block.open, "", ""
				if typ.Results != nil {
					results, start = c.Text(typ.Results), "return"
				}
				if strings.Contains(open, "%s") {
					open = fmt.Sprintf(open, start, results)
				}
				c.Swap(body, body.Lbrace+1, body.Lbrace+1, " "+open)
				c.Swap(body, body.Rbrace, body.Rbrace, " "+block.close)
			}) || true
		}})
	}

	return all
}

// values gives the changes that write other values, tags, and types. Each has
// a list of them, and starts it at another place, so that a place gets several
// ones in all.
func values() (all []Change) {
	var (
		texts   = []string{``, ` `, `/`, `.`, `,`, `{`, `}`, `{}`, `{$}`, `%`, `=`, `*`, `->`, `a.b.c`, `/{a?}/{a...}`, `\xff`, `:`, `"`, `(`, `\n`, `世`, `0`}
		numbers = []string{"0", "-1", "1", "1 << 30", "'a'", "7.0", "(1 - 1)"}
		odd     = []string{"nil", "struct{}{}", "oddFunc(nil)", "oddSlice{}", "&oddStruct{}", "oddMap{}", "oddPointer(nil)", "make(chan int)", "[0]int{}", "1i", "func() {}", `"odd"`, "'a'", "error(nil)", "&[]any{nil}[0]"}
		fields  = []string{"func()", "chan int", "[0]int", "any", "error", "*int", "struct{}", "oddPointer", "complex64", "oddFunc", "oddSlice", "oddMap", "oddStruct", "*oddStruct", "**string", "[]byte"}
		// A function has one of these results, and a body that returns it.
		results = []string{` {}`, ` map[string]int { return map[string]int{"a": 1} }`, ` (int, error) { return 1, nil }`, ` []int { return []int{0: 1} }`, ` oddStruct { return oddStruct{} }`, ` *oddFunc { return nil }`, ` string { return "a" }`}
	)
	for start := range 5 {
		all = append(all, Change{fmt.Sprintf("other texts %d", start), func(c code, n ast.Node, up []ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || !c.isValue(lit, up) {
				_, isImport := n.(*ast.ImportSpec)

				return !isImport
			}
			c.Begin(n)
			c.Replace(n, `"`+strings.ReplaceAll(pick(texts, c.Site+5*start), `"`, `\"`)+`"`)

			return true
		}})
	}
	for start := range 3 {
		all = append(all, Change{fmt.Sprintf("other numbers %d", start), func(c code, n ast.Node, up []ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind != token.STRING && c.isValue(lit, up) {
				c.Begin(n)
				c.Replace(n, pick(numbers, c.Site+3*start))
			}

			return true
		}})
		all = append(all, Change{fmt.Sprintf("other tags %d", start), func(c code, n ast.Node, _ []ast.Node) bool {
			field, ok := n.(*ast.Field)
			if !ok || field.Tag == nil {
				return true
			}
			tag, err := strconv.Unquote(field.Tag.Value)
			if err != nil {
				return true
			}
			c.Begin(field.Tag)
			c.Replace(field.Tag, strconv.Quote(cut(tag, c.Site+3*start)))

			return true
		}})
		all = append(all, Change{fmt.Sprintf("other arguments %d", start), func(c code, n ast.Node, _ []ast.Node) bool {
			return c.arguments(n, func(e ast.Expr, t types.Type) {
				if types.IsInterface(t) {
					c.Replace(e, pick(odd, c.Site+5*start))
				}
			})
		}})
		all = append(all, Change{fmt.Sprintf("other fields %d", start), func(c code, n ast.Node, _ []ast.Node) bool {
			if st, ok := n.(*ast.StructType); ok {
				for _, field := range st.Fields.List {
					if len(field.Names) > 0 {
						c.Begin(field.Type)
						c.Replace(field.Type, pick(fields, c.Site+6*start))
					}
				}
			}

			return true
		}})
	}
	for start := range 6 {
		all = append(all, Change{fmt.Sprintf("other results %d", start), func(c code, n ast.Node, _ []ast.Node) bool {
			decl, ok := n.(*ast.FuncDecl)
			if !ok || decl.Body == nil {
				return true
			}
			result := results[(c.Site/2+start)%len(results)]
			if c.Site%2 == start%2 {
				c.Site++
				return false
			}
			c.Begin(n)
			c.Swap(n, decl.Type.Params.End(), decl.Body.End(), result)

			return false
		}})
	}

	return all
}

// forms gives the changes that write an expression in another form.
func forms() (all []Change) {
	written := []struct{ open, close string }{
		{"[]%s{", "}[0]"},
		{"struct{ odd %s }{", "}.odd"},
		{"func() %s { return ", " }()"},
		{"*(&[]%s{", "}[0])"},
		{"map[int]%s{0: ", "}[0]"},
		{"any(", ").(%s)"},
		{"(%s)(", ")"},
		{"<-make(chan %s, len([]any{", "}))"},
	}
	for start := range 3 {
		form := func(c code, e ast.Expr, t types.Type) {
			w, name := written[(c.Site+3*start)%len(written)], c.Spell(e, t)
			c.Before(e, strings.ReplaceAll(w.open, "%s", name))
			c.After(e, strings.ReplaceAll(w.close, "%s", name))
		}
		all = append(all, Change{fmt.Sprintf("arguments in another form %d", start), func(c code, n ast.Node, _ []ast.Node) bool {
			return c.arguments(n, func(e ast.Expr, t types.Type) { form(c, e, t) })
		}})
		all = append(all, Change{fmt.Sprintf("receivers in another form %d", start), func(c code, n ast.Node, _ []ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && c.TypesInfo.Selections[sel] != nil {
				c.Begin(n)
				form(c, sel.X, c.TypesInfo.TypeOf(sel.X))
			}

			return true
		}})
	}

	return all
}

func pick(list []string, i int) string { return list[i%len(list)] }

// cut gives a tag whose values end early, or have a part too many.
func cut(tag string, i int) string {
	var pairs []string
	for _, key := range []string{"model", "db", "json", "search", "transform", "queue"} {
		value, ok := reflect.StructTag(tag).Lookup(key)
		if !ok {
			continue
		}
		at := strings.IndexAny(value, ",=:.")
		if at < 0 {
			at = len(value) - 1
		}
		last := strings.LastIndexAny(value, ",=:.")
		value = []string{
			"", ",", value + ",", value + "=", value[:max(at, 0)], value[:at+1], value[at+1:], value[:last+1],
			value + "," + value, "," + value, "=", value + ".", value + ",embed", value + ",string,omitempty", "-,", ".",
		}[i%16]
		pairs = append(pairs, key+":"+strconv.Quote(value))
	}

	return strings.Join(pairs, " ")
}

// call gives a node that calls a function, and the function's type.
func (c code) call(n ast.Node) (*ast.CallExpr, *types.Signature) {
	call, ok := n.(*ast.CallExpr)
	if !ok || c.TypesInfo.Types[call.Fun].IsType() || c.TypesInfo.Types[call.Fun].IsBuiltin() {
		return nil, nil
	}
	sig, _ := c.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature)

	return call, sig
}

// instance writes the type arguments that a call infers.
func (c code) instance(call *ast.CallExpr) string {
	var id *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		id = fun
	case *ast.SelectorExpr:
		id = fun.Sel
	}
	instance, ok := c.TypesInfo.Instances[id]
	if !ok {
		return ""
	}

	return "[" + c.SpellAll(call, slices.Collect(instance.TypeArgs.Types())) + "]"
}

// pair gives the arguments of a call through a call with as many results.
// receiver is the type of one that comes before them.
func (c code) pair(call *ast.CallExpr, sig *types.Signature, receiver types.Type) {
	var ts []types.Type
	if receiver != nil {
		ts = append(ts, receiver)
	}
	for i := range call.Args {
		ts = append(ts, parameter(sig, i))
	}
	if len(ts) < 2 || len(ts) > 5 || call.Ellipsis.IsValid() {
		return
	}
	open := fmt.Sprintf("odd%d[%s](", len(ts), c.SpellAll(call, ts))
	if receiver != nil {
		c.Swap(call, call.Lparen+1, call.Lparen+1, open)
	} else {
		c.Before(call.Args[0], open)
	}
	if len(call.Args) > 0 {
		c.After(call.Args[len(call.Args)-1], ")")
	}
}

// methodExpression writes x.M(a) as T.M(x, a), or as T.M(odd2(x, a)).
func (c code) methodExpression(n ast.Node, paired bool) bool {
	call, sig := c.call(n)
	if sig == nil {
		return true
	}
	fun := ast.Unparen(call.Fun)
	arguments := ""
	switch index := fun.(type) {
	case *ast.IndexExpr:
		fun, arguments = ast.Unparen(index.X), "["+c.Text(index.Index)+"]"
	default:
		arguments = c.instance(call)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || c.TypesInfo.Selections[sel] == nil || c.TypesInfo.Selections[sel].Kind() != types.MethodVal {
		return true
	}
	receiver, address := c.TypesInfo.TypeOf(sel.X), ""
	method := c.TypesInfo.Selections[sel].Obj().(*types.Func)
	_, takes := types.Unalias(method.Signature().Recv().Type()).(*types.Pointer)
	if _, pointer := receiver.Underlying().(*types.Pointer); takes && !pointer {
		receiver, address = types.NewPointer(receiver), "&"
	}
	c.Begin(n)
	open, comma, end := "", "", ""
	if len(call.Args) > 0 {
		comma = ", "
		if n := len(call.Args) + 1; paired && n <= 5 && !call.Ellipsis.IsValid() {
			ts := []types.Type{receiver}
			for i := range call.Args {
				ts = append(ts, parameter(sig, i))
			}
			open, end = fmt.Sprintf("odd%d[%s](", n, c.SpellAll(call, ts)), ")"
		}
	}
	c.Before(n, "("+c.Spell(n, receiver)+")."+sel.Sel.Name+arguments+"("+open+address)
	c.Swap(n, sel.X.End(), call.Lparen+1, comma)
	if end != "" {
		c.After(call.Args[len(call.Args)-1], end)
	}

	return true
}

// arguments rewrites each argument of the calls.
func (c code) arguments(n ast.Node, write func(ast.Expr, types.Type)) bool {
	call, sig := c.call(n)
	if sig == nil || call.Ellipsis.IsValid() || len(call.Args) < sig.Params().Len()-1 {
		return true
	}
	for i, e := range call.Args {
		c.Begin(e)
		write(e, parameter(sig, i))
	}

	return true
}

// parameter is the type of the parameter that takes an argument.
func parameter(sig *types.Signature, i int) types.Type {
	if last := sig.Params().Len() - 1; sig.Variadic() && i >= last {
		return sig.Params().At(last).Type().(*types.Slice).Elem()
	}

	return sig.Params().At(min(i, sig.Params().Len()-1)).Type()
}

// several gives values to as many targets through one call.
func (c code) several(n ast.Node, targets, values []ast.Expr, ts []types.Type) {
	if len(targets) != len(values) || len(values) > 5 {
		return
	}
	c.Begin(n)
	if len(values) == 1 {
		c.After(targets[0], ", _")
		c.Before(values[0], "odd2["+c.Spell(n, ts[0])+", int](")
		c.After(values[0], ", 0)")

		return
	}
	c.Before(values[0], fmt.Sprintf("odd%d[%s](", len(values), c.SpellAll(n, ts)))
	c.After(values[len(values)-1], ")")
}

// pairs assigns the first of two values where a statement assigns one: what form gives for a
// variable of a type.
func (c code) pairs(n ast.Node, up []ast.Node, of, form string) bool {
	stmt, ok := n.(*ast.AssignStmt)
	if !ok || stmt.Tok != token.ASSIGN && stmt.Tok != token.DEFINE || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 || !inBlock(stmt, up) {
		return true
	}
	t := c.Spell(n, c.typesOf(stmt.Lhs)[0])
	name := fmt.Sprintf("odd%d", n.Pos())
	fill := func(text string, values ...any) string {
		return fmt.Sprintf(text, values[:strings.Count(text, "%s")]...)
	}
	c.Begin(n)
	c.Before(n, "var "+name+" "+fill(of, t)+"\n")
	c.After(stmt.Lhs[0], ", _")
	c.Swap(n, stmt.Rhs[0].Pos(), stmt.Rhs[0].End(), fill(form, name, t))

	return true
}

// body rewrites the body of a function.
func (c code) body(n ast.Node, write func(*ast.FuncType, *ast.BlockStmt)) bool {
	switch n := n.(type) {
	case *ast.FuncDecl:
		if n.Body != nil {
			c.Begin(n)
			write(n.Type, n.Body)

			return false
		}
	case *ast.FuncLit:
		c.Begin(n)
		write(n.Type, n.Body)

		return false
	}

	return true
}

// nameResults names the results of a function, if it has any.
func (c code) nameResults(typ *ast.FuncType) bool {
	if typ.Results == nil || len(typ.Results.List) == 0 {
		return false
	}
	var results []string
	for _, field := range typ.Results.List {
		for range max(len(field.Names), 1) {
			results = append(results, fmt.Sprintf("oddResult%d %s", len(results), c.Text(field.Type)))
		}
	}
	c.Replace(typ.Results, "("+strings.Join(results, ", ")+")")

	return true
}

// unname takes the names of parameters away.
func (c code) unname(fields []*ast.Field) {
	for _, field := range fields {
		if len(field.Names) > 0 {
			types := slices.Repeat([]string{c.Text(field.Type)}, len(field.Names))
			c.Replace(field, strings.Join(types, ", "))
		}
	}
}

// typeName writes a type's name through a declaration of its own.
func (c code) typeName(n ast.Node, up []ast.Node, declaration string) bool {
	e, ok := n.(ast.Expr)
	if !ok || !c.TypesInfo.Types[e].IsType() {
		return true
	}
	switch up[len(up)-1].(type) {
	case *ast.TypeSpec, *ast.FuncLit, *ast.FuncDecl:
		return true
	}
	if embedded(up) || c.local(n) || !declarable(n, up) {
		return true
	}
	// One line for several would move the lines after them, and with them the reports.
	if strings.Contains(c.Text(n), "\n") {
		return true
	}
	name := fmt.Sprintf("oddType_%d", n.Pos())
	c.Begin(n)
	c.Replace(n, name)
	c.Declare(n, fmt.Sprintf(declaration, name, c.Text(n)))

	return false
}

// local says whether a type names one that a function declares, or a type parameter, which a
// declaration at the end of the file can't.
func (c code) local(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			name, ok := c.TypesInfo.Uses[id].(*types.TypeName)
			found = found || ok && name.Parent() != types.Universe && name.Parent() != name.Pkg().Scope()
		}

		return !found
	})

	return found
}

// declarable says whether a declaration can give what stands for a type a name, and the name
// can stand there. It can't for a generic type without its arguments, the rest of a method
// in an interface, a part of a constraint, the ... of a parameter, or a [...] array. A
// literal of a type with a name needs parentheses in the head of a statement.
func declarable(n ast.Node, up []ast.Node) bool {
	switch n := n.(type) {
	case *ast.Ellipsis, *ast.UnaryExpr, *ast.BinaryExpr:
		return false
	case *ast.ArrayType:
		if _, counted := n.Len.(*ast.Ellipsis); counted {
			return false
		}
	case *ast.FuncType:
		if !n.Func.IsValid() {
			return false
		}
	}
	switch parent := up[len(up)-1].(type) {
	case *ast.SelectorExpr:
		return parent.Sel != n
	case *ast.IndexExpr:
		return parent.X != n
	case *ast.IndexListExpr:
		return parent.X != n
	case *ast.CompositeLit:
		return parent.Type != n || !inHead(up)
	}

	return true
}

// inHead says whether the last of up is in the head of a statement, such as what a range
// goes over, where the { of a literal would begin the body.
func inHead(up []ast.Node) bool {
	for _, n := range slices.Backward(up) {
		switch n.(type) {
		case *ast.RangeStmt, *ast.ForStmt, *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
			return true
		case *ast.BlockStmt, *ast.CaseClause, *ast.CallExpr, *ast.ParenExpr:
			return false
		}
	}

	return false
}

// embedded says whether a type is that of an embedded field, or in it, which has the name of
// its type.
func embedded(up []ast.Node) bool {
	for i, n := range slices.Backward(up) {
		field, ok := n.(*ast.Field)
		if !ok {
			continue
		}
		_, inStruct := up[i-2].(*ast.StructType)

		return inStruct && len(field.Names) == 0
	}

	return false
}

// innerName writes each name of a type of a package through an alias, wherever it stands:
// behind a pointer, in a slice, or alone. A generic type has one with its type arguments, in
// which each name goes through an alias of its own.
func (c code) innerName(n ast.Node, up []ast.Node) bool {
	if c.typeNamed(n) == nil || embedded(up) || c.local(n) || !declarable(n, up) {
		return true
	}
	// As in typeName, one line for several would move the reports.
	if strings.Contains(c.Text(n), "\n") {
		return true
	}
	c.Begin(n)
	c.Replace(n, c.nested(n, up))

	return false
}

// typeNamed gives the name of the type that n is, with its type arguments or without. It
// gives nil for any other node, and for a type that Go declares, such as string.
func (c code) typeNamed(n ast.Node) *types.TypeName {
	switch index := n.(type) {
	case *ast.IndexExpr:
		n = index.X
	case *ast.IndexListExpr:
		n = index.X
	}
	if selector, ok := n.(*ast.SelectorExpr); ok {
		n = selector.Sel
	}
	id, ok := n.(*ast.Ident)
	if !ok {
		return nil
	}
	name, _ := c.TypesInfo.Uses[id].(*types.TypeName)
	if name == nil || name.Pkg() == nil {
		return nil
	}

	return name
}

// nested declares an alias for a type that typeNamed knows, and for each such type in its
// type arguments, and gives the name of the first.
func (c code) nested(n ast.Node, up []ast.Node) string {
	alias := fmt.Sprintf("odd%s_%d", c.typeNamed(n).Name(), n.Pos())
	var text strings.Builder
	source, from := c.Text(n), n.Pos()
	walk(n, up, func(inner ast.Node, up []ast.Node) bool {
		if inner == n || c.typeNamed(inner) == nil || embedded(up) || !declarable(inner, up) {
			return true
		}
		text.WriteString(source[from-n.Pos() : inner.Pos()-n.Pos()])
		text.WriteString(c.nested(inner, up))
		from = inner.End()

		return false
	})
	text.WriteString(source[from-n.Pos():])
	c.Declare(n, "type "+alias+" = "+text.String())

	return alias
}

// uses rewrites each use of what an identifier declares.
func (c code) uses(declared *ast.Ident, after func(*ast.Ident) string) {
	obj := c.TypesInfo.Defs[declared]
	for _, f := range c.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && obj != nil && c.TypesInfo.Uses[id] == obj {
				c.After(id, after(id))
			}

			return true
		})
	}
}

// receives says whether a method is one of a type.
func (c code) receives(method *ast.FuncDecl, name *ast.Ident) bool {
	found := false
	ast.Inspect(method.Recv, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		found = found || ok && c.TypesInfo.Uses[id] == c.TypesInfo.Defs[name]

		return !found
	})

	return found
}

// function is the type of the function around a node.
func (c code) function(up []ast.Node) *types.Signature {
	for _, n := range slices.Backward(up) {
		switch n := n.(type) {
		case *ast.FuncLit:
			return c.TypesInfo.TypeOf(n).(*types.Signature)
		case *ast.FuncDecl:
			return c.TypesInfo.Defs[n.Name].Type().(*types.Signature)
		}
	}

	return nil
}

// isValue says whether an expression has a value of its own, as the key of a
// struct's field has not.
func (c code) isValue(e ast.Expr, up []ast.Node) bool {
	if tv, ok := c.TypesInfo.Types[e]; !ok || tv.IsType() || tv.IsVoid() || tv.IsBuiltin() {
		return false
	}
	switch parent := up[len(up)-1].(type) {
	case *ast.KeyValueExpr:
		lit, elided := e.(*ast.CompositeLit)

		return (parent.Value == e || !isField(c, e)) && (!elided || lit.Type != nil)
	case *ast.Field, *ast.ImportSpec:
		return false
	case *ast.CompositeLit:
		lit, elided := e.(*ast.CompositeLit)

		return !elided || lit.Type != nil
	}

	return true
}

func isField(c code, e ast.Expr) bool {
	id, _ := e.(*ast.Ident)
	v, ok := c.TypesInfo.Uses[id].(*types.Var)

	return ok && v.IsField()
}

func (c code) typesOf(es []ast.Expr) []types.Type {
	ts := make([]types.Type, len(es))
	for i, e := range es {
		if ts[i] = c.TypesInfo.TypeOf(e); ts[i] == nil {
			ts[i] = types.Typ[types.Int]
		}
	}

	return ts
}

func typesIn(tuple *types.Tuple) (ts []types.Type) {
	for v := range tuple.Variables() {
		ts = append(ts, v.Type())
	}

	return ts
}

func exprs[E ast.Expr](list []E) []ast.Expr {
	es := make([]ast.Expr, len(list))
	for i, e := range list {
		es[i] = e
	}

	return es
}

// isBody says whether the function type below up has a body.
func isBody(up []ast.Node) bool {
	switch n := up[len(up)-1].(type) {
	case *ast.FuncLit:
		return true
	case *ast.FuncDecl:
		return n.Body != nil
	}

	return false
}

// inBlock says whether a statement is one of a list.
func inBlock(stmt ast.Stmt, up []ast.Node) bool {
	switch n := up[len(up)-1].(type) {
	case *ast.BlockStmt:
		return true
	case *ast.CaseClause:
		return slices.Contains(n.Body, stmt)
	}

	return false
}

// walk visits the nodes below a node, each with those around it.
func walk(n ast.Node, up []ast.Node, visit func(ast.Node, []ast.Node) bool) {
	if len(up) > 0 && !visit(n, up) {
		return
	}
	up = append(slices.Clip(up), n)
	ast.Inspect(n, func(inner ast.Node) bool {
		if inner == nil || inner == n {
			return inner == n
		}
		walk(inner, up, visit)

		return false
	})
}
