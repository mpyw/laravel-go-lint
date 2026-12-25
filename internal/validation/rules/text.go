// The checks of the rules that read text or a collection are a part of the walk
// over a form's rules, so they join rules.go's namespace.
//
//declscope:namespace rules

package rules

import (
	"go/ast"
	"go/types"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// A textRule is what a rule of package rule reads a field's value as.
type textRule uint8

const (
	// stringRule reads a string only, with stringValue
	// (validation/rule/text.go:311).
	stringRule textRule = iota + 1
	// writtenRule reads a number as it was submitted too, with textOf (:326).
	writtenRule
)

// textRules are the functions and variables of package rule that read text in
// the field. TestTextRulesAreTheFrameworks reads the framework's source for
// them.
var textRules = map[string]textRule{
	"ASCII":           stringRule,
	"Alpha":           writtenRule,
	"AlphaDash":       writtenRule,
	"AlphaNum":        writtenRule,
	"Base64":          stringRule,
	"DigitsBetween":   writtenRule,
	"Digits":          writtenRule,
	"DoesntEndWith":   writtenRule,
	"DoesntStartWith": writtenRule,
	"Email":           stringRule,
	"EndsWith":        writtenRule,
	"HexColor":        writtenRule,
	"Lowercase":       stringRule,
	"MaxDigits":       writtenRule,
	"MinDigits":       writtenRule,
	"NotRegex":        writtenRule,
	"Regex":           writtenRule,
	"StartsWith":      writtenRule,
	"String":          stringRule,
	"Timezone":        stringRule,
	"ULID":            writtenRule,
	"URL":             stringRule,
	"URLSchemes":      stringRule,
	"Uppercase":       stringRule,
}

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

// text reports e, the rule of that name, when it reads text that field never
// holds. The rule isn't checked for a value that is missing, null, or blank, and
// fails for any other.
func (c *check) text(name string, e ast.Expr, field *form.Field) {
	rule, ok := textRules[name]
	if !ok || field == nil {
		return
	}
	value := form.Held(field.Type)
	if value == nil || !form.IsValue(value) || form.IsText(value) || rule == writtenRule && form.IsNumber(value) {
		return
	}
	format := "rule.%s on %s.%s fails for every value: it checks text, not %s"
	if rule == writtenRule {
		format = "rule.%s on %s.%s fails for every value: it checks text or a number, not %s"
	}
	item, _ := form.Item(field.Type)
	if held := form.Held(item); held != nil && !isByte(held) && (form.IsText(held) || rule == writtenRule && form.IsNumber(held)) {
		format += eachFix
	}
	named := value
	if form.IsUpload(field.Type) {
		named = field.Type
	}
	if words := schema.TypeWords(format, name, c.form.Type, field.Path, named); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// password reports e, a rule.Password, on a field whose value is never a string.
// It takes a string exactly, and no type that is made from one
// (validation/rule/password.go:117).
func (c *check) password(e ast.Expr, field *form.Field) {
	if field == nil {
		return
	}
	value := form.Held(field.Type)
	if value == nil || !form.IsValue(value) || types.Identical(value, types.Typ[types.String]) {
		return
	}
	format := "rule.Password on %s.%s fails for every value"
	args := []any{c.form.Type, field.Path}
	if form.IsText(value) {
		fix := ""
		if c.declares(field) && !inEach(field) && isBare(field.Type) {
			fix = "declare " + field.Var.Name() + " as string"
		}
		format += because("it checks a string exactly, not %s", fix)
	} else {
		format += ": it checks text, not %s"
	}
	if words := schema.TypeWords(format, append(args, value)...); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// isBare reports whether t is a type with a name and no methods, which a field can
// be declared without. A method may keep a password out of the logs, and a pointer or
// a Sometimes says that the field may be left out.
func isBare(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && form.IsText(named) && types.NewMethodSet(types.NewPointer(named)).Len() == 0
}

// collection reports e, the rule of that name, when field never holds a list or
// a map. The rule isn't checked for a value that is missing, null, or blank, and
// fails for any other.
func (c *check) collection(name string, e ast.Expr, field *form.Field) {
	if !collectionRules[name] || field == nil {
		return
	}
	value := form.Held(field.Type)
	if value == nil || !form.IsScalar(value) {
		return
	}
	if words := schema.TypeWords("rule.%s on %s.%s fails for every value: it checks a list or a map, not %s", name, c.form.Type, field.Path, value); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// itself reports e, the comparison of that name, when other, the field that it
// compares field with, is field itself. It reports false when the rule may still
// depend on the value.
func (c *check) itself(name string, e ast.Expr, field, other *form.Field) bool {
	// Inside a rule.Each, the pointer names the list, and field one item of it.
	if field == nil || other == nil || field.Path != other.Path {
		return false
	}
	format := "rule.%s on %s.%s fails for every value"
	switch name {
	case "After", "Before":
		// The words of a date rule say more of a field without a date.
		if value, read := form.DatesIn(field.Type); value != nil && read == 0 {
			return false
		}
	case "GT", "LT":
		if form.MeasureOf(field.Type) == form.Sizeless {
			return false
		}
	case "Different":
		if !noUpload(field.Type) {
			return false
		}
	case "Same":
		if !noUpload(field.Type) {
			return false
		}
		format = "rule.%s on %s.%s never fails"
	case "GTE", "LTE":
		if measure := form.MeasureOf(field.Type); measure == form.Unmeasured || measure == form.Sizeless {
			return false
		}
		format = "rule.%s on %s.%s never fails"
	default:
		// DateEquals, AfterOrEqual, and BeforeOrEqual pass any date, and in text
		// what they read as one, which is a check of its own.
		if _, read := form.DatesIn(field.Type); read != form.Calendar && read != form.Instant {
			return false
		}
		format = "rule.%s on %s.%s never fails"
	}
	format += ", since it compares the field with itself: give it a pointer to the other field"
	if words := schema.TypeWords(format, name, c.form.Type, field.Path); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}

	return true
}

// noUpload reports whether a value of type t holds no upload. Two readings of one
// upload may not compare as equal.
func noUpload(t types.Type) bool {
	return !form.HoldsUploads(t) && !form.ListsUploads(t) && !form.IsUpload(t)
}
