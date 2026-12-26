package rules

import (
	"go/ast"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// collectionRules are the functions and variables of package rule that fail for
// a value that isn't a list or a map (validation/rule/size.go:725).
// TestCollectionRulesAreTheFrameworks reads the framework's source for them.
var collectionRules = map[string]bool{
	"AllowedKeys":   true,
	"Contains":      true,
	"DoesntContain": true,
	"List":          true,
	"RequiredKeys":  true,
}

// collection reports e, the rule of that name, when field never holds a list or
// a map. The rule isn't checked for a value that is missing, null, or blank, and
// fails for any other.
//
//declscope:shared // rules.go calls it for each rule
func (c *check) collection(name string, e ast.Expr, field *form.Field) {
	if !collectionRules[name] || field == nil {
		return
	}
	value := form.Held(field.Type)
	if value == nil || !form.IsScalar(value) {
		return
	}
	if words := schema.TypeWords("rule.%s on %s.%s fails for every value, since it checks a list or a map, not %s", name, c.form.Type, field.Path, value); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}
