// Package each reports the rule.Each that validation.For panics on, since it
// is given to a field that holds no items, such as a string. Line numbers are
// those of go.laravel.com v0.4.0.
package each

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

const (
	request  = "(*go.laravel.com/web.Request)."
	rulePath = "go.laravel.com/validation/rule"
)

// targets are the exported functions that hand the rules they are given to
// forTarget (validation/for.go:52), and the place of the form in the
// arguments. The rules of each field follow it. TestTargetsAreTheFrameworks
// reads the framework's source for them.
var targets = map[string]int{
	"go.laravel.com/validation.For":      0,
	"go.laravel.com/validation.Validate": 1,
	request + "ValidateInto":             0,
	request + "ValidateIntoBag":          1,
	request + "QueryInto":                0,
}

// Run reports each rule.Each, written in a call that takes a form's rules,
// whose field the framework is known to refuse.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		at, ok := targets[fn.Origin().FullName()]
		if !ok || at >= len(call.Args) {
			return
		}
		c := check{pass: pass}
		if !c.readTarget(call.Args[at]) {
			return
		}
		for _, arg := range call.Args[at+1:] {
			c.field(arg)
		}
	})
}

// A check is of the rules given with one form.
type check struct {
	pass *analysis.Pass
	// root is the variable that is the form, or that points to it.
	root *types.Var
	// form is the form's type, a struct.
	form types.Type
}

// readTarget reads the pointer to the form: a variable, or a variable's
// address. It reports false for any other, and for a form whose type isn't
// known, or whose name isn't.
func (c *check) readTarget(e ast.Expr) bool {
	pointer, ok := c.pass.TypesInfo.TypeOf(e).Underlying().(*types.Pointer)
	if !ok {
		return false
	}
	if x := addressed(e); x != nil {
		e = x
	}
	root, index := c.place(e)
	_, isStruct := pointer.Elem().Underlying().(*types.Struct)
	c.root, c.form = root, pointer.Elem()

	return root != nil && len(index) == 0 && isStruct && spelled(c.form)
}

// place reads a chain of fields, such as f.Address.City: the variable that it
// starts from, and the way to the last field, through the embedded structs
// that the source leaves out. The variable is nil for any other expression,
// and for none.
func (c *check) place(e ast.Expr) (*types.Var, []int) {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := c.pass.TypesInfo.Uses[e].(*types.Var)
		return v, nil
	case *ast.SelectorExpr:
		if sel := c.pass.TypesInfo.Selections[e]; sel != nil {
			root, index := c.place(e.X)
			return root, slices.Concat(index, sel.Index())
		}
	}

	return nil, nil
}

// field checks one argument that holds the rules of a field.
func (c *check) field(e ast.Expr) {
	name, call := c.built(e)
	if name != "Field" {
		return
	}
	root, index := c.place(addressed(call.Args[0]))
	if root != c.root {
		return
	}
	path, t, ok := form.Resolve(c.form, index)
	// Two fields without a size may have one address, which For refuses first.
	if !ok || c.pass.TypesSizes.Sizeof(t) == 0 {
		return
	}
	c.rules(call.Args[1:], path, t)
}

// rules mirrors addFieldRules (validation/for.go:84), of the rules that the
// source gives to the field or the items at path, of type t. The framework
// panics at the first Each that it refuses. Each of the others is one that it
// refuses once that is fixed.
func (c *check) rules(list []ast.Expr, path string, t types.Type) {
	for _, e := range list {
		switch name, call := c.built(e); name {
		case "When":
			// The rules are dropped when the condition is false.
			if cond := c.pass.TypesInfo.Types[call.Args[0]].Value; cond == nil || constant.BoolVal(cond) {
				c.rules(call.Args[1:], path, t)
			}
		case "Message":
			// Message keeps an Each, and a When, and wraps the rules inside.
			c.rules(call.Args[:1], path, t)
		case "Each":
			item, refused := form.Item(t)
			switch {
			case refused && spelled(t):
				c.pass.ReportRangef(call, "rule.Each on %s.%s requires a slice, array, or map field, not %s", schema.TypeString(c.form), path, schema.TypeString(t))
			case item != nil:
				c.rules(call.Args, path+".*", item)
			}
		}
	}
}

// built returns the name and the call of the function of package rule that
// builds e, or "" when another expression does. Label and Invalid return a
// copy with the same rules.
func (c *check) built(e ast.Expr) (string, *ast.CallExpr) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return "", nil
	}
	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn == nil {
		return "", nil
	}
	switch fn.Origin().FullName() {
	case rulePath + ".Field", rulePath + ".Each", rulePath + ".When", rulePath + ".Message":
		return fn.Name(), call
	case "(" + rulePath + ".FieldRules).Label", "(" + rulePath + ".FieldRules).Invalid",
		"(" + rulePath + ".EachRule).Label", "(" + rulePath + ".EachRule).Invalid":
		return c.built(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	}

	return "", nil
}

// addressed returns x when e is &x, and nil otherwise.
func addressed(e ast.Expr) ast.Expr {
	if u, ok := ast.Unparen(e).(*ast.UnaryExpr); ok && u.Op == token.AND {
		return u.X
	}

	return nil
}

// spelled reports whether reflect's text of t is known. The compiler adds
// type arguments to the name of a type declared in a generic function.
func spelled(t types.Type) bool {
	return schema.TypeSpellable(t) && !schema.TypeMentionsLocal(t)
}
