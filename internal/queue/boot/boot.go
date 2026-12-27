// Package boot reports the values that a program lists as its jobs or workflows, and
// that stop the boot: laravel.New returns an error for each. It reads a list that is
// written in place, and one in a variable of a package, such as jobs.All, also from
// another package. Line numbers are those of go.laravel.com v0.7.0.
package boot

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/queue/workflow"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// A Fact holds the types in the list that a variable starts as, and the errors that
// stop the boot of an application whose jobs, or whose workflows, they are. A type is a
// job or a workflow and never both, so nearly every list has errors as one of the two.
type Fact struct {
	Jobs, Workflows []string
	// Listed has the jobtype.Name of each type in the list that has one.
	Listed []string
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Lists are the variables that hold a list, of a package and of those that it
// imports. A list of any type that has a name has errors as one of the two, so it is
// among them.
type Lists map[*types.Var]*Fact

// Analyzer records the Fact of each variable of a package that starts as a literal
// such as []any{jobs.ProcessPodcast{}}, and gives the Lists. It reads no function,
// but for the few that such a list needs.
var Analyzer = &analysis.Analyzer{
	Name:       "laravellists",
	Doc:        "find the lists of jobs and workflows, and those that stop the boot",
	Run:        func(pass *analysis.Pass) (any, error) { return read(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Lists](),
}

func read(pass *analysis.Pass) Lists {
	lists := Lists{}
	for _, fact := range pass.AllObjectFacts() {
		lists[fact.Object.(*types.Var)] = fact.Fact.(*Fact)
	}
	for _, set := range pass.TypesInfo.InitOrder {
		fact := &Fact{}
		for _, element := range dispatch.Elements(pass.TypesInfo, set.Rhs) {
			t := pass.TypesInfo.TypeOf(element)
			if types.IsInterface(t) {
				continue
			}
			fact.Jobs = append(fact.Jobs, jobs.errors(pass, t)...)
			fact.Workflows = append(fact.Workflows, workflows.errors(pass, t)...)
			if name := jobtype.Name(t); name != "" {
				fact.Listed = append(fact.Listed, name)
			}
		}
		v := set.Lhs[0]
		changed := func(file *ast.File) bool {
			return variable.Changed(pass.TypesInfo, file, v) || changesElement(pass.TypesInfo, file, v)
		}
		if len(fact.Jobs)+len(fact.Workflows) == 0 || slices.ContainsFunc(pass.Files, changed) {
			continue
		}
		lists[v] = fact
		pass.ExportObjectFact(v, fact)
	}

	return lists
}

// changesElement reports whether file assigns an element of the list v, as in
// All[0] = jobs.Ping{}, or takes the address of one.
func changesElement(info *types.Info, file *ast.File, v *types.Var) bool {
	element := func(e ast.Expr) bool {
		index, ok := ast.Unparen(e).(*ast.IndexExpr)
		if !ok {
			return false
		}
		id, ok := ast.Unparen(index.X).(*ast.Ident)

		return ok && info.Uses[id] == v
	}
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			found = found || slices.ContainsFunc(n.Lhs, element)
		case *ast.UnaryExpr:
			found = found || n.Op == token.AND && element(n.X)
		}

		return !found
	})

	return found
}

// A kind is what a list holds: jobs or workflows.
type kind struct {
	// field is that of laravel.Options.
	field string
	// none is the error for a nil.
	none string
	// refusals gives the errors for a value of type t.
	refusals func(pass *analysis.Pass, t types.Type) []refusal
	// of gives the errors of a list in a variable.
	of func(fact *Fact) []string
}

// A refusal is an error that stops the boot, with %s for the type of the value, and what
// hint.Add adds to it.
type refusal struct{ words, hint string }

var (
	jobs = kind{
		"Jobs",
		"a job is nil: list a value of each job type, such as jobs.ProcessPodcast{}",
		refuseJob,
		func(fact *Fact) []string { return fact.Jobs },
	}
	workflows = kind{
		"Workflows",
		"a workflow is nil: list a value of each workflow type, such as workflows.OnboardUser{}",
		refuseWorkflow,
		func(fact *Fact) []string { return fact.Workflows },
	}
)

// errors gives the errors for a listed value of type t, but for those that name a
// type whose text isn't known.
func (k kind) errors(pass *analysis.Pass, t types.Type) (all []string) {
	if t == types.Typ[types.UntypedNil] {
		return []string{k.none}
	}
	for _, r := range k.refusals(pass, t) {
		if words := hint.Add(schema.TypeWords(r.words, t), r.hint); words != "" {
			all = append(all, words)
		}
	}

	return all
}

