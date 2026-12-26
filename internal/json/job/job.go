// Package job reports the jobs and the callbacks that go.laravel.com/queue stores
// as JSON, and that encoding/json/v2 can't encode, such as one with a
// time.Duration field, or can't decode, such as one with a value in an interface with
// methods. A dispatch of the first fails, and one of the second fails later, in the
// worker.
package job

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each dispatch of a job, and each callback of a batch or a chain, that
// can't be encoded, or that the worker can't decode. The queue looks for the job's
// Handle method first (encode, queue/queue.go:601), so package handle reports one
// without it. A job that is only listed isn't encoded. The sync connection decodes the
// job too, and so do the fakes of a test (readBack, queue/models.go:381).
func Run(pass *analysis.Pass) {
	for _, job := range dispatch.Jobs(pass) {
		if job.How != dispatch.Listed && jobtype.IsJob(job.Type) {
			report(pass, job, stored.Value{Act: "dispatch of %s", Back: "the queue can't read %s back", In: "Handle"})
		}
	}
	for _, callback := range dispatch.Callbacks(pass) {
		if handle.IsCallback(callback.Type) {
			report(pass, callback, stored.Value{Act: "dispatch with the callback %s", Back: "the queue can't read the callback %s back", In: "the callback's method"})
		}
	}
}

// report reports value, which v has the words for.
func report(pass *analysis.Pass, value dispatch.Value, v stored.Value) {
	e := value.At.(ast.Expr)
	as := stored.Pointed(value.Type, e)
	// The queue stores the struct that a pointer points to (marshal, queue/job.go:407).
	if s, ok := as.Underlying().(*types.Struct); ok {
		as = keyed(as, s)
	}
	v.At, v.Type, v.As, v.Expr, v.Kept = value.At, value.Type, as, e, Asks(value.Type, asked)
	stored.Report(pass, v)
}

// asked are the methods that the dispatch calls on the job that it is given, before it is
// stored (encode, queue/queue.go:613, :620, :627).
var asked = []string{"JobOptions", "UniqueID", "DebounceID"}

// Asks reports whether one of the methods called names, which the framework calls on a
// value of type t before it is stored, may read a field of it. One whose receiver has no
// name reads none.
func Asks(t types.Type, names []string) bool {
	return slices.ContainsFunc(names, func(name string) bool {
		method := jobtype.Method(t, name)

		return method != nil && !slices.Contains([]string{"", "_"}, method.Signature().Recv().Name())
	})
}

// keyed returns the type that the queue encodes a job of the struct type t as. One
// with fields tagged queue:"model" is stored as a struct of its exported fields, in
// which each of those holds the key of its model (modelsOf, queue/models.go:83). The
// key's type isn't read here, so a type parameter stands for it, of which encode.Find
// knows nothing. An interface wouldn't do: json/v2 refuses a string option on one, and
// takes it on a key that is a number. The boot refuses a job with such a field
// that is unexported or has another tag, or with an embedded field beside it, and says
// so in other words.
func keyed(t types.Type, s *types.Struct) types.Type {
	unknown := types.NewTypeParam(types.NewTypeName(token.NoPos, nil, "Key", nil), types.NewInterfaceType(nil, nil))
	var fields []*types.Var
	var tags []string
	models, embeds := false, false
	for i := range s.NumFields() {
		f := s.Field(i)
		tag, tagged := reflect.StructTag(s.Tag(i)).Lookup("queue")
		switch {
		case tagged:
			if what, _, _ := strings.Cut(tag, ","); what != "model" || !f.Exported() || f.Embedded() {
				return unknown
			}
			models = true
			f = types.NewField(f.Pos(), f.Pkg(), f.Name(), unknown, false)
		case f.Embedded():
			embeds = true
		case !f.Exported():
			continue
		}
		fields, tags = append(fields, f), append(tags, s.Tag(i))
	}
	switch {
	case !models:
		return t
	case embeds:
		return unknown
	}

	return types.NewStruct(fields, tags)
}
