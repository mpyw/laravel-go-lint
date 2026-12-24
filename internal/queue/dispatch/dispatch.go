// Package dispatch finds the values that a package gives go.laravel.com/queue
// as jobs: those that it dispatches, also in a chain or a batch, and those that
// it lists as the application's jobs.
package dispatch

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// A how is the way in which a function takes jobs.
type how int

const (
	// one takes one job, and dispatches it.
	one how = iota
	// several takes any number of jobs, and dispatches them. It takes a slice as
	// the jobs in it (flattenJobs, queue/queue.go:436).
	several
	// lists takes any number of jobs, which the application then knows.
	lists
)

// A taker is the place of the first job in a function's arguments, and how the
// function takes the jobs.
type taker struct {
	first int
	how   how
}

const (
	queue    = "go.laravel.com/queue."
	client   = "(*go.laravel.com/queue.Queue)."
	pending  = "(*go.laravel.com/queue.PendingDispatch)."
	chain    = "(*go.laravel.com/queue.Chain)."
	attempt  = "(*go.laravel.com/queue.Attempt)."
	schedule = "(*go.laravel.com/schedule.Schedule)."
	listener = "go.laravel.com.ListenQueued"
)

// takers are the exported functions of queue, schedule, and laravel that take
// jobs, but for (*queue.Queue).Attempt, which runs one in a test.
// TestTakersAreTheFrameworks reads the framework's source for them. The
// callbacks of a batch and a chain are no jobs, so the functions that take one
// aren't here.
var takers = map[string]taker{
	queue + "Dispatch":                 {1, one},
	queue + "DispatchSync":             {1, one},
	queue + "Bulk":                     {1, several},
	queue + "NewChain":                 {0, several},
	queue + "NewBatch":                 {0, several},
	client + "Dispatch":                {1, one},
	client + "DispatchSync":            {1, one},
	client + "Bulk":                    {1, several},
	client + "Chain":                   {0, several},
	client + "Batch":                   {0, several},
	pending + "Dispatch":               {1, one},
	pending + "Bulk":                   {1, several},
	pending + "Chain":                  {0, several},
	pending + "Batch":                  {0, several},
	chain + "Then":                     {0, several},
	attempt + "PrependToChain":         {0, several},
	attempt + "AppendToChain":          {0, several},
	attempt + "AddToBatch":             {0, several},
	schedule + "Job":                   {0, one},
	"(*go.laravel.com.Registrar).Jobs": {0, lists},
}

// A Job is a value that a package gives the queue as a job.
type Job struct {
	// Type is the type of the value. It is never an interface, or a type
	// parameter, whose values have a type that isn't known.
	Type types.Type
	// Dispatched is whether the package dispatches the value, and doesn't only
	// list it.
	Dispatched bool
	// At is the place of the value, or of the function that makes it for
	// laravel.ListenQueued.
	At analysis.Range
}

// Jobs returns the jobs of the package, in the order of its source.
func Jobs(pass *analysis.Pass) []Job {
	f := finder{info: pass.TypesInfo}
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
	info  *types.Info
	found []Job
}

func (f *finder) call(call *ast.CallExpr) {
	fn := typeutil.StaticCallee(f.info, call)
	if fn == nil {
		return
	}
	name := fn.Origin().FullName()
	if name == listener {
		// The call gives a laravel.QueuedListener[E, J], which dispatches a J.
		event := f.info.TypeOf(call).(*types.Named)
		f.add(event.TypeArgs().At(1), true, call.Args[0])
		return
	}
	taker, ok := takers[name]
	args := entry.Args(f.info, call)
	// One call may give all the arguments, as in (*queue.Queue).Dispatch(next()).
	if !ok || taker.first >= len(args) || name == schedule+"Job" && !onParameter(f.info, call) {
		return
	}
	for _, arg := range args[taker.first:] {
		if taker.how == several {
			f.flatten(arg)
		} else {
			f.add(f.info.TypeOf(arg), taker.how == one, arg)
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
	if elements := anyElements(f.info, e); elements != nil {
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
	f.add(t, true, e)
}

// options adds the jobs that lit lists, when it is a laravel.Options.
func (f *finder) options(lit *ast.CompositeLit) {
	if jobtype.Spell(f.info.TypeOf(lit)) != "go.laravel.com.Options" {
		return
	}
	for _, field := range lit.Elts {
		field, ok := field.(*ast.KeyValueExpr)
		if !ok || field.Key.(*ast.Ident).Name != "Jobs" {
			continue
		}
		for _, element := range anyElements(f.info, field.Value) {
			f.add(f.info.TypeOf(element), false, element)
		}
	}
}

// anyElements returns the elements of e when it is a literal such as
// []any{jobs.ProcessPodcast{}}, whose own type doesn't tell theirs.
func anyElements(info *types.Info, e ast.Expr) []ast.Expr {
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

// add adds a value of type t, unless what the queue gets isn't known from t, or
// is no job: nil, or a chain or a batch, which other jobs may be beside.
func (f *finder) add(t types.Type, dispatched bool, at ast.Expr) {
	name := jobtype.Spell(t)
	if types.IsInterface(t) || t == types.Typ[types.UntypedNil] || name == "*"+queue+"Chain" || name == "*"+queue+"PendingBatch" {
		return
	}
	f.found = append(f.found, Job{t, dispatched, at})
}