// Jobs reports each of values that stops the boot, and each job that does in a
// variable that the package gives an application as its jobs.
func Jobs(pass *analysis.Pass, values []dispatch.Value) { report(pass, values, jobs) }

// Workflows does the same for workflows.
func Workflows(pass *analysis.Pass, values []dispatch.Value) { report(pass, values, workflows) }

func report(pass *analysis.Pass, values []dispatch.Value, k kind) {
	for _, value := range values {
		if !value.InList() {
			continue
		}
		for _, words := range k.errors(pass, value.Type) {
			pass.ReportRangef(value.At, "%s", words)
		}
	}
	lists := pass.ResultOf[Analyzer].(Lists)
	for _, list := range dispatch.Lists(pass, k.field) {
		if fact := lists[list.Var]; fact != nil {
			for _, words := range k.of(fact) {
				pass.ReportRangef(list.At, "%s", words)
			}
		}
	}
}

// A signature is what define says that a method takes.
type signature struct {
	name, takes string
	allowed     []string
}

// jobSignatures are those of the methods of a job or a callback, in the order in which
// define checks them (queue/job.go:320-359), and jobNames those methods in the order of
// jobMethodNames (:262).
var (
	jobSignatures = []signature{
		{"Middleware", "no arguments and returns []queue.Middleware", []string{"() []go.laravel.com/queue.Middleware"}},
		{"UniqueID", "no arguments and returns a string", []string{"() string"}},
		{"DebounceID", "no arguments and returns a string", []string{"() string"}},
		{"JobName", "no arguments and returns a string", []string{"() string"}},
		{jobOptions, "no arguments and returns queue.Options", []string{optionsSignature}},
		{jobtype.Handle, "(ctx context.Context) and returns an error", []string{jobtype.HandleSignature}},
		failed,
		{"Then", "(ctx context.Context) or (ctx context.Context, batch *queue.Batch) and returns an error", handle.Callbacks["Then"]},
		{"Catch", "(ctx context.Context, err error) or (ctx context.Context, batch *queue.Batch, err error) and returns an error", handle.Callbacks["Catch"]},
		{"Finally", "(ctx context.Context) or (ctx context.Context, batch *queue.Batch) and returns an error", handle.Callbacks["Finally"]},
	}
	jobNames = []string{jobtype.Handle, jobtype.Failed, "Then", "Catch", "Finally", "Middleware", "UniqueID", "DebounceID", "JobName", jobOptions}
)

// workflowSignatures are those of the methods of a workflow that define checks before its
// Handle (workflow/workflow.go:253-264), and workflowNames all its methods in the order of
// workflowMethodNames (:218).
var (
	workflowSignatures = []signature{
		{"WorkflowName", "no arguments and returns a string", []string{"() string"}},
		{"WorkflowOptions", "no arguments and returns workflow.Options", []string{"() go.laravel.com/workflow.Options"}},
	}
	workflowNames = []string{jobtype.Handle, jobtype.Failed, "WorkflowName", "WorkflowOptions"}
)

const (
	jobOptions       = "JobOptions"
	optionsSignature = "() go.laravel.com/queue.Options"
)

// failed is that of the Failed method, which a job and a workflow may have.
var failed = signature{jobtype.Failed, "(ctx context.Context, err error) and returns an error", []string{jobtype.FailedSignature}}

// wrong reports whether t has the method with another signature.
func (s signature) wrong(t types.Type) bool {
	got := jobtype.Signature(t, s.name)

	return got != "" && !slices.Contains(s.allowed, got)
}

// refusal is the error for the method, with a hint.
func (s signature) refusal(fix string) refusal {
	return refusal{"the method %s." + s.name + " has the wrong signature: it takes " + s.takes, fix}
}

// pointed gives the errors for the methods called names that only a pointer to t has,
// whatever their signatures. The who says what would ignore them.
func pointed(t types.Type, names []string, who string) (all []refusal) {
	for _, name := range names {
		if jobtype.PointerSignature(t, name) != "" {
			all = append(all, refusal{"the method %[1]s." + name + " has a pointer receiver, so " + who + " would ignore it: use a value receiver, or register a *%[1]s instead", ""})
		}
	}

	return all
}

// OnPointer reports whether a value of type t in a list of jobs, or of workflows, stops the
// boot for a method that only its pointer has.
func OnPointer(t types.Type, workflows bool) bool {
	names := jobNames
	if workflows {
		names = workflowNames
	}

	return len(pointed(t, names, "")) > 0
}

