package argument

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// customMethods are the optional methods of a rule that validation asserts on
// the rule's dynamic value (validation/validation.go:752), with what happens to
// a rule whose method it doesn't find. TestCustomMethodsAreTheFrameworks reads
// the framework's source for them.
var customMethods = []struct{ name, without string }{
	{"Implicit", "the rule is skipped on a blank field"},
	{"Bail", "the other rules still run after a failure"},
}

// customRules is the place of the first rule in the arguments of each function of
// package rule that takes rules.
var customRules = map[string]int{"Each": 0, "Field": 1, "Message": 0, "When": 1}

// CustomUnseen reports each method that validation never calls on a rule given
// to call, the function of package rule of that name. Another argument, such as
// the pointer to a field or a list of rules, has no method of these names.
func CustomUnseen(pass *analysis.Pass, name string, call *ast.CallExpr) {
	for _, e := range call.Args[customRules[name]:] {
		t := pass.TypesInfo.TypeOf(e)
		for _, method := range customMethods {
			if words := customWords(pass, t, method.name, method.without); words != "" {
				pass.ReportRangef(e, "%s", words)
			}
		}
	}
}

// customWords returns the report on a rule of type t that has a method of that
// name which validation doesn't find, or "".
func customWords(pass *analysis.Pass, t types.Type, name, without string) string {
	found := jobtype.Method(t, name)
	if found == nil {
		if jobtype.PointerSignature(t, name) != "() bool" {
			return ""
		}
		words := schema.TypeWords("validation never calls the %s method of %s, since it has a pointer receiver and the rule is a value, so %s", name, t, without)
		if words == "" {
			return ""
		}

		return jobtype.Because(words, "give a pointer to the rule")
	}
	if !customMistaken(found.Signature()) {
		return ""
	}
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	words := schema.TypeWords("validation never calls the %s method of %s, since it has another signature, so %s", name, t, without)
	if words == "" {
		return ""
	}

	return jobtype.Because(words, jobtype.Fix(pass, t, name, name+"() bool", "it", "declare %s as "+name+"() bool"))
}

// customMistaken reports whether sig, of a method called Implicit or Bail, was
// meant to say yes or no: it takes nothing, and gives an error, a bool and an
// error, or a type made from bool. A method that takes a value, or gives a rule,
// is one of the application's own.
func customMistaken(sig *types.Signature) bool {
	if sig.Params().Len() != 0 {
		return false
	}
	var results []string
	for v := range sig.Results().Variables() {
		if b, ok := v.Type().Underlying().(*types.Basic); ok && b.Kind() == types.Bool {
			if types.Identical(v.Type(), types.Typ[types.Bool]) {
				results = append(results, "bool")
			} else {
				results = append(results, "named")
			}
			continue
		}
		results = append(results, jobtype.Spell(v.Type()))
	}

	return slices.Equal(results, []string{"error"}) || slices.Equal(results, []string{"bool", "error"}) || slices.Equal(results, []string{"named"})
}
