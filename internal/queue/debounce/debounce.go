// Package debounce reports a debounced job about one record that has no DebounceID,
// such as type Reindex struct{ PostID int64 } whose options set DebounceFor. The
// job's name is then its ID (queue/queue.go:662), so a dispatch for post 2 makes the
// worker remove the one that waits for post 1 (queue/debounce.go:84). Nothing fails.
// Line numbers are those of go.laravel.com v0.6.0.
//
// A job with more than the record may rightly run once for all, as one that rebuilds
// a report that someone asked for, so only a job whose one stored field is the record
// is reported, and not when the field tells of the dispatch, a version, or who asked.
// The name of a field doesn't show what the job works on: RebuildSitemap{PostID} may
// only log the post that caused it. So the job's Handle must write that very record, and
// call nothing that may do more.
package debounce

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const report = "a dispatch of %[1]s replaces the waiting one of any other %[2]s, since %[1]s has no DebounceID: " +
	"declare DebounceID() string on %[1]s, and return %[3]s"

// passing are the words of a field's name that say that the field may tell more of the
// dispatch than of a record: which run it belongs to, which version or point in time
// is the latest, or who asked. A job with only such a field rightly gives way to the
// next one, as Deploy{BuildID} does.
var passing = []string{
	// The dispatch.
	"attempt", "batch", "causation", "corr", "correlation", "cursor", "dispatch", "event", "execution", "export", "import",
	"instance", "invocation", "job", "message", "msg", "operation", "parent", "pipeline", "process", "req", "request",
	"run", "session", "span", "task", "trace", "transaction", "trigger", "tx", "webhook", "worker", "workflow",
	// A version, or a point in time.
	"artifact", "build", "change", "changeset", "checkpoint", "commit", "config", "current", "deploy", "deployment",
	"generation", "image", "last", "latest", "max", "new", "newest", "release", "revision", "sequence", "since", "snapshot", "sync", "version",
	// Who asked.
	"account", "actor", "admin", "author", "by", "caller", "causer", "client", "creator", "customer", "editor",
	"employee", "initiator", "member", "operator", "owner", "requester", "requestor", "sender", "staff",
}

const (
	models  = "go.laravel.com/model."
	builder = "(*go.laravel.com/model.Builder[T])."
)

var (
	// writes are the functions that write the model that they are given.
	writes = []string{models + "Save", models + "Update", models + "Increment", models + "Decrement", models + "Delete"}
	// queryWrites are the methods that write each row of a query, and queryReads those
	// that load one.
	queryWrites = []string{builder + "Update", builder + "UpdateFrom", builder + "Increment", builder + "Decrement", builder + "Delete"}
	queryReads  = []string{builder + "First", builder + "Sole"}
	// harmless are the methods of a query that load no row and write none.
	harmless = []string{builder + "Count", builder + "CountDistinct", builder + "Exists"}
	// plain are the packages whose functions do nothing to other records.
	plain = []string{"errors", "fmt", "go.laravel.com/date", "log", "log/slog", "strconv", "strings", "time"}
)

// Run reports the DebounceFor of each such job's options. A package that calls
// JobOptions itself may change what it returns.
func Run(pass *analysis.Pass) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || method.Name.Name != "JobOptions" || method.Body == nil || dispatch.InTest(pass, method.Pos()) {
				continue
			}
			fn := pass.TypesInfo.Defs[method.Name].(*types.Func)
			results := fn.Signature().Results()
			if results.Len() != 1 || !typename.Is(results.At(0).Type(), "go.laravel.com/queue.Options") || jobtype.Called(pass, fn) {
				continue
			}
			// A method's receiver is a type with a name.
			job := types.Unalias(jobtype.Declarer(fn)).(*types.Named)
			subject, returns, ok := about(pass, job)
			if !ok {
				continue
			}
			name := job.Obj().Name()
			ast.Inspect(method.Body, func(n ast.Node) bool {
				if result, ok := n.(*ast.ReturnStmt); ok && len(result.Results) == 1 {
					if literal, ok := ast.Unparen(result.Results[0]).(*ast.CompositeLit); ok {
						if field := debounced(pass.TypesInfo, literal); field != nil {
							pass.ReportRangef(field, report, name, subject, returns)
						}
					}
				}
				_, nested := n.(*ast.FuncLit)

				return !nested
			})
		}
	}
}

