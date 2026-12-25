// Package command reports the optional methods of a console command, such as Flags,
// that the framework never calls. It asserts the command to an interface with the
// method alone, which fails for another signature, and for a value whose method has a
// pointer receiver. The framework says nothing, and does what it does for a command
// without the method. It reports the options that package binding finds lost too, and the
// arguments that the framework reads otherwise than the command lists them.
// Line numbers are those of go.laravel.com v0.5.0.
package command

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/binding"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// required are the methods that make a type a laravel.Command, by the signature that
// jobtype.Signature writes. No type has this Run for another purpose.
var required = map[string]string{
	"Name":        "() string",
	"Description": "() string",
	"Run":         "(context.Context, *go.laravel.com/console.Console) error",
}

// A method is an optional method of a command.
type method struct {
	name string
	// signature is the one that the framework asks for, as jobtype.Signature writes
	// it, and source as an application declares it.
	signature, source string
	// without is what the framework does without the method.
	without string
	// mistaken reports whether a method of this name, with another signature, is one
	// that was meant for the framework, and not for a purpose of its own.
	mistaken func(sig *types.Signature) bool
}

const (
	flags       = "Flags"
	longRunning = "LongRunning"
	withTicks   = "WithTicks"
)

// methods are the optional methods of a command: Flags (command.go:516), Arguments
// (:421), Isolation (:234), Signals (:107), Aliases (:655), LongRunning (:950), and
// WithTicks (:958), which counts only for a command that is long-running (:214).
var methods = []method{
	{
		flags, "(*flag.FlagSet) ", "Flags(flags *flag.FlagSet)",
		"the command has no options of its own",
		func(sig *types.Signature) bool {
			return isEmpty(sig) || names(sig.Params(), "flag.FlagSet") || names(sig.Results(), "flag.FlagSet")
		},
	},
	{
		"Arguments", "() []go.laravel.com.Argument", "Arguments() []laravel.Argument",
		"the command accepts no arguments",
		func(sig *types.Signature) bool {
			return names(sig.Results(), "go.laravel.com.Argument") || sig.Params().Len() == 0 && names(sig.Results(), "string")
		},
	},
	{
		"Isolation", "([]string) go.laravel.com/console.Isolation", "Isolation(args []string) console.Isolation",
		"the command has no --isolated option, and two runs of it may overlap",
		func(sig *types.Signature) bool { return names(sig.Results(), "go.laravel.com/console.Isolation") },
	},
	{
		"Signals", "() []os.Signal", "Signals() []os.Signal",
		"the command traps no signal",
		func(sig *types.Signature) bool { return names(sig.Results(), "os.Signal", "syscall.Signal") },
	},
	{
		"Aliases", "() []string", "Aliases() []string",
		"the command has no other name",
		func(sig *types.Signature) bool { return sig.Params().Len() == 0 && names(sig.Results(), "string") },
	},
	{
		longRunning, "() bool", "LongRunning() bool",
		"one trace span lasts as long as the command, and no tick runs while it does",
		isSwitch,
	},
	{
		withTicks, "() bool", "WithTicks() bool",
		"no tick runs while the command does",
		isSwitch,
	},
}

func isEmpty(sig *types.Signature) bool { return sig.Params().Len()+sig.Results().Len() == 0 }

// isSwitch reports whether sig is that of a method that turns something on: it gives a
// bool, or takes and gives nothing.
func isSwitch(sig *types.Signature) bool { return isEmpty(sig) || names(sig.Results(), "bool") }

// names reports whether one of vars is of one of wanted, or a pointer or a slice of it.
func names(vars *types.Tuple, wanted ...string) bool {
	for v := range vars.Variables() {
		if slices.Contains(wanted, strings.TrimLeft(jobtype.Spell(v.Type()), "*[]")) {
			return true
		}
	}

	return false
}

// Run reports each optional method that the framework never calls and each option that
// is lost: those of the commands that the package declares where they are declared, and
// a method that a value lacks where the package lists the value.
func Run(pass *analysis.Pass) {
	c := checker{pass, pass.ResultOf[inspect.Analyzer].(*inspector.Inspector), map[token.Pos]bool{}}
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		if declared, ok := scope.Lookup(name).(*types.TypeName); ok && !declared.IsAlias() && isCommand(types.NewPointer(declared.Type())) {
			c.command(declared)
		}
	}
	c.listed()
}

