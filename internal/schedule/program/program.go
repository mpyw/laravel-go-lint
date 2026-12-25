// Package program reports a program of go.laravel.com/schedule's Exec that is a whole
// command line. Exec takes it as the name of one program (schedule/schedule.go:169-174),
// and runs it with exec.Command (schedule/run.go:451), so no run of the task starts
// anything. Line numbers are those of go.laravel.com v0.5.0.
package program

import (
	"go/ast"
	"go/types"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/schedule/boot"
)

const exec = "(*go.laravel.com/schedule.Schedule).Exec"

// scripts are the extensions of the scripts that an interpreter is given.
var scripts = map[string][]string{
	"bash":    {".sh"},
	"node":    {".js", ".mjs", ".cjs"},
	"php":     {".php"},
	"python":  {".py"},
	"python3": {".py"},
	"ruby":    {".rb"},
	"sh":      {".sh"},
}

// Run reports each call of Exec whose program is certain to be a command line.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
		if fn == nil || fn.FullName() != exec {
			return
		}
		args := call.Args
		if isMethodExpression(pass.TypesInfo, call) {
			args = args[1:]
		}
		if len(args) == 0 {
			return
		}
		line, ok := boot.String(pass.TypesInfo, args[0])
		if !ok || !isLine(line) {
			return
		}
		pass.ReportRangef(args[0], "this task never starts its program, since Exec takes all of %q as the program's name%s", line, fix(line, len(args) > 1))
	})
}

// isMethodExpression reports whether call gives the method its receiver as an argument.
func isMethodExpression(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	return ok && info.Selections[sel] != nil && info.Selections[sel].Kind() == types.MethodExpr
}

// isLine reports whether s is certain to be a command line, and not the name of a
// program that holds a space: a name without a path, a first word without a path that
// an option follows, or an interpreter that a script follows.
func isLine(s string) bool {
	if !strings.ContainsAny(s, " \t") {
		return false
	}
	if !strings.ContainsAny(s, `/\`) {
		return true
	}
	// A first word without a path has a word after it, which holds the path.
	words := strings.Fields(s)
	if strings.ContainsAny(words[0], `/\`) {
		return false
	}
	if extensions, ok := scripts[words[0]]; ok && slices.Contains(extensions, path.Ext(words[1])) {
		return true
	}

	return slices.ContainsFunc(words[1:], isOption)
}

// isOption reports whether a word is an option, such as -v or --force.
func isOption(word string) bool {
	name := strings.TrimLeft(word, "-")

	return name != word && name != "" && unicode.IsLetter([]rune(name)[0])
}

// fix is what follows the cause: the call to write, or nothing when none is certain, as
// for a line with a quote or a variable, which only a shell reads.
func fix(line string, more bool) string {
	words := strings.Fields(line)
	switch {
	case len(words) == 0 || strings.ContainsAny(line, "'\"\\$`*?~") || strings.Contains(words[0], "="):
		return ""
	case len(words) == 0 || strings.ContainsAny(line, "|&;<>"):
		if more {
			return ""
		}

		return ": call Shell with it"
	}
	for i, w := range words {
		words[i] = strconv.Quote(w)
	}
	if more {
		words = append(words, "...")
	}

	return ": pass each argument on its own, as in Exec(" + strings.Join(words, ", ") + ")"
}