// debounced returns the field DebounceFor of literal, a queue.Options, when it is a
// constant wait.
func debounced(info *types.Info, literal *ast.CompositeLit) *ast.KeyValueExpr {
	for _, element := range literal.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok || field.Key.(*ast.Ident).Name != "DebounceFor" {
			continue
		}
		if value := info.Types[field.Value].Value; value != nil && constant.Sign(value) > 0 {
			return field
		}
	}

	return nil
}

// about reports whether job is a job about one record that has no DebounceID: the
// only field that it stores names the record, and its Handle works on that. It gives what differs between two of
// its dispatches, and what a DebounceID returns for it.
func about(pass *analysis.Pass, job *types.Named) (subject, returns string, ok bool) {
	// A method with a pointer receiver is package optional's to report.
	methods := types.NewMethodSet(types.NewPointer(job))
	s, structural := job.Underlying().(*types.Struct)
	if !structural || !jobtype.IsJob(types.NewPointer(job)) || methods.Lookup(nil, "DebounceID") != nil || embedded(pass, job) {
		return "", "", false
	}
	var stored []int
	for i := range s.NumFields() {
		field := s.Field(i)
		if field.Embedded() {
			return "", "", false
		}
		if field.Exported() && reflect.StructTag(s.Tag(i)).Get("json") != "-" {
			stored = append(stored, i)
		}
	}
	if len(stored) != 1 {
		return "", "", false
	}
	name := s.Field(stored[0]).Name()
	model := reflect.StructTag(s.Tag(stored[0])).Get("queue") == "model"
	record, isID := strings.CutSuffix(name, "ID")
	if !model && !isID || passes(record, model) || !worksOn(pass, job, name, model) {
		return "", "", false
	}
	if model {
		return name, "the ID of " + name, true
	}

	return name, "the " + name + " as text", true
}

// passes reports whether name, a field's without its ID, has a word of passing. An ID
// of a user may be of who asked too, and a user's model is what the job is about.
func passes(name string, model bool) bool {
	start := 0
	runes := []rune(name)
	for i := range runes {
		// A word ends before the next capital, and at the last of several: HTTPRequest.
		if i+1 < len(runes) && (!unicode.IsUpper(runes[i+1]) || unicode.IsUpper(runes[i]) && (i+2 == len(runes) || !unicode.IsLower(runes[i+2]))) {
			continue
		}
		word := strings.ToLower(string(runes[start : i+1]))
		if slices.Contains(passing, word) || word == "user" && !model {
			return true
		}
		start = i + 1
	}

	return false
}

// embedded reports whether a struct of the package embeds job, which may then have a
// DebounceID of its own.
func embedded(pass *analysis.Pass, job *types.Named) bool {
	for _, value := range pass.TypesInfo.Types {
		s, ok := value.Type.(*types.Struct)
		if !ok || !value.IsType() {
			continue
		}
		for field := range s.Fields() {
			t := types.Unalias(field.Type())
			if pointer, ok := t.(*types.Pointer); ok {
				t = types.Unalias(pointer.Elem())
			}
			if named, ok := t.(*types.Named); ok && field.Embedded() && named.Obj() == job.Obj() {
				return true
			}
		}
	}
	return false
}

// A handler is the Handle method of a job.
type handler struct {
	info *types.Info
	job  *types.Var
	// field is the name of the job's one stored field, and model says that it holds the
	// record, not its ID.
	field string
	model bool
	// loaded are the variables that hold the record.
	loaded map[types.Object]bool
}

// worksOn reports whether the Handle of job writes the record of its field, and calls
// nothing that may do more. A job that only logs the field, or loads the record and
// then rebuilds everything, may have it as the cause of its run, and one wait for all is
// then right. A function of the application may do so too, so a call of one is enough
// for a no.
func worksOn(pass *analysis.Pass, job *types.Named, field string, model bool) bool {
	// The caller knows that the type is a job, so it has the method.
	method := optional.Declared(pass, jobtype.Method(types.NewPointer(job), jobtype.Handle).Origin())
	if method == nil || dispatch.InTest(pass, method.Pos()) || len(method.Recv.List[0].Names) == 0 {
		return false
	}
	receiver := pass.TypesInfo.Defs[method.Recv.List[0].Names[0]].(*types.Var)
	if variable.Changed(pass.TypesInfo, method.Body, receiver) {
		return false
	}
	h := handler{pass.TypesInfo, receiver, field, model, map[types.Object]bool{}}
	h.load(method.Body)

	return h.only(method.Body)
}

