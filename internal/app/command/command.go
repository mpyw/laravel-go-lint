// Package command reports the optional methods of a console command, such as Flags,
// that stop the boot. The framework asserts each listed command to an interface with the
// method alone (command.go:557-586), which fails for another signature, and for a value
// whose method has a pointer receiver. It refuses a WithTicks without a LongRunning too.
// It reports the options that package binding finds lost too, and the Many that the
// framework doesn't read, on an argument that isn't the last.
// Line numbers are those of go.laravel.com v0.6.0.
//
// The framework's message names the command and the list that it is from. A package that
// shows both has a report in these words. Most commands are in a list such as
// commands.All, beside their types, which another package gives laravel.Options. They have
// one in our words. A type that its package doesn't list has none for a method that stops
// the boot: a command that is listed may embed it, and declare the method again.
package command

import (
	"cmp"
	"fmt"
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
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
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
	// it, and source as its message does.
	signature, source string
}

const (
	flags       = "Flags"
	longRunning = "LongRunning"
	withTicks   = "WithTicks"
)

// methods are the optional methods of a command, in the order of the framework's list
// (command.go:543-551).
var methods = []method{
	{flags, "(*flag.FlagSet) ", "Flags(flags *flag.FlagSet)"},
	{"Arguments", "() []go.laravel.com.Argument", "Arguments() []laravel.Argument"},
	{"Isolation", "([]string) go.laravel.com/console.Isolation", "Isolation(args []string) console.Isolation"},
	{"Signals", "() []os.Signal", "Signals() []os.Signal"},
	{"Aliases", "() []string", "Aliases() []string"},
	{longRunning, "() bool", "LongRunning() bool"},
	{withTicks, "() bool", "WithTicks() bool"},
}

// Run reports each optional method that stops the boot and each option that is lost: those
// of the commands that the package declares where they are declared, and a method that a
// value lacks where the package lists the value.
func Run(pass *analysis.Pass) {
	c := checker{pass, pass.ResultOf[inspect.Analyzer].(*inspector.Inspector), map[place]bool{}}
	found := c.listings()
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		if declared, ok := scope.Lookup(name).(*types.TypeName); ok && isCommand(types.NewPointer(declared.Type())) {
			c.command(declared, c.listingOf(found, declared))
		}
	}
	var read typeutil.Map
	for _, l := range found {
		if read.Set(l.typ, true) == nil {
			c.value(l)
		}
	}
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
	reported map[place]bool
}

// A place is where a report on the method of a name is.
type place struct {
	pos    token.Pos
	method string
}

// A listing is a command of type typ that the package lists.
type listing struct {
	at  ast.Expr
	typ types.Type
	// from is the list, as the framework's message calls it, or "" when the package
	// doesn't show where the list goes.
	from string
}

// command checks the methods of the command that declared names, those that it has from
// a type that it embeds included. A command of a test is no reason to report code
// outside the tests.
func (c checker) command(declared *types.TypeName, l listing) {
	t := types.NewPointer(declared.Type())
	for _, m := range methods {
		fn := jobtype.Method(t, m.name)
		if fn == nil || c.inTest(declared) && !c.inTest(fn) {
			continue
		}
		// A method of another package, or of an interface, has its report at the command.
		at := object{fn}
		if fn.Pkg() != c.Pkg || types.IsInterface(jobtype.Declarer(fn)) {
			at = object{declared}
		}
		switch {
		case jobtype.Signature(t, m.name) != m.signature:
			if l.typ != nil {
				c.once(at, m.name, c.wrongSignature(declared, l, m, fn))
			}
		case m.name == "Arguments":
			c.arguments(fn)
		case m.name == withTicks && jobtype.Method(t, longRunning) == nil:
			if l.typ != nil {
				c.once(at, m.name, c.withoutLongRunning(declared, l))
			}
		case m.name == flags:
			decl, ok := c.declaration(fn)
			if !ok {
				continue
			}
			if field := binding.Lost(c.TypesInfo, decl); field != nil {
				name := jobtype.Text(declared.Type())
				c.once(field, "", fmt.Sprintf("%s is never set in Run, since Flags has a value receiver and sets it on a copy: give Flags the receiver *%s, and list a *%s", types.ExprString(field), jobtype.Text(fn.Origin().Signature().Recv().Type()), name))
			}
		}
	}
}

