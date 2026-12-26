// Package faker defines an analyzer that reports a call of a faker of
// go.laravel.com/factory with constant arguments that it panics on, such as
// Number(10, 1).
package faker

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports the calls of a faker that panic for every run, since their
// arguments are constants that it refuses.
var Analyzer = &analysis.Analyzer{
	Name:     "faker",
	Doc:      "report a factory faker's method given constant arguments that it panics on, such as Number(10, 1)",
	URL:      "https://mpyw.github.io/laravel-go-lint/factories/#faker",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const (
	fakerMethod  = "(*go.laravel.com/factory.Faker)."
	uniqueMethod = "(go.laravel.com/factory.Unique)."
)

// refusals returns the framework's panic, without its prefix, for the constant
// arguments of each method, or "" when it panics on none of them, or an argument
// that it reads isn't constant. A nil argument isn't.
var refusals = map[string]func(args []constant.Value) string{
	fakerMethod + "Words":         negative("Words requires a non-negative count"),
	fakerMethod + "Paragraphs":    negative("Paragraphs requires a non-negative count"),
	fakerMethod + "Alphanumeric":  negative("Alphanumeric requires a non-negative length"),
	uniqueMethod + "Alphanumeric": negative("Unique().Alphanumeric requires a non-negative length"),
	fakerMethod + "Past":          negative("Past requires a non-negative duration"),
	fakerMethod + "Future":        negative("Future requires a non-negative duration"),
	fakerMethod + "PastDate":      negative("PastDate requires a non-negative duration"),
	fakerMethod + "FutureDate":    negative("FutureDate requires a non-negative duration"),
	fakerMethod + "Number":        unordered("Number requires low to be less than or equal to high"),
	uniqueMethod + "Number":       unordered("Unique().Number requires low to be less than or equal to high"),
	fakerMethod + "Float":         unordered("Float requires low to be less than or equal to high"),
	fakerMethod + "Decimal":       decimal,
}

// negative refuses a first argument below zero.
func negative(words string) func([]constant.Value) string {
	return func(args []constant.Value) string {
		if args[0] == nil || constant.Sign(args[0]) >= 0 {
			return ""
		}

		return words
	}
}

// unordered refuses a first argument above the second.
func unordered(words string) func([]constant.Value) string {
	return func(args []constant.Value) string {
		if args[0] == nil || args[1] == nil || !constant.Compare(args[0], token.GTR, args[1]) {
			return ""
		}

		return words
	}
}

// decimal mirrors the checks of Faker.Decimal (factory/faker.go:266), in order.
func decimal(args []constant.Value) string {
	low, high := args[0], args[1]
	if args[2] == nil {
		return ""
	}
	scale, _ := constant.Int64Val(args[2])
	if scale < 0 || scale > 18 {
		return "Decimal supports 0 to 18 decimal places"
	}
	if low == nil || high == nil {
		return ""
	}
	if constant.Compare(low, token.GTR, high) {
		return "Decimal requires low to be less than or equal to high"
	}
	factor := constant.MakeInt64(1)
	for range scale {
		factor = constant.BinaryOp(factor, token.MUL, constant.MakeInt64(10))
	}
	for _, bound := range []constant.Value{low, high} {
		if _, fits := constant.Int64Val(constant.BinaryOp(bound, token.MUL, factor)); !fits {
			return "Decimal range overflows when scaled"
		}
	}

	return ""
}

func run(pass *analysis.Pass) (any, error) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		name := fn.Origin().FullName()
		if name == fakerMethod+"Pick" {
			if len(arguments(pass.TypesInfo, call)) == 0 && !several(pass.TypesInfo, call) {
				pass.ReportRangef(call, "Pick needs at least one item")
			}

			return
		}
		refuse, ok := refusals[name]
		if !ok {
			return
		}
		args := arguments(pass.TypesInfo, call)
		// One call of several results may give all of them.
		if len(args) != fn.Signature().Params().Len() {
			return
		}
		values := make([]constant.Value, len(args))
		for i, arg := range args {
			values[i] = number(pass.TypesInfo, fn.Signature().Params().At(i).Type(), arg)
		}
		if words := refuse(values); words != "" {
			pass.ReportRangef(call, "%s", words)
		}
	})

	return nil, nil
}

// arguments returns the arguments of call, without the receiver, which comes
// first in a method expression, as in (*factory.Faker).Words(f, 1).
func arguments(info *types.Info, call *ast.CallExpr) []ast.Expr {
	fun := ast.Unparen(call.Fun)
	// A method expression may have a type argument, as (*factory.Faker).Pick[int].
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = index.X
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok && info.Selections[sel] != nil && info.Selections[sel].Kind() == types.MethodExpr {
		return call.Args[1:]
	}

	return call.Args
}

// several reports whether one call of several results gives call all its arguments,
// with the receiver in a method expression.
func several(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	_, ok := info.TypeOf(call.Args[0]).(*types.Tuple)

	return ok
}

// number returns the constant that arg gives a parameter of type t, or nil. A
// float64 is the nearest one to the constant.
func number(info *types.Info, t types.Type, arg ast.Expr) constant.Value {
	value := info.Types[arg].Value
	if value == nil {
		return nil
	}
	if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&types.IsFloat != 0 {
		f, _ := constant.Float64Val(value)

		return constant.MakeFloat64(f)
	}

	return constant.ToInt(value)
}
