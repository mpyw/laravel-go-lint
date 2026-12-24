// Package pair reports the arguments of log.With and tracing.Start that get the key
// "!BADKEY", since they stand where a key goes and are none, or since no value follows
// them. The framework says nothing. go vet checks the functions of log/slog in the same
// way, and doesn't know these.
package pair

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	slogAttr = "log/slog.Attr"
	otelAttr = "go.opentelemetry.io/otel/attribute.KeyValue"
	otelKey  = "go.opentelemetry.io/otel/attribute.Key"
)

// A taker is a function that is given keys and values.
type taker struct {
	name string
	// skip is how many arguments come before the keys and values.
	skip int
	// whole are the types that hold a key with its value.
	whole []string
}

// takers are the exported functions of the framework that hand their last parameter
// on as keys and values, and say nothing of one that is wrong.
// TestTakersAreTheFrameworks holds them to the framework's source.
var takers = map[string]taker{
	"go.laravel.com/log.With":      {"log.With", 1, []string{slogAttr}},
	"go.laravel.com/tracing.Start": {"tracing.Start", 2, []string{slogAttr, otelAttr}},
}

// Run reports the first argument of each call that gets the key "!BADKEY".
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || call.Ellipsis.IsValid() {
			return
		}
		to, ok := takers[fn.FullName()]
		if !ok || len(call.Args) <= to.skip {
			return
		}
		if arg, why := to.bad(pass.TypesInfo, call.Args[to.skip:]); arg != nil {
			pass.ReportRangef(arg, `%s gives %s the key "!BADKEY", since %s`, to.name, types.ExprString(arg), why)
		}
	})
}

// bad is the first of args that gets the key "!BADKEY", with the reason and the fix. It
// walks the arguments as slog and tracing.parseAttrs do: a string takes the argument
// after it as its value, and one that is a key with its value stands alone. After one
// whose type isn't known, such as an any, nothing is certain.
func (to taker) bad(info *types.Info, args []ast.Expr) (ast.Expr, string) {
	texts := false // whether a value before is a constant text, which may be a key
	for i := 0; i < len(args); i++ {
		t := info.TypeOf(args[i])
		switch {
		case types.Identical(t, types.Typ[types.String]):
			if i+1 < len(args) {
				i++
				texts = texts || isText(info, args[i])

				continue
			}
			why := "no value follows it"
			if isText(info, args[i]) && !texts {
				why += ": add its value after it"
			}

			return args[i], why
		case to.stands(t):
		case mayBeKey(t):
			return nil, ""
		default:
			return args[i], "a key is a string, and " + other(t, args, i)
		}
	}

	return nil, ""
}

// other says what the argument at i is instead of a key, and what to write when that is
// certain.
func other(t types.Type, args []ast.Expr, i int) string {
	what := "this is " + types.TypeString(t, (*types.Package).Name)
	if t == types.Typ[types.UntypedNil] {
		return "this is nil"
	}
	code := types.ExprString(args[i])
	switch {
	case types.TypeString(types.Unalias(t), nil) == otelKey && i+1 < len(args):
		return fmt.Sprintf("%s: write string(%s)", what, code)
	case len(args) == 1 && types.Identical(t, types.NewSlice(types.Universe.Lookup("any").Type())):
		return fmt.Sprintf("%s: write %s... to give what it holds", what, code)
	}

	return what
}

// stands reports whether a value of the type t is a key with its value.
func (to taker) stands(t types.Type) bool {
	name := types.TypeString(types.Unalias(t), nil)
	for _, whole := range to.whole {
		if name == whole {
			return true
		}
	}

	return false
}

// mayBeKey reports whether a value of the type t may hold a string, or a key with its
// value: that of an interface that one of them implements, or of a type parameter with
// such a constraint.
// Only a slog.Attr has methods, and those of an attribute.KeyValue are few, so every
// interface with a method but String, Equal, or Valid holds neither.
func mayBeKey(t types.Type) bool {
	face, ok := t.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for method := range face.Methods() {
		switch method.Name() {
		case "String", "Equal", "Valid":
		default:
			return false
		}
	}

	return true
}

func isText(info *types.Info, arg ast.Expr) bool {
	value := info.Types[arg].Value

	return value != nil && value.Kind() == constant.String
}