// wrongSignature says that the method m of the command that declared names, which is fn,
// has another signature than the framework's. The framework's words end in the fix. A hint
// says when it is another: a method that the package calls has a purpose of its own, and
// one from another package may not be the user's to change.
func (c checker) wrongSignature(declared *types.TypeName, l listing, m method, fn *types.Func) string {
	change, note := "declare %s as "+m.source, ""
	if jobtype.Called(c.Pass, fn.Origin()) {
		change, note = "rename %s, or declare it as "+m.source, "or rename it, since the package calls it"
	}
	fix := jobtype.Fix(c.Pass, declared.Type(), m.name, m.source, "it", change)
	switch declarer := jobtype.Declarer(fn); {
	case fn.Pkg() == c.Pkg:
	case hint.Editable(c.Pass, declarer):
		note = "it is a method of " + jobtype.Text(declarer)
	default:
		note = fix
	}
	receiver := l.typ
	if jobtype.Method(receiver, m.name) == nil {
		receiver = types.NewPointer(receiver)
	}
	sig := jobtype.Method(receiver, m.name).Signature()
	params := append([]*types.Var{types.NewVar(token.NoPos, nil, "", receiver)}, slices.Collect(sig.Params().Variables())...)
	called := types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), sig.Results(), sig.Variadic())
	words := c.named(l, func(name string) string {
		return schema.TypeWords("the %s method of command %s (%s) from %s has signature %s, so Laravel would ignore it: declare it as %s", m.name, name, receiver, l.from, called, m.source)
	})

	return cmp.Or(hint.Add(words, note), jobtype.Because(refused(declared.Type())+jobtype.WrongSignature(m.name), fix))
}

// withoutLongRunning says that the command that declared names has a WithTicks and no
// LongRunning.
func (c checker) withoutLongRunning(declared *types.TypeName, l listing) string {
	words := ""
	// A value may lack a WithTicks with a pointer receiver, which is another mistake.
	if jobtype.Method(l.typ, withTicks) != nil {
		words = c.named(l, func(name string) string {
			return schema.TypeWords("command %s (%s) from %s defines WithTicks without LongRunning, so ticks would never run: declare LongRunning() bool returning true", name, l.typ, l.from)
		})
	}

	return cmp.Or(words, refused(declared.Type())+"WithTicks needs a LongRunning method: declare LongRunning() bool on "+jobtype.Text(declared.Type())+", and return true")
}

// value reports each optional method that the command of l lacks, since it is a value and
// the method has a pointer receiver.
func (c checker) value(l listing) {
	for _, m := range methods {
		if jobtype.PointerSignature(l.typ, m.name) != m.signature {
			continue
		}
		c.Report(analysis.Diagnostic{Pos: l.at.Pos(), End: l.at.End(), Message: cmp.Or(
			c.named(l, func(name string) string {
				return schema.TypeWords("the %s method of command %s (%s) from %s has a pointer receiver, so Laravel would ignore it: register a *%[3]s instead, or use a value receiver", m.name, name, l.typ, l.from)
			}),
			refused(l.typ)+jobtype.PointerReceiver(m.name, "command")+": list a *"+jobtype.Text(l.typ),
		)})
	}
}

// refused begins a report in our words on a command of type t.
func refused(t types.Type) string {
	return "an application with the command " + jobtype.Text(t) + " doesn't start, since "
}

