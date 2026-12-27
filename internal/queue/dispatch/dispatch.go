// Package dispatch finds the values that a package gives go.laravel.com/queue
// as jobs: those that it dispatches, also in a chain or a batch, and those that
// it lists as the application's jobs. It finds those that a package starts and
// lists as go.laravel.com/workflow's workflows too.
package dispatch

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// A How is the way in which the framework takes a value.
type How int

const (
	// One is the job of a function that takes one, and dispatches it, or the
	// workflow of one that starts it.
	One How = iota
	// Several is a job of a function that takes any number, and dispatches them.
	// It takes a slice whose type has no name as the jobs in it (flattenJobs,
	// queue/queue.go:465).
	Several
	// Listed is a job or a workflow that the application then knows, and nothing
	// dispatches or starts.
	Listed
	// Heard is the job of laravel.ListenQueued, which dispatches one for each
	// event, and lists the zero value of its type itself (laravel/listen.go:180).
	Heard
	// Called is a callback, which runs when the jobs of a batch or a chain end. A
	// slice of them is one value, and no callback.
	Called
)

// A taker is the place of the first job or workflow in a function's arguments,
// and how the function takes them.
type taker struct {
	first int
	how   How
}

const (
	queue    = "go.laravel.com/queue."
	client   = "(*go.laravel.com/queue.Queue)."
	pending  = "(*go.laravel.com/queue.PendingDispatch)."
	chain    = "(*go.laravel.com/queue.Chain)."
	batch    = "(*go.laravel.com/queue.PendingBatch)."
	attempt  = "(*go.laravel.com/queue.Attempt)."
	schedule = "(*go.laravel.com/schedule.Schedule)."
	listener = "go.laravel.com.ListenQueued"
	workflow = "go.laravel.com/workflow."
	start    = "(*go.laravel.com/workflow.PendingStart)."
)

// takers are the exported functions of queue, schedule, and laravel that take
// jobs, but for (*queue.Queue).Attempt, which runs one in a test.
// TestTakersAreTheFrameworks reads the framework's source for them. The
// callbacks of a batch and a chain are no jobs, so the functions that take one are
// in callers. laravel.ListenQueued takes a function that makes one.
var takers = map[string]taker{
	queue + "Dispatch":                 {1, One},
	queue + "DispatchSync":             {1, One},
	queue + "Bulk":                     {1, Several},
	queue + "NewChain":                 {0, Several},
	queue + "NewBatch":                 {0, Several},
	client + "Dispatch":                {1, One},
	client + "DispatchSync":            {1, One},
	client + "Bulk":                    {1, Several},
	client + "Chain":                   {0, Several},
	client + "Batch":                   {0, Several},
	pending + "Dispatch":               {1, One},
	pending + "Bulk":                   {1, Several},
	pending + "Chain":                  {0, Several},
	pending + "Batch":                  {0, Several},
	chain + "Then":                     {0, Several},
	attempt + "PrependToChain":         {0, Several},
	attempt + "AppendToChain":          {0, Several},
	attempt + "AddToBatch":             {0, Several},
	schedule + "Job":                   {0, One},
	listener:                           {0, Heard},
	"(*go.laravel.com.Registrar).Jobs": {0, Listed},
}

// callers are the exported methods of queue that take callbacks.
// TestCallersAreTheFrameworks reads the framework's source for them.
var callers = map[string]taker{
	batch + "Then":    {0, Called},
	batch + "Catch":   {0, Called},
	batch + "Finally": {0, Called},
	chain + "Catch":   {0, Called},
}

// starters are the exported functions of workflow and laravel that take
// workflows, but for (*workflow.Workflows).Save, which saves a run for a test.
// TestStartersAreTheFrameworks reads the framework's source for them.
var starters = map[string]taker{
	workflow + "Start":                      {1, One},
	workflow + "StartOnce":                  {2, One},
	start + "Start":                         {1, One},
	start + "StartOnce":                     {2, One},
	"(*go.laravel.com.Registrar).Workflows": {0, Listed},
}

// A Value is a value that a package gives the framework as a job, a callback, or a
// workflow.
type Value struct {
	// Type is the type of the value. It is never an interface, or a type
	// parameter, whose values have a type that isn't known. A nil in a list has
	// the type of an untyped nil.
	Type types.Type
	How  How
	// Taker is the full name of the function that the value is given to, or "" for one
	// in a list.
	Taker string
	// Call is the call of Taker, or nil for a value in a list.
	Call *ast.CallExpr
	// At is the place of the value, or of the function that makes it for
	// laravel.ListenQueued.
	At analysis.Range
	// OnlyPointer is whether the lists that the package knows have the pointer to the
	// value's type, and not the type itself.
	OnlyPointer bool
}