func isCommand(t types.Type) bool {
	for name, signature := range required {
		if jobtype.Signature(t, name) != signature {
			return false
		}
	}

	return true
}

type checker struct {
	*analysis.Pass
	in *inspector.Inspector
	// reported are the places that have a report. Several commands may embed the type
	// that declares a method.
	reported map[token.Pos]bool
}

// command checks the methods of the command that declared names, those that it has from
// a type that it embeds included. It leaves out a method of another package, which may
// call it itself. A command of a test is no reason to report code outside the tests.
func (c checker) command(declared *types.TypeName) {
	t := types.NewPointer(declared.Type())
	name := jobtype.Text(declared.Type())
	for _, m := range methods {
		fn := jobtype.Method(t, m.name)
		if fn == nil || fn.Pkg() != c.Pkg || c.inTest(declared) && !c.inTest(fn) {
			continue
		}
		switch {
		case m.name == "Arguments" && jobtype.Signature(t, m.name) == m.signature:
			c.arguments(fn)
		case jobtype.Signature(t, m.name) != m.signature:
			if m.mistaken(fn.Signature()) && !jobtype.Called(c.Pass, fn.Origin()) {
				c.once(object{fn}, "the framework never calls the %s method of %s, since it has another signature, so %s: declare it as %s", m.name, name, m.without, m.source)
			}
		case m.name == withTicks:
			if jobtype.Method(t, longRunning) == nil && c.asks(fn) {
				c.once(object{fn}, "the framework never calls the %s method of %s, since the command has no LongRunning method, so %s: declare LongRunning() bool on %s, and return true", m.name, name, m.without, name)
			}
		case m.name == flags:
			decl, ok := c.declaration(fn)
			if !ok {
				continue
			}
			if field := binding.Lost(c.TypesInfo, decl); field != nil {
				c.once(field, "Run never sees the option in %s, since the Flags method of %s has a value receiver and fills a copy: change the receiver of Flags to *%s, and list a pointer to the command", types.ExprString(field), name, jobtype.Text(fn.Origin().Signature().Recv().Type()))
			}
		}
	}
}

func (c checker) inTest(o types.Object) bool {
	return strings.HasSuffix(c.Fset.Position(o.Pos()).Filename, "_test.go")
}

// declaration returns the declaration of fn. There is none for a method of another
// package, or of an interface.
func (c checker) declaration(fn *types.Func) (decl inspector.Cursor, ok bool) {
	name, ok := c.in.Root().FindByPos(fn.Pos(), object{fn}.End())
	if !ok {
		return name, false
	}
	decl = name.Parent()
	_, ok = decl.Node().(*ast.FuncDecl)

	return decl, ok
}

// asks reports whether fn, which gives a bool, is known to return anything but a
// constant false. One that doesn't asks for what the framework does without it.
func (c checker) asks(fn *types.Func) bool {
	decl, ok := c.declaration(fn)
	if !ok {
		return false
	}
	for cur := range decl.Preorder((*ast.ReturnStmt)(nil)) {
		for _, result := range cur.Node().(*ast.ReturnStmt).Results {
			if value := c.TypesInfo.Types[result].Value; value == nil || value.ExactString() != "false" {
				return true
			}
		}
	}

	return false
}