// refuseJob gives the errors that define returns for a job (queue/job.go:270), all at
// once. An empty JobName and a queue tag that it refuses aren't read. Either comes
// before the errors of a type that is no job, or a job and a callback, which hold
// once it is gone.
func refuseJob(pass *analysis.Pass, t types.Type) (all []refusal) {
	all = pointed(t, jobNames, "the queue")
	for _, method := range jobSignatures {
		if method.wrong(t) {
			all = append(all, method.refusal(redeclare(pass, t, method.name, method.allowed)))
		}
	}
	job, callback := jobtype.IsJob(t), handle.IsCallback(t)
	switch {
	case len(all) > 0:
	case !job && !callback:
		all = append(all, refusal{"%s isn't a job or a callback: give it a method Handle(ctx context.Context) error", ""})
	case job && callback:
		all = append(all, refusal{"%s is a job and a callback: give its Then, Catch, or Finally to a type of its own", ""})
	}
	if set := options(pass, t); (set["Unique"] || set["UniqueFor"]) && set["DebounceFor"] {
		all = append(all, refusal{"the job %s can't be both unique and debounced: choose Unique or UniqueFor to keep the first dispatch, or DebounceFor to keep the latest", ""})
	}

	return all
}

// redeclare is the hint for the method called name of t, which has none of the signatures
// allowed. What the framework says that it takes reads as what it takes now.
func redeclare(pass *analysis.Pass, t types.Type, name string, allowed []string) string {
	_, ends := handle.Callbacks[name]
	switch {
	case name == jobtype.Handle && jobtype.IsWorkflow(t):
		return jobtype.Or("list it with the workflows", jobtype.Redeclare(pass, t, name, allowed[0]))
	// With the right signature too, the boot would refuse a job that is a callback.
	case name == jobtype.Handle && handle.IsCallback(t), ends && jobtype.Method(t, jobtype.Handle) != nil:
		return jobtype.Fix(pass, t, name, "", "it", "rename %s, or give it to a type of its own: a job can't be a callback too")
	}
	signature := allowed[0]
	// The method of a callback that takes the batch keeps it.
	if ends && strings.Contains(jobtype.Signature(t, name), "go.laravel.com/queue.Batch") {
		signature = allowed[1]
	}

	return jobtype.Redeclare(pass, t, name, signature)
}

// refuseWorkflow gives the errors that define returns for a workflow (workflow/workflow.go:225),
// all at once. An empty WorkflowName has one beside them, and isn't read.
func refuseWorkflow(pass *analysis.Pass, t types.Type) (all []refusal) {
	all = pointed(t, workflowNames, "workflows")
	for _, method := range workflowSignatures {
		if method.wrong(t) {
			all = append(all, method.refusal(jobtype.Redeclare(pass, t, method.name, method.allowed[0])))
		}
	}
	switch {
	case jobtype.IsWorkflow(t), jobtype.PointerSignature(t, jobtype.Handle) != "":
	case jobtype.Method(t, jobtype.Handle) == nil:
		all = append(all, refusal{"%s isn't a workflow: give it a method Handle(run *workflow.Run) error", ""})
	default:
		fix := workflow.Redeclare(pass, t)
		// It may be a job that is listed in the wrong place.
		if jobtype.IsJob(t) {
			fix = jobtype.Or(fix, "list it with the jobs")
		}
		all = append(all, refusal{"the method %s.Handle has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error", fix})
	}
	if failed.wrong(t) {
		all = append(all, failed.refusal(jobtype.Redeclare(pass, t, failed.name, failed.allowed[0])))
	}

	return all
}

// options gives the fields of queue.Options that a job of type t is known to set to
// true, or to a positive constant: those of the literal that its JobOptions returns,
// when the package declares it.
func options(pass *analysis.Pass, t types.Type) map[string]bool {
	set := map[string]bool{}
	if jobtype.Signature(t, jobOptions) != optionsSignature {
		return set
	}
	literal := optional.Returned(pass, jobtype.Method(t, jobOptions).Origin())
	if literal == nil {
		return set
	}
	for _, element := range literal.Elts {
		if field, ok := element.(*ast.KeyValueExpr); ok {
			set[field.Key.(*ast.Ident).Name] = positive(pass.TypesInfo.Types[field.Value].Value)
		}
	}

	return set
}

// positive reports whether value is known to be true or more than zero.
func positive(value constant.Value) bool {
	switch {
	case value == nil:
		return false
	case value.Kind() == constant.Bool:
		return constant.BoolVal(value)
	}

	return value.Kind() == constant.Int && constant.Sign(value) > 0
}
