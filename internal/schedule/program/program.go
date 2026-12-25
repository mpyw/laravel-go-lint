// Package program reports a program of go.laravel.com/schedule's Exec that is a whole
// command line. Exec takes it as the name of one program (schedule/schedule.go:169-174),
// and runs it with exec.Command (schedule/run.go:451), so no run of the task starts
// anything. Line numbers are those of go.laravel.com v0.5.0.
package program

import (
	"go/ast"
	"go/types"
	"path"
	"regexp"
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

// tools are programs that take a command as their first argument, and whose names are no
// words that the name of another program may start with.
var tools = []string{"composer", "git", "npm", "npx", "php", "pnpm", "yarn"}

// variable is a variable of the environment, as a shell takes it before a program.
var variable = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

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
// program that holds a space, such as "My Tool.exe" or "My Apps/tool". Its first word has
// no path, and more words follow, one of which is an option, or it has what only a shell
// reads, or it starts with a variable, an interpreter and its script, or a known tool.
func isLine(s string) bool {
	words := strings.Fields(s)
	if len(words) < 2 || strings.ContainsAny(words[0], `/\`) {
		return false
	}

	return isKnown(words) || isShell(s) || variable.MatchString(words[0]) || slices.ContainsFunc(words[1:], isOption)
}

// isKnown reports whether words start with an interpreter and its script, or with a tool.
func isKnown(words []string) bool {
	return slices.Contains(scripts[words[0]], path.Ext(words[1])) || slices.Contains(tools, words[0])
}

// isShell reports whether s has what only a shell reads, and hardly any file's name holds:
// a pipe, a redirect, a quote, a *, or an &&. A name may hold an &, a ;, or an '.
func isShell(s string) bool {
	return strings.ContainsAny(s, `|<>"*`) || strings.Contains(s, "&&")
}

// isOption reports whether a word is an option, such as -v or --force.
func isOption(word string) bool {
	name := strings.TrimLeft(word, "-")

	return name != word && name != "" && unicode.IsLetter([]rune(name)[0])
}

// fix is what follows the cause: the call to write, or nothing when none is certain, as
// for a line with a quote or a variable, which only a shell reads, and for one whose
// program may be more than its first word, as in "My Tool.exe --all".
func fix(line string, more bool) string {
	words := strings.Fields(line)
	switch {
	case strings.ContainsAny(line, "'\"\\$`*?~") || variable.MatchString(words[0]):
		return ""
	case isShell(line):
		if more {
			return ""
		}

		return ": call Shell with it"
	case strings.ContainsAny(line, "&;") || !isKnown(words) && !isOption(words[1]) && words[1][0] != '/':
		return ""
	}
	for i, w := range words {
		words[i] = strconv.Quote(w)
	}
	if more {
		words = append(words, "...")
	}

	return ": pass each argument on its own, as in Exec(" + strings.Join(words, ", ") + ")"
}
