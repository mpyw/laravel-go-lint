// Package threshold reports a threshold above 1 that a probability of go.laravel.com/ai
// is compared with. A probability, a confidence, and a normalized score are at most 1, so
// that no answer passes, and nothing says why. Line numbers are those of go.laravel.com
// v0.5.0.
package threshold

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const pkg = "go.laravel.com/ai"

// advice is the fix of each report.
const advice = "write it as a part of 1, such as 0.8 for 80 percent"

// methods are the methods of ai that are given a threshold, by types.Func.FullName,
// with what a report says of a call. Their comparisons are at
// ai/classification.go:137, :140, :143, :154, :211, :610, and :750.
var methods = map[string]string{
	"(*go.laravel.com/ai.PendingBoolean).Threshold":        "Bool is always false",
	"(*go.laravel.com/ai.PendingSliceChoice[T]).Threshold": "no choice is ever taken",
	"(go.laravel.com/ai.BooleanAnswer).IsTrueAbove":        "IsTrueAbove is always false",
	"(go.laravel.com/ai.BooleanAnswer).IsFalseAbove":       "IsFalseAbove is always false",
	"(go.laravel.com/ai.BooleanAnswer).IsConfident":        "IsConfident is always false",
	"(go.laravel.com/ai.ChoiceAnswer).IsConfident":         "IsConfident is always false",
	"(go.laravel.com/ai.ScoreAnswer).MeetsNormalized":      "MeetsNormalized is always false",
}

// Run reports each threshold above 1.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != pkg {
			return
		}
		if fn.Origin().FullName() == pkg+".ClassifyAs" {
			classified(pass, call)

			return
		}
		always, ok := methods[fn.Origin().FullName()]
		// A method expression is given its receiver first.
		if !ok || len(call.Args) != 1 {
			return
		}
		v := pass.TypesInfo.Types[call.Args[0]].Value
		if v == nil || !constant.Compare(v, token.GTR, constant.MakeInt64(1)) {
			return
		}
		pass.ReportRangef(call.Args[0], "%s, since a probability is at most 1: %s", always, advice)
	})
}

// classified reports the fields of the type of a call of ai.ClassifyAs whose ai tag has
// a threshold above 1. Only a field of a bool with an ask tag reads it
// (ai/classification.go:969, :976, :896).
func classified(pass *analysis.Pass, call *ast.CallExpr) {
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(index.X)
	}
	var id *ast.Ident
	switch fun := fun.(type) {
	case *ast.Ident:
		id = fun
	case *ast.SelectorExpr:
		id = fun.Sel
	default:
		return
	}
	instance, ok := pass.TypesInfo.Instances[id]
	if !ok {
		return
	}
	t := instance.TypeArgs.At(0)
	s, ok := t.Underlying().(*types.Struct)
	if !ok {
		return
	}
	for i := range s.NumFields() {
		field, tag := s.Field(i), reflect.StructTag(s.Tag(i))
		if !field.Exported() || strings.TrimSpace(tag.Get("ask")) == "" {
			continue
		}
		if name, _, _ := strings.Cut(tag.Get("json"), ","); name == "-" {
			continue
		}
		if basic, ok := field.Type().Underlying().(*types.Basic); !ok || basic.Info()&types.IsBoolean == 0 {
			continue
		}
		text := threshold(tag.Get("ai"))
		if n, err := strconv.ParseFloat(text, 64); err != nil || !(n > 1) {
			continue
		}
		pass.ReportRangef(call, "%s.%s is always false, since its threshold of %s is above 1, the highest probability: %s", types.TypeString(t, types.RelativeTo(pass.Pkg)), field.Name(), text, advice)
	}
}

// threshold is the threshold of an ai tag, as parseClassifyTags reads it
// (ai/classification.go:1039): the last one counts.
func threshold(tag string) string {
	text := ""
	for _, part := range strings.Split(tag, ",") {
		if key, value, ok := strings.Cut(strings.TrimSpace(part), "="); ok && strings.TrimSpace(key) == "threshold" {
			text = strings.TrimSpace(value)
		}
	}

	return text
}