// load finds the variables that body declares with the record.
func (h handler) load(body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok && len(assign.Rhs) == 1 {
			if call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr); ok && h.loads(call) {
				if id, ok := assign.Lhs[0].(*ast.Ident); ok && h.info.Defs[id] != nil {
					h.loaded[h.info.Defs[id]] = true
				}
			}
		}

		return true
	})
}

// only reports whether body writes the record, and does nothing that may be about more.
func (h handler) only(body *ast.BlockStmt) bool {
	written, more := false, false
	// given are the arguments that give the record to a write.
	given := map[ast.Expr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			more = true
		case *ast.AssignStmt:
			more = more || slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool { return h.holds(e) || h.isField(e) })
		case *ast.UnaryExpr:
			// Other code may put another record there.
			more = more || n.Op == token.AND && !given[n] && (h.holds(n) || h.isField(n.X))
		case *ast.CallExpr:
			switch {
			case h.writes(n):
				written = true
				if len(n.Args) > 1 {
					given[ast.Unparen(n.Args[1])] = true
				}
			case !h.loads(n) && !h.harmless(n):
				more = true
			}
		}

		return !more
	})

	return written && !more
}

// loads reports whether call loads the record by the field.
func (h handler) loads(call *ast.CallExpr) bool {
	return h.name(call) == models+"Find" && len(call.Args) == 2 && h.isField(call.Args[1]) || h.queries(call, queryReads)
}

// writes reports whether call writes the record.
func (h handler) writes(call *ast.CallExpr) bool {
	return slices.Contains(writes, h.name(call)) && len(call.Args) > 1 && h.holds(call.Args[1]) || h.queries(call, queryWrites)
}

// queries reports whether call is one of methods on model.Query[T]().WhereEq("id", j.PostID),
// and on nothing longer, which may be about more rows.
func (h handler) queries(call *ast.CallExpr, methods []string) bool {
	if !slices.Contains(methods, h.name(call)) {
		return false
	}
	where := calledOn(call)
	if where == nil || h.name(where) != builder+"WhereEq" || len(where.Args) != 2 || !h.isField(where.Args[1]) {
		return false
	}
	column := h.info.Types[where.Args[0]].Value
	query := calledOn(where)

	return column != nil && constant.StringVal(column) == "id" && query != nil && h.name(query) == models+"Query"
}

// calledOn returns the call whose result call, one of a method, is made on, or nil.
func calledOn(call *ast.CallExpr) *ast.CallExpr {
	of, _ := ast.Unparen(ast.Unparen(call.Fun).(*ast.SelectorExpr).X).(*ast.CallExpr)

	return of
}

// harmless reports whether call does nothing to a record: a conversion, a builtin, a
// function of plain, or one that builds a query or counts its rows.
func (h handler) harmless(call *ast.CallExpr) bool {
	if fun := h.info.Types[call.Fun]; fun.IsType() || fun.IsBuiltin() {
		return true
	}
	fn := typeutil.StaticCallee(h.info, call)
	if fn == nil {
		return false
	}
	results := fn.Origin().Signature().Results()

	return slices.Contains(plain, fn.Pkg().Path()) || slices.Contains(harmless, h.name(call)) ||
		fn.Pkg().Path()+"." == models && results.Len() == 1 && typename.Is(results.At(0).Type(), "*go.laravel.com/model.Builder")
}

// name returns the full name of the function that call calls, or "".
func (h handler) name(call *ast.CallExpr) string {
	if fn := typeutil.StaticCallee(h.info, call); fn != nil {
		return fn.Origin().FullName()
	}

	return ""
}

// holds reports whether e is the record, its address, or what it points to.
func (h handler) holds(e ast.Expr) bool {
	e = ast.Unparen(e)
	switch pointer := e.(type) {
	case *ast.UnaryExpr:
		e = ast.Unparen(pointer.X)
	case *ast.StarExpr:
		e = ast.Unparen(pointer.X)
	}
	if id, ok := e.(*ast.Ident); ok {
		return h.loaded[h.info.Uses[id]]
	}

	return h.model && h.isField(e)
}

// isField reports whether e is the field of the job.
func (h handler) isField(e ast.Expr) bool {
	selector, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != h.field {
		return false
	}
	id, ok := ast.Unparen(selector.X).(*ast.Ident)

	return ok && h.info.Uses[id] == h.job
}
