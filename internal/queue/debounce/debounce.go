// Package debounce reports a debounced job about one record that has no DebounceID,
// such as type Reindex struct{ PostID int64 } whose options set DebounceFor. The
// job's name is then its ID (queue/queue.go:626), so a dispatch for post 2 makes the
// worker remove the one that waits for post 1 (queue/debounce.go:84). Nothing fails.
// Line numbers are those of go.laravel.com v0.5.0.
//
// A job with more than the record may rightly run once for all, as one that rebuilds
// a report that someone asked for, so only a job whose one stored field is the record
// is reported, and not when the field tells of the dispatch, a version, or who asked.
package debounce

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const report = "a dispatch of %[1]s removes the one that still waits, also one for another %[2]s, since %[1]s has no DebounceID: " +
	"declare DebounceID() string on %[1]s that returns %[3]s"

// passing are the words of a field's name that say that the field may tell more of the
// dispatch than of a record: which run it belongs to, which version or point in time
// is the latest, or who asked. A job with only such a field rightly gives way to the
// next one, as Deploy{BuildID} does.
var passing = []string{
	// The dispatch.
	"attempt", "batch", "causation", "correlation", "cursor", "dispatch", "event", "execution", "export", "import",
	"instance", "invocation", "job", "message", "operation", "parent", "pipeline", "process", "request", "run",
	"session", "span", "task", "trace", "transaction", "trigger", "webhook", "worker", "workflow",
	// A version, or a point in time.
	"build", "changeset", "checkpoint", "commit", "current", "deploy", "deployment", "generation", "last", "latest",
	"max", "new", "newest", "release", "revision", "sequence", "since", "snapshot", "sync", "version",
	// Who asked.
	"account", "actor", "admin", "author", "by", "caller", "causer", "creator", "editor", "employee", "initiator",
	"member", "operator", "requester", "requestor", "sender", "staff",
}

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
			if results.Len() != 1 || jobtype.Spell(results.At(0).Type()) != "go.laravel.com/queue.Options" || jobtype.Called(pass, fn) {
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
// only field that it stores names the record. It gives what differs between two of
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
	if !model && !isID || passes(record, model) {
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
