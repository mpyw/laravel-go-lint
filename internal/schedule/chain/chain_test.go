package chain

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"testing"
	"unicode"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTaskFormatIsTheFrameworks holds the report's words to Task.check's
// error (schedule/task.go:287), without its "schedule: ".
func TestTaskFormatIsTheFrameworks(t *testing.T) {
	var got []string
	for _, f := range framework.Schedule(t).Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name.Name != "check" || fd.Recv == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && types.ExprString(call.Fun) == "fmt.Errorf" {
					format, _ := strconv.Unquote(call.Args[0].(*ast.BasicLit).Value)
					got = append(got, format, types.ExprString(call.Args[1]), types.ExprString(call.Args[2]))
				}
				return true
			})
		}
	}
	want := []string{"schedule: " + taskFormat, "t.name", "problem"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("Task.check returns %q, not %q", got, want)
	}
}

// TestEveryTaskMethodIsInTheTable requires the table to hold every
// method of *schedule.Task that returns the task, and ctors every method
// of *schedule.Schedule that makes one. A method missing from the table
// would only make the analyzer silent, but a new method of the framework
// may write the fields.
func TestEveryTaskMethodIsInTheTable(t *testing.T) {
	scope := framework.Schedule(t).Types.Scope()
	task := scope.Lookup("Task").Type()
	makes := map[string]bool{}
	for _, owner := range []string{"Task", "Schedule"} {
		ms := types.NewMethodSet(types.NewPointer(scope.Lookup(owner).Type()))
		for i := range ms.Len() {
			fn := ms.At(i).Obj().(*types.Func)
			sig := fn.Signature()
			if !fn.Exported() || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.NewPointer(task)) {
				continue
			}
			if owner == "Schedule" {
				makes[fn.Name()] = true
				if !ctors[fn.Name()] {
					t.Errorf("ctors doesn't hold Schedule.%s, which makes a task", fn.Name())
				}
				continue
			}
			n := sig.Params().Len()
			if sig.Variadic() {
				n--
			}
			call := &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("t"), Sel: ast.NewIdent(fn.Name())}, Lparen: token.NoPos}
			for range n {
				call.Args = append(call.Args, ast.NewIdent("x"))
			}
			if _, ok := opsOf(args{&types.Info{}}, call); !ok {
				t.Errorf("the table doesn't hold Task.%s", fn.Name())
			}
		}
	}
	for name := range ctors {
		if !makes[name] {
			t.Errorf("ctors holds %s, which the framework's Schedule doesn't make a task with", name)
		}
	}
}

// TestQuotedClassesAreASCIIs holds unicode.IsLetter || unicode.IsDigit,
// which the framework's quoted reads, to the ASCII letters and digits on
// every ASCII rune: Analyze.AsciiAgrees, which Analyze.sound and
// Analyze.complete take for the class the analyzer names a task with.
func TestQuotedClassesAreASCIIs(t *testing.T) {
	for r := rune(0); r < 128; r++ {
		ascii := 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9'
		if got := unicode.IsLetter(r) || unicode.IsDigit(r); got != ascii {
			t.Errorf("unicode.IsLetter(%q) || unicode.IsDigit(%q) is %v, not %v", r, r, got, ascii)
		}
	}
}

// TestAnalyzeIsSilentPastAMethodTheTableDoesntHold replays a chain whose
// last method the table doesn't hold. The framework has none today
// (TestEveryTaskMethodIsInTheTable), so no fixture can call one, but a
// later version may add a method that writes the fields. HourlyAt(60)
// alone is reported, and with such a method after it, the analyzer is
// silent.
func TestAnalyzeIsSilentPastAMethodTheTableDoesntHold(t *testing.T) {
	for src, want := range map[string]bool{
		`s.Call("report", run).HourlyAt(60)`:           true,
		`s.Call("report", run).HourlyAt(60).Unheard()`: false,
	} {
		expr, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
		ast.Inspect(expr, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok {
				info.Types[lit] = types.TypeAndValue{Value: constant.MakeFromLiteral(lit.Value, lit.Kind, 0)}
			}
			return true
		})
		var calls []*ast.CallExpr
		for call, ok := expr.(*ast.CallExpr); ok; call, ok = selector(call).X.(*ast.CallExpr) {
			calls = append([]*ast.CallExpr{call}, calls...)
		}
		if _, _, _, got := analyze(info, calls); got != want {
			t.Errorf("analyze reports %s: %v, want %v", src, got, want)
		}
	}
}
