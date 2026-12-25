package command

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// The framework counts the required arguments, gives the values in order, and
// reads Many on the last argument alone (command.go:755-768).

// An argument is one laravel.Argument that a literal shows. A part that it
// doesn't show is nil.
type argument struct {
	name string
	// required and many are what sets them, and whether that is known.
	required, many argumentSwitch
}

type argumentSwitch struct {
	// at is what sets it to true, or nil.
	at    ast.Expr
	known bool
}

// arguments reports what the framework reads otherwise than the list of fn, the
// Arguments method of a command, says: a Many that isn't on the last argument,
// and a required argument that a run may leave out, since an optional one comes
// before it. It reads a method that returns a literal and does nothing else.
func (c checker) arguments(fn *types.Func) {
	cursor, ok := c.declaration(fn)
	if !ok || c.inTest(fn) {
		return
	}
	body := cursor.Node().(*ast.FuncDecl).Body
	if body == nil || len(body.List) != 1 {
		return
	}
	result, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return
	}
	list, ok := result.Results[0].(*ast.CompositeLit)
	if !ok {
		return
	}
	var all []argument
	required, counted := 0, true
	for _, e := range list.Elts {
		// An index would change the order, which isn't read.
		if _, indexed := e.(*ast.KeyValueExpr); indexed {
			return
		}
		one := c.argumentOf(e)
		all = append(all, one)
		counted = counted && one.required.known
		if one.required.at != nil {
			required++
		}
	}
	for i, one := range all {
		if one.many.at != nil && i < len(all)-1 {
			c.once(one.many.at, "%s takes one value, not many, since the framework reads Many on the last argument alone: list it last, or remove Many", one.name)
		}
		// The first required values go to the arguments before it.
		if counted && one.required.at != nil && i >= required {
			c.once(one.required.at, "a run with too few arguments passes without %s, since the framework counts the required arguments and gives the values in order: list it before the optional ones", one.name)
		}
	}
}

// argumentOf reads the argument e. One that isn't a literal shows nothing.
func (c checker) argumentOf(e ast.Expr) argument {
	one := argument{name: "an argument"}
	literal, ok := e.(*ast.CompositeLit)
	if !ok {
		return one
	}
	one.required.known, one.many.known = true, true
	for i, element := range literal.Elts {
		name, value := "", element
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			name, value = keyed.Key.(*ast.Ident).Name, keyed.Value
		} else {
			// Name, Description, Required, and Many, in that order.
			name = []string{"Name", "Description", "Required", "Many"}[i]
		}
		given := c.TypesInfo.Types[value].Value
		switch name {
		case "Name":
			one.name = argumentName(given, one.name)
		case "Required":
			one.required = argumentSet(value, given)
		case "Many":
			one.many = argumentSet(value, given)
		}
	}

	return one
}

func argumentName(value constant.Value, otherwise string) string {
	if value == nil || constant.StringVal(value) == "" {
		return otherwise
	}

	return constant.StringVal(value)
}

func argumentSet(at ast.Expr, value constant.Value) argumentSwitch {
	if value == nil {
		return argumentSwitch{}
	}
	if !constant.BoolVal(value) {
		at = nil
	}

	return argumentSwitch{at, true}
}
