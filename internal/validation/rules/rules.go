// Package rules reads the rules that a call gives with a form, and reports
// what validation.For panics on among them: a field pointer that isn't of a
// field that input can name, and a rule.Each on a field that holds no items,
// such as a string. It also reports a database rule, such as rule.Exists, on
// a field that the rule can't compare with a column, such as a list, which
// fails for every value. Line numbers are those of go.laravel.com v0.5.0.
package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

const (
	request   = "(*go.laravel.com/web.Request)."
	rulePath  = "go.laravel.com/validation/rule"
	modelPath = "go.laravel.com/model"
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

// comparisons are the functions of package rule that take a pointer to
// another field, which validation.For looks up as it does the field's own
// (validation/for.go:105). TestComparisonsAreTheFrameworks reads the
// framework's source for them.
var comparisons = map[string]bool{
	"After":         true,
	"AfterOrEqual":  true,
	"Before":        true,
	"BeforeOrEqual": true,
	"DateEquals":    true,
	"Different":     true,
	"GT":            true,
	"GTE":           true,
	"LT":            true,
	"LTE":           true,
	"Same":          true,
}

// copies are the methods that return a copy of what they are called on, with
// the same field pointer and rules, or for a database rule the same table and
// column. None changes the value that a database rule compares, so a chain of
// them is read as the call that it starts with. TestCopiesAreTheFrameworks
// reads the framework's source for them.
var copies = map[string]bool{
	"(" + rulePath + ".Check).Message":             true,
	"(" + rulePath + ".EachRule).Invalid":          true,
	"(" + rulePath + ".EachRule).Label":            true,
	"(" + rulePath + ".ExistsRule).Message":        true,
	"(" + rulePath + ".ExistsRule).Where":          true,
	"(" + rulePath + ".ExistsRule).WhereGroup":     true,
	"(" + rulePath + ".FieldRules).Invalid":        true,
	"(" + rulePath + ".FieldRules).Label":          true,
	"(" + rulePath + ".UniqueRule).Ignore":         true,
	"(" + rulePath + ".UniqueRule).IgnoreCase":     true,
	"(" + rulePath + ".UniqueRule).Message":        true,
	"(" + rulePath + ".UniqueRule).Where":          true,
	"(" + rulePath + ".UniqueRule).WhereGroup":     true,
	"(" + modelPath + ".ExistsRule[T]).Message":    true,
	"(" + modelPath + ".ExistsRule[T]).Where":      true,
	"(" + modelPath + ".ExistsRule[T]).WhereGroup": true,
	"(" + modelPath + ".UniqueRule[T]).Ignore":     true,
	"(" + modelPath + ".UniqueRule[T]).IgnoreCase": true,
	"(" + modelPath + ".UniqueRule[T]).Message":    true,
	"(" + modelPath + ".UniqueRule[T]).Where":      true,
	"(" + modelPath + ".UniqueRule[T]).WhereGroup": true,
}

// Run reports each field pointer and each rule.Each, written in a call that
// takes a form's rules, that the framework is known to refuse, and each
// database rule there that is known to fail for every value.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		at, ok := targets[fn.Origin().FullName()]
		args := entry.Args(pass.TypesInfo, call)
		if !ok || at >= len(args) {
			return
		}
		c := check{pass: pass}
		if !c.readTarget(args[at]) {
			return
		}
		for _, arg := range args[at+1:] {
			if name, field := c.built(arg); name == "Field" {
				c.rules(field.Args[1:], c.pointer(field.Args[0]))
			}
		}
	})
}

// A check is of the rules given with one form.
type check struct {
	pass *analysis.Pass
	form form.Target
}