// Fix is what makes the method called name, which has a pointer receiver, one that the
// framework finds on the value, or "" when nothing does. The source is the method as the
// value's type could declare it (jobtype.Fix), and use is what the program does with the
// value, such as "dispatch". It says to use a pointer when a list has that, since the
// application then doesn't know the value, whatever its methods, and when the user can't
// change the method. A pointer is no fix for the job of laravel.ListenQueued: the boot calls
// JobName and JobOptions on a nil one (define, queue/job.go:276), which panics for a method
// with a value receiver.
func (v Value) Fix(pass *analysis.Pass, name, source, use string) string {
	if v.OnlyPointer {
		return use + " a *" + jobtype.Text(v.Type)
	}
	fix := jobtype.Fix(pass, v.Type, name, source, "the method", "give %s a value receiver")
	if fix != "" || v.How == Heard {
		return fix
	}

	return "list and " + use + " a pointer"
}

// InList reports whether the errors that define gives for v stop the boot, and are known.
// The listener of a laravel.ListenQueued lists the zero value of the type of its job
// (laravel/listen.go:180). For a pointer, that is nil, and define may panic on it first. A
// job without a usable Handle fails each dispatch, which package handle reports at the same
// place.
func (v Value) InList() bool {
	_, pointer := types.Unalias(v.Type).(*types.Pointer)

	return v.How == Listed || v.How == Heard && !pointer && jobtype.IsJob(v.Type)
}

// Jobs returns the jobs of the package, in the order of its source.
func Jobs(pass *analysis.Pass) []Value { return find(pass, takers, "Jobs") }

// Groups returns the chains and the batches that the package gives where a function takes
// jobs, in the order of its source. Jobs leaves them out: some of these functions take
// one beside jobs.
func Groups(pass *analysis.Pass) []Value {
	f := finder{info: pass.TypesInfo, takers: takers, groups: true}

	return f.find(pass)
}

// Callbacks returns the callbacks of the package's batches and chains, in the order
// of its source.
func Callbacks(pass *analysis.Pass) []Value { return find(pass, callers, "") }

// Workflows returns the workflows of the package, in the order of its source.
func Workflows(pass *analysis.Pass) []Value { return find(pass, starters, "Workflows") }

// Variables returns the values in the lists that variables of the package start as,
// such as jobs.All, in the order in which the package makes them.
func Variables(pass *analysis.Pass) []Value {
	f := finder{info: pass.TypesInfo}
	for _, set := range pass.TypesInfo.InitOrder {
		for _, element := range Elements(pass.TypesInfo, set.Rhs) {
			f.add(pass.TypesInfo.TypeOf(element), Listed, element)
		}
	}

	return f.found
}

// InTest reports whether pos is in a file of a test.
func InTest(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.Position(pos).Filename, "_test.go")
}

// find returns the values that the package gives to one of takers, or lists in
// the field of laravel.Options called list, unless that is "".
func find(pass *analysis.Pass, takers map[string]taker, list string) []Value {
	f := finder{info: pass.TypesInfo, takers: takers, list: list}

	return f.find(pass)
}

func (f *finder) find(pass *analysis.Pass) []Value {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			f.call(n)
		case *ast.CompositeLit:
			f.options(n)
		}
	})

	return f.found
}

type finder struct {
	info   *types.Info
	takers map[string]taker
	list   string
	// groups is whether to find the chains and the batches, and no other value.
	groups bool
	found  []Value
}

func (f *finder) call(call *ast.CallExpr) {
	fn := typeutil.StaticCallee(f.info, call)
	if fn == nil {
		return
	}
	name := typename.Function(fn.Origin())
	taker, ok := f.takers[name]
	args := entry.Args(f.info, call)
	// One call may give all the arguments, as in (*queue.Queue).Dispatch(next()).
	if !ok || taker.first >= len(args) || name == schedule+"Job" && !onParameter(f.info, call) {
		return
	}
	// A list that is given with ... is no value of its own.
	if taker.how == Listed && call.Ellipsis.IsValid() {
		return
	}
	before := len(f.found)
	defer func() {
		for i := range f.found[before:] {
			f.found[before+i].Taker, f.found[before+i].Call = name, call
		}
	}()
	for _, arg := range args[taker.first:] {
		switch taker.how {
		case Several:
			f.flatten(arg)
		case Heard:
			// The call gives a laravel.QueuedListener[E, J], which dispatches a J.
			event := f.info.TypeOf(call).(*types.Named)
			f.add(event.TypeArgs().At(1), Heard, arg)
		default:
			f.add(f.info.TypeOf(arg), taker.how, arg)
		}
	}
}

