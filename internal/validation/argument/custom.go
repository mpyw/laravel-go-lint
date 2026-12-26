package argument

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// customImplicit is the optional method of a rule that validation asserts on the
// rule's dynamic value (validation/validation.go:784), and skips the rule on a blank
// field without. It asserts Bail too (:790), and never runs the rule when that
// gives true, so a Bail that it doesn't find isn't reported: the fix would turn the
// rule off. TestCustomMethodsAreTheFrameworks reads the framework's source for both.
const customImplicit = "Implicit"

// customUnimplied begins a report on a rule whose Implicit method validation doesn't find.
const customUnimplied = "%s is skipped on a blank field, since "

// customRules is the place of the first rule in the arguments of each function of
// package rule that takes rules.
var customRules = map[string]int{"Each": 0, "Field": 1, "Message": 0, "When": 1}

// CustomUnseen reports each Implicit method that validation never calls on a rule
// given to call, the function of package rule of that name. Another argument, such as
// the pointer to a field or a list of rules, has no method of that name.
func CustomUnseen(pass *analysis.Pass, name string, call *ast.CallExpr) {
	for _, e := range call.Args[customRules[name]:] {
		if words := customWords(pass, pass.TypesInfo.TypeOf(e)); words != "" {
			pass.ReportRangef(e, "%s", words)
		}
	}
}

// customWords returns the report on a rule of type t that has an Implicit method
// which validation doesn't find, or "".
func customWords(pass *analysis.Pass, t types.Type) string {
	// The value in an interface may have the method.
	if types.IsInterface(t) {
		return ""
	}
	found := jobtype.Method(t, customImplicit)
	if found == nil {
		// A pointer has its Bail too, which would turn the rule off.
		if jobtype.PointerSignature(t, customImplicit) != "() bool" || jobtype.PointerSignature(t, "Bail") == "() bool" {
			return ""
		}
		if customRefuses(pass, jobtype.Method(types.NewPointer(t), customImplicit)) {
			return ""
		}
		words := schema.TypeWords(customUnimplied+jobtype.PointerReceiver(customImplicit, "rule"), t)
		if words == "" {
			return ""
		}

		return jobtype.Because(words, "give a pointer to the rule")
	}
	// One that the package calls has a purpose of its own.
	if !customMistaken(found.Signature()) || customRefuses(pass, found) || jobtype.Called(pass, found.Origin()) {
		return ""
	}
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	words := schema.TypeWords(customUnimplied+jobtype.WrongSignature(customImplicit), t)
	if words == "" {
		return ""
	}

	return jobtype.Because(words, jobtype.Fix(pass, t, customImplicit, "Implicit() bool", "it", "declare %s as Implicit() bool"))
}

// customRefuses reports whether method, which this package declares, does nothing but
// return false. The rule is skipped on a blank field with it too.
func customRefuses(pass *analysis.Pass, method *types.Func) bool {
	decl := optional.Declared(pass, method.Origin())
	if decl == nil {
		return false
	}
	// The method has a result, so its body has a statement.
	result, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok {
		return false
	}
	// A named result that nothing sets is false.
	if len(result.Results) == 0 {
		return true
	}
	value := pass.TypesInfo.Types[result.Results[0]].Value

	return value != nil && value.Kind() == constant.Bool && !constant.BoolVal(value)
}

// customMistaken reports whether sig, of a method called Implicit, was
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
		results = append(results, typename.Of(v.Type()))
	}

	return slices.Equal(results, []string{"error"}) || slices.Equal(results, []string{"bool", "error"}) || slices.Equal(results, []string{"named"})
}
