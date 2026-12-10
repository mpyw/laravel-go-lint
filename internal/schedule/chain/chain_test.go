package chain

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"strings"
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

// TestTaskMessagesAreTheFrameworks holds the words of the task's own
// problems to the framework's, read from its source: check's kind
// checks, Command's fails and split's error, and WithoutOverlappingFor's
// fail.
func TestTaskMessagesAreTheFrameworks(t *testing.T) {
	formats := runtimeFormats(t)
	for why, got := range map[string]string{
		"needsName": kindMessages[needsNameProblem],
		"output":    kindMessages[outputProblem],
		"queue":     kindMessages[queueProblem],
		"scheduler": kindMessages[schedulerProblem],
		"emptyLine": kindMessages[emptyLineProblem],
		"line":      lineFormat,
		"unmatched": unmatched,
		"overlap":   overlapFormat,
	} {
		if formats[why] != got {
			t.Errorf("the analyzer words %s as %q, but the framework as %q", why, got, formats[why])
		}
	}
}

// runtimeFormats returns the framework's words of each other problem,
// read from its source: the problems Task.check assigns, in order, the
// fails of Schedule.Command and Task.WithoutOverlappingFor, and split's
// error. It checks the expressions each passes, which otherMessage
// supplies the values of.
func runtimeFormats(t *testing.T) map[string]string {
	t.Helper()
	files := framework.Schedule(t).Syntax
	body := func(fn string) *ast.BlockStmt {
		for _, f := range files {
			for _, decl := range f.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok && funcName(fd) == fn {
					return fd.Body
				}
			}
		}
		t.Fatalf("the framework has no function %s", fn)
		return nil
	}
	lit := func(e ast.Expr) string {
		b, ok := e.(*ast.BasicLit)
		if !ok || b.Kind != token.STRING {
			t.Fatalf("%s isn't a string literal", types.ExprString(e))
		}
		s, _ := strconv.Unquote(b.Value)
		return s
	}
	// calls returns the arguments of each call to fun in fn, in order.
	calls := func(fn, fun string) [][]ast.Expr {
		var out [][]ast.Expr
		ast.Inspect(body(fn), func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && types.ExprString(c.Fun) == fun {
				out = append(out, c.Args)
			}
			return true
		})
		return out
	}
	exprs := func(args []ast.Expr) []string {
		var out []string
		for _, a := range args {
			out = append(out, types.ExprString(a))
		}
		return out
	}
	formats := map[string]string{}
	var problems []ast.Expr
	ast.Inspect(body("Task.check"), func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && types.ExprString(a.Lhs[0]) == "problem" {
			problems = append(problems, a.Rhs[0])
		}
		return true
	})
	// The last assigns the parse's error, which isn't an other.
	if len(problems) != 6 {
		t.Fatalf("Task.check assigns %d problems, not 6", len(problems))
	}
	for i, why := range []string{"needsName", "output", "queue", "scheduler"} {
		formats[why] = lit(problems[i])
	}
	sprintf, ok := problems[4].(*ast.CallExpr)
	if !ok || types.ExprString(sprintf.Fun) != "fmt.Sprintf" || types.ExprString(sprintf.Args[1]) != "t.command" {
		t.Fatalf("Task.check's fifth problem is %s, not fmt.Sprintf of t.command", types.ExprString(problems[4]))
	}
	formats["noCommand"] = lit(sprintf.Args[0])
	fails := calls("Schedule.Command", "task.fail")
	if len(fails) != 2 || strings.Join(exprs(fails[0][1:]), ",") != "line,err" || len(fails[1]) != 1 {
		t.Fatalf("Schedule.Command fails with %v, not a line and its error, then no argument", fails)
	}
	formats["line"], formats["emptyLine"] = lit(fails[0][0]), lit(fails[1][0])
	overlap := calls("Task.WithoutOverlappingFor", "t.fail")
	if len(overlap) != 1 || strings.Join(exprs(overlap[0][1:]), ",") != "d" {
		t.Fatalf("Task.WithoutOverlappingFor fails with %v, not d", overlap)
	}
	formats["overlap"] = lit(overlap[0][0])
	news := calls("split", "errors.New")
	if len(news) != 1 {
		t.Fatalf("split returns %d errors, not 1", len(news))
	}
	formats["unmatched"] = lit(news[0][0])

	return formats
}

// funcName is fd's name, after its receiver's type for a method.
func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil {
		return fd.Name.Name
	}
	recv := fd.Recv.List[0].Type
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}

	return types.ExprString(recv) + "." + fd.Name.Name
}