// onParameter reports whether call calls a method of a parameter, as a function
// that laravel.New gives its *schedule.Schedule does. A schedule that a test
// makes with schedule.New may dispatch its jobs in any way.
func onParameter(info *types.Info, call *ast.CallExpr) bool {
	receiver, ok := ast.Unparen(ast.Unparen(call.Fun).(*ast.SelectorExpr).X).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := info.Uses[receiver].(*types.Var)

	return ok && v.Kind() == types.ParamVar
}

// flatten adds the jobs of e, which are those in it when it is a slice whose
// type has no name.
func (f *finder) flatten(e ast.Expr) {
	if elements := Elements(f.info, e); elements != nil {
		for _, element := range elements {
			f.flatten(element)
		}
		return
	}
	t := f.info.TypeOf(e)
	for {
		slice, ok := types.Unalias(t).(*types.Slice)
		if !ok {
			break
		}
		t = slice.Elem()
	}
	f.add(t, Several, e)
}

// options adds the values that lit lists, when it is a laravel.Options.
func (f *finder) options(lit *ast.CompositeLit) {
	for _, element := range Elements(f.info, listed(f.info, lit, f.list)) {
		f.add(f.info.TypeOf(element), Listed, element)
	}
}

// listed returns the value that lit gives the field called list, when it is a
// laravel.Options, or nil.
func listed(info *types.Info, lit *ast.CompositeLit, list string) ast.Expr {
	if !typename.Is(info.TypeOf(lit), "go.laravel.com.Options") {
		return nil
	}
	for _, field := range lit.Elts {
		if field, ok := field.(*ast.KeyValueExpr); ok && field.Key.(*ast.Ident).Name == list {
			return field.Value
		}
	}

	return nil
}

// A List is a variable that an application gets its jobs or workflows from, as in
// laravel.Options{Jobs: jobs.All}.
type List struct {
	Var *types.Var
	At  analysis.Range
}

// Lists returns the variables that the package gives as the field of laravel.Options
// called list.
func Lists(pass *analysis.Pass, list string) (lists []List) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		value := listed(pass.TypesInfo, n.(*ast.CompositeLit), list)
		id, _ := ast.Unparen(value).(*ast.Ident)
		if selector, ok := ast.Unparen(value).(*ast.SelectorExpr); ok {
			id = selector.Sel
		}
		if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok {
			lists = append(lists, List{v, value})
		}
	})

	return lists
}

// Elements returns the elements of e when it is a literal such as
// []any{jobs.ProcessPodcast{}}, whose own type doesn't tell theirs.
func Elements(info *types.Info, e ast.Expr) []ast.Expr {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	slice, ok := types.Unalias(info.TypeOf(lit)).(*types.Slice)
	if !ok || !types.IsInterface(slice.Elem()) {
		return nil
	}
	elements := make([]ast.Expr, len(lit.Elts))
	for i, element := range lit.Elts {
		if indexed, ok := element.(*ast.KeyValueExpr); ok {
			element = indexed.Value
		}
		elements[i] = element
	}

	return elements
}

// add adds a value of type t, unless what the framework gets isn't known from t,
// or is no job: a nil that isn't in a list, or a chain or a batch, which other
// jobs may be beside.
func (f *finder) add(t types.Type, how How, at ast.Expr) {
	if types.IsInterface(t) || t == types.Typ[types.UntypedNil] && how != Listed || (IsChain(t) || IsBatch(t)) != f.groups {
		return
	}
	f.found = append(f.found, Value{Type: t, How: how, At: at})
}

// IsChain reports whether t is what queue.NewChain gives.
func IsChain(t types.Type) bool { return typename.Is(t, "*"+queue+"Chain") }

// IsBatch reports whether t is what queue.NewBatch gives.
func IsBatch(t types.Type) bool { return typename.Is(t, "*"+queue+"PendingBatch") }
