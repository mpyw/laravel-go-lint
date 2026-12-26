package rules

import (
	"go/ast"
	"go/types"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// password reports e, a rule.Password, on a field whose value is never a string.
// It takes a string exactly, and no type that is made from one
// (validation/rule/password.go:117).
//
//declscope:shared // rules.go calls it for rule.Password
func (c *check) password(e ast.Expr, field *form.Field) {
	if field == nil {
		return
	}
	value := form.Held(field.Type)
	if value == nil || !form.IsValue(value) || types.Identical(value, types.Typ[types.String]) {
		return
	}
	fix := ""
	if form.IsText(value) && c.declares(field) && !inEach(field) && isBarePasswordType(field.Type) {
		fix = "declare " + field.Var.Name() + " as string"
	}
	if words := schema.TypeWords("rule.Password on %s.%s fails for every value"+because("it checks only a string, not %s", fix), c.form.Type, field.Path, article(value)); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// isBarePasswordType reports whether t is a type with a name and no methods, which a field can
// be declared without. A method may keep a password out of the logs, and a pointer or
// a Sometimes says that the field may be left out.
func isBarePasswordType(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && form.IsText(named) && types.NewMethodSet(types.NewPointer(named)).Len() == 0
}