// named gives words the name of the command of l, and returns the framework's message. It
// returns "" when that can't be known: when the package doesn't show where the list goes,
// or the command's Name method does more than return a constant.
func (c checker) named(l listing, words func(name string) string) string {
	if l.from == "" {
		return ""
	}
	decl, ok := c.declaration(jobtype.Method(l.typ, "Name"))
	if !ok || decl.Node().(*ast.FuncDecl).Body == nil {
		return ""
	}
	result, ok := decl.Node().(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) == 0 || c.TypesInfo.Types[result.Results[0]].Value == nil {
		return ""
	}

	return words(constant.StringVal(c.TypesInfo.Types[result.Results[0]].Value))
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

// listings returns the commands that the package lists, in the order of the source. Those
// whose list goes where the package shows are before the others.
func (c checker) listings() []listing {
	var shown, others []listing
	for cur := range c.in.Root().Preorder((*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)) {
		commands, from := commandsIn(c.TypesInfo, cur)
		for _, at := range commands {
			t := c.TypesInfo.TypeOf(at)
			switch {
			case types.IsInterface(t) || !isCommand(t):
			case from != "":
				shown = append(shown, listing{at, t, from})
			default:
				others = append(others, listing{at, t, from})
			}
		}
	}

	return append(shown, others...)
}

// listingOf returns the first of the listings of the type that declared names, or of its
// pointer. A list of a test says nothing of a command outside the tests.
func (c checker) listingOf(found []listing, declared *types.TypeName) listing {
	for _, l := range found {
		t := types.Unalias(l.typ)
		if pointer, ok := t.(*types.Pointer); ok {
			t = types.Unalias(pointer.Elem())
		}
		if named, ok := t.(*types.Named); ok && named.Obj() == declared && (c.inTest(declared) || !dispatch.InTest(c.Pass, l.at.Pos())) {
			return l
		}
	}

	return listing{}
}

// commandsIn returns the commands that the node at cur lists, and the list as the
// framework calls it (command.go:679, :687): a literal of a []laravel.Command, or a call
// of a registrar's Commands. Any other argument there, such as a list with ... or the
// receiver of a method expression, is no command. A literal that isn't written in
// laravel.Options may go to either.
func commandsIn(info *types.Info, cur inspector.Cursor) (commands []ast.Expr, from string) {
	if lit, ok := cur.Node().(*ast.CompositeLit); ok {
		if !typename.Is(info.TypeOf(lit), "[]go.laravel.com.Command") {
			return nil, ""
		}
		if inOptions(info, cur) {
			from = "Options.Commands"
		}

		return dispatch.Elements(info, lit), from
	}
	call := cur.Node().(*ast.CallExpr)
	if fn := typeutil.StaticCallee(info, call); fn == nil || fn.FullName() != "(*go.laravel.com.Registrar).Commands" {
		return nil, ""
	}

	return call.Args, "a package"
}

// inOptions reports whether the value at cur is that of Commands in a literal of
// laravel.Options.
func inOptions(info *types.Info, cur inspector.Cursor) bool {
	parent := cur.Parent()
	for {
		if _, ok := parent.Node().(*ast.ParenExpr); !ok {
			break
		}
		parent = parent.Parent()
	}
	field, ok := parent.Node().(*ast.KeyValueExpr)
	if !ok {
		return false
	}
	options, ok := parent.Parent().Node().(*ast.CompositeLit)

	return ok && typename.Is(info.TypeOf(options), "go.laravel.com.Options") && types.ExprString(field.Key) == "Commands"
}

// once reports what is wrong with the method at a place, unless that has a report.
func (c checker) once(at analysis.Range, method, words string) {
	if p := (place{at.Pos(), method}); !c.reported[p] {
		c.reported[p] = true
		c.Report(analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words})
	}
}

// An object is the place of the name in an object's declaration.
type object struct{ types.Object }

func (o object) End() token.Pos { return o.Pos() + token.Pos(len(o.Name())) }

// arguments reports a Many that does nothing, in the list of fn, the Arguments method of
// a command: one that isn't on the last argument, since the framework reads it there
// alone (command.go:819). It reads a method that starts by returning a literal.
//
// A required argument after an optional one has no report. The framework counts the
// required ones (command.go:812-823) and gives Run what the user wrote, as it is, so a Run
// that reads the last of c.Args for [REMOTE] <BRANCH> is right.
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
	// An index would change the order, which isn't read.
	if !ok || slices.ContainsFunc(list.Elts, isIndexed) {
		return
	}
	for i, e := range list.Elts {
		if name, many := c.manyOf(e); many != nil && i < len(list.Elts)-1 {
			c.once(many, "", name+" takes only one value, since Many works only on the last argument: list it last")
		}
	}
}

func isIndexed(e ast.Expr) bool {
	_, ok := e.(*ast.KeyValueExpr)

	return ok
}

// manyOf returns the name of the laravel.Argument e, in words, and what sets its Many to
// a constant true, or nil. One that isn't a literal shows nothing.
func (c checker) manyOf(e ast.Expr) (name string, many ast.Expr) {
	name = "an argument"
	literal, ok := e.(*ast.CompositeLit)
	if !ok {
		return name, nil
	}
	for i, element := range literal.Elts {
		field, value := "", element
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			field, value = keyed.Key.(*ast.Ident).Name, keyed.Value
		} else {
			// Name, Description, Required, and Many, in that order.
			field = []string{"Name", "Description", "Required", "Many"}[i]
		}
		given := c.TypesInfo.Types[value].Value
		switch {
		case given == nil:
		case field == "Name" && constant.StringVal(given) != "":
			name = constant.StringVal(given)
		case field == "Many" && constant.BoolVal(given):
			many = value
		}
	}

	return name, many
}