// readTarget reads the pointer to the form. It reports false when the form's
// type isn't known, or isn't a struct.
func (c *check) readTarget(e ast.Expr) bool {
	pointer, ok := c.pass.TypesInfo.TypeOf(e).Underlying().(*types.Pointer)
	if !ok {
		return false
	}
	x := addressed(e)
	if x != nil {
		e = x
	}
	root, index := c.place(e)
	if len(index) > 0 {
		// The form is a part of the variable.
		root = nil
	}
	c.form = form.Target{Var: root, Value: root != nil && x != nil, Type: pointer.Elem()}
	_, isStruct := c.form.Type.Underlying().(*types.Struct)

	return isStruct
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

// pointer checks a field pointer, and returns the field when the framework is
// known to take the pointer, and nil otherwise.
func (c *check) pointer(e ast.Expr) *form.Field {
	root, index := c.place(addressed(e))
	if root == nil {
		return nil
	}
	field, refusal := c.form.Lookup(c.pass.TypesSizes, root, index)
	if refusal != "" {
		c.pass.ReportRangef(e, "%s", refusal)
	}

	return field
}

// rules mirrors addFieldRules (validation/for.go:84), of the rules that the
// source gives to field, which is nil when it isn't known. The framework
// panics at the first mistake. Each of the others is one that it panics on
// once that is fixed.
func (c *check) rules(list []ast.Expr, field *form.Field) {
	for _, e := range list {
		switch name, call := c.built(e); name {
		case "When":
			// The rules are dropped when the condition is false.
			if cond := c.pass.TypesInfo.Types[call.Args[0]].Value; cond == nil || constant.BoolVal(cond) {
				c.rules(call.Args[1:], field)
			}
		case "Message":
			// Message keeps the rule, and wraps those inside an Each or a When.
			c.rules(call.Args[:1], field)
		case "Each":
			// Whether the framework gets to the rules inside depends on the field.
			if field == nil {
				continue
			}
			item, refused := form.Item(field.Type)
			if !refused {
				c.rules(call.Args, &form.Field{Path: field.Path + ".*", Type: item})
				continue
			}
			if words := schema.TypeWords("rule.Each on %s.%s requires a slice, array, or map field, not %s", c.form.Type, field.Path, field.Type); words != "" {
				c.pass.ReportRangef(call, "%s", words)
			}
		case "Exists", "Unique":
			c.database("rule."+name, call, field)
		case "model.Exists", "model.Unique":
			c.database(name, call, field)
		default:
			if comparisons[name] {
				c.pointer(call.Args[0])
			}
		}
	}
}

// database reports the database rule that call builds when the framework never
// compares the value of field with a column (validation/rule/database.go:206,
// model/rule.go:279). It isn't checked for a value that is missing or null, and
// fails for any other, an empty list too.
func (c *check) database(name string, call *ast.CallExpr, field *form.Field) {
	if field == nil {
		return
	}
	if ok, known := form.Compares(field.Type); ok || !known {
		return
	}
	format := "%s on %s.%s fails for every value, without a query: it can't compare %s with a column"
	item, _ := form.Item(field.Type)
	if ok, _ := form.Compares(item); ok && !isByte(item) {
		format += "; use rule.Each to check each element"
		if name == "model.Unique" && len(call.Args) == 0 {
			// The rule takes the column from the last part of the element's
			// path, which is its index or key (model/rule.go:327).
			format += ", and name the column"
		}
	}
	if words := schema.TypeWords(format, name, c.form.Type, field.Path, field.Type); words != "" {
		c.pass.ReportRangef(call, "%s", words)
	}
}

// isByte reports whether t is a byte, whose list is one value to its user, such
// as a hash or a json.RawMessage. A lookup of each byte is no fix for that.
func isByte(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Kind() == types.Uint8
}

// built returns the name and the call of the function of package rule or
// model that builds e, with the package's name for model's, or "" when another
// expression does.
func (c *check) built(e ast.Expr) (string, *ast.CallExpr) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return "", nil
	}
	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn == nil {
		return "", nil
	}
	full := fn.Origin().FullName()
	if copies[full] {
		return c.built(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	}
	if name, ok := strings.CutPrefix(full, rulePath+"."); ok {
		return name, call
	}
	if name, ok := strings.CutPrefix(full, modelPath+"."); ok {
		return "model." + name, call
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
