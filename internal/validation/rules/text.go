package rules

import (
	"go/ast"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// A textRule is what a rule of package rule reads a field's value as.
type textRule uint8

const (
	// textOnly reads a string only, with stringValue
	// (validation/rule/text.go:311).
	textOnly textRule = iota + 1
	// textOrNumber reads a number as it was submitted too, with textOf (:326).
	textOrNumber
)

// textRules are the functions and variables of package rule that read text in
// the field. TestTextRulesAreTheFrameworks reads the framework's source for
// them.
var textRules = map[string]textRule{
	"ASCII":           textOnly,
	"Alpha":           textOrNumber,
	"AlphaDash":       textOrNumber,
	"AlphaNum":        textOrNumber,
	"Base64":          textOnly,
	"DigitsBetween":   textOrNumber,
	"Digits":          textOrNumber,
	"DoesntEndWith":   textOrNumber,
	"DoesntStartWith": textOrNumber,
	"Email":           textOnly,
	"EndsWith":        textOrNumber,
	"HexColor":        textOrNumber,
	"Lowercase":       textOnly,
	"MaxDigits":       textOrNumber,
	"MinDigits":       textOrNumber,
	"NotRegex":        textOrNumber,
	"Regex":           textOrNumber,
	"StartsWith":      textOrNumber,
	"String":          textOnly,
	"Timezone":        textOnly,
	"ULID":            textOrNumber,
	"URL":             textOnly,
	"URLSchemes":      textOnly,
	"Uppercase":       textOnly,
}

// text reports e, the rule of that name, when it reads text that field never
// holds. The rule isn't checked for a value that is missing, null, or blank, and
// fails for any other.
//
//declscope:shared // rules.go calls it for each rule
func (c *check) text(name string, e ast.Expr, field *form.Field) {
	rule, ok := textRules[name]
	if !ok || field == nil {
		return
	}
	value := form.Held(field.Type)
	if value == nil || !form.IsValue(value) || form.IsText(value) || rule == textOrNumber && form.IsNumber(value) {
		return
	}
	reason, fix := "it checks text, not %s", ""
	if rule == textOrNumber {
		reason = "it checks text or a number, not %s"
	}
	item, _ := form.Item(field.Type)
	if held := form.Held(item); held != nil && !isByte(held) && (form.IsText(held) || rule == textOrNumber && form.IsNumber(held)) {
		fix = eachFix
	}
	named := value
	if form.IsUpload(field.Type) {
		named = field.Type
	}
	if words := schema.TypeWords("rule.%s on %s.%s fails for every value"+because(reason, fix), name, c.form.Type, field.Path, named); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}