// listed reports each optional method with a pointer receiver of the values that the
// package lists as commands, once for each type.
func (c checker) listed() {
	var read typeutil.Map
	c.in.Preorder([]ast.Node{(*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		for _, value := range commandsIn(c.TypesInfo, n) {
			t := c.TypesInfo.TypeOf(value)
			if read.Set(t, true) != nil {
				continue
			}
			for _, m := range methods {
				if jobtype.PointerSignature(t, m.name) != m.signature {
					continue
				}
				if m.signature != "() bool" || c.asks(jobtype.Method(types.NewPointer(t), m.name)) {
					c.ReportRangef(value, "the framework never calls the %s method of %s, since it has a pointer receiver and the command is a value, so %s: list a *%s instead", m.name, jobtype.Text(t), m.without, jobtype.Text(t))
				}
			}
		}
	})
}

// commandsIn returns the commands that n lists: a literal of a []laravel.Command, such
// as that of laravel.Options, or a call of a registrar's Commands. Any other argument
// there, such as a list with ... or the receiver of a method expression, has none of
// their methods.
func commandsIn(info *types.Info, n ast.Node) []ast.Expr {
	if lit, ok := n.(*ast.CompositeLit); ok {
		if jobtype.Spell(info.TypeOf(lit)) != "[]go.laravel.com.Command" {
			return nil
		}

		return dispatch.Elements(info, lit)
	}
	call := n.(*ast.CallExpr)
	if fn := typeutil.StaticCallee(info, call); fn == nil || fn.FullName() != "(*go.laravel.com.Registrar).Commands" {
		return nil
	}

	return call.Args
}

// once reports what is wrong at a place, unless the place has a report.
func (c checker) once(at analysis.Range, format string, args ...any) {
	if !c.reported[at.Pos()] {
		c.reported[at.Pos()] = true
		c.ReportRangef(at, format, args...)
	}
}

// An object is the place of the name in an object's declaration.
type object struct{ types.Object }

func (o object) End() token.Pos { return o.Pos() + token.Pos(len(o.Name())) }

// The framework counts the required arguments, gives the values in order, and
// reads Many on the last argument alone (command.go:755-768).

// An argument is one laravel.Argument that a literal shows. A part that it
// doesn't show is nil.
type argument struct {
	name string
	// required and many are what sets them, and whether that is known.
	required, many argumentSwitch
}

type argumentSwitch struct {
	// at is what sets it to true, or nil.
	at    ast.Expr
	known bool
}

// arguments reports what the framework reads otherwise than the list of fn, the
// Arguments method of a command, says: a Many that isn't on the last argument,
// and a required argument that a run may leave out, since an optional one comes
// before it. It reads a method that starts by returning a literal.
func (c checker) arguments(fn *types.Func) {
	cursor, ok := c.declaration(fn)
	// A function that is written elsewhere has no body.
	if !ok || c.inTest(fn) || cursor.Node().(*ast.FuncDecl).Body == nil {
		return
	}
	body := cursor.Node().(*ast.FuncDecl).Body
	result, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return
	}
	list, ok := result.Results[0].(*ast.CompositeLit)
	if !ok {
		return
	}
	var all []argument
	required, counted := 0, true
	for _, e := range list.Elts {
		// An index would change the order, which isn't read.
		if _, indexed := e.(*ast.KeyValueExpr); indexed {
			return
		}
		one := c.argumentOf(e)
		all = append(all, one)
		counted = counted && one.required.known
		if one.required.at != nil {
			required++
		}
	}
	for i, one := range all {
		if one.many.at != nil && i < len(all)-1 {
			c.once(one.many.at, "%s takes one value, not many, since the framework reads Many on the last argument alone: list it last, or remove Many", one.name)
		}
		// The first required values go to the arguments before it.
		if counted && one.required.at != nil && i >= required {
			c.once(one.required.at, "a run with too few arguments passes without %s, since the framework counts the required arguments and gives the values in order: list it before the optional ones", one.name)
		}
	}
}

// argumentOf reads the argument e. One that isn't a literal shows nothing.
func (c checker) argumentOf(e ast.Expr) argument {
	one := argument{name: "an argument"}
	literal, ok := e.(*ast.CompositeLit)
	if !ok {
		return one
	}
	one.required.known, one.many.known = true, true
	for i, element := range literal.Elts {
		name, value := "", element
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			name, value = keyed.Key.(*ast.Ident).Name, keyed.Value
		} else {
			// Name, Description, Required, and Many, in that order.
			name = []string{"Name", "Description", "Required", "Many"}[i]
		}
		given := c.TypesInfo.Types[value].Value
		switch name {
		case "Name":
			one.name = argumentName(given, one.name)
		case "Required":
			one.required = argumentSet(value, given)
		case "Many":
			one.many = argumentSet(value, given)
		}
	}

	return one
}

func argumentName(value constant.Value, otherwise string) string {
	if value == nil || constant.StringVal(value) == "" {
		return otherwise
	}

	return constant.StringVal(value)
}

func argumentSet(at ast.Expr, value constant.Value) argumentSwitch {
	if value == nil {
		return argumentSwitch{}
	}
	if !constant.BoolVal(value) {
		at = nil
	}

	return argumentSwitch{at, true}
}
