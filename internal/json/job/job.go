// Package job reports the jobs and the callbacks that go.laravel.com/queue stores
// as JSON, and that encoding/json/v2 can't encode, such as one with a
// time.Duration field. Each dispatch of one fails, on the sync connection too.
package job

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each dispatch of a job, and each callback of a batch or a chain, that
// can't be encoded. The queue looks for the job's Handle method first (encode,
// queue/queue.go:601), so package handle reports one without it. A job that is only
// listed isn't encoded.
func Run(pass *analysis.Pass) {
	for _, job := range dispatch.Jobs(pass) {
		if job.How != dispatch.Listed && jobtype.IsJob(job.Type) {
			report(pass, job, "every dispatch of %s fails, since ")
		}
	}
	for _, callback := range dispatch.Callbacks(pass) {
		if handle.IsCallback(callback.Type) {
			report(pass, callback, "every dispatch with the callback %s fails, since ")
		}
	}
}

func report(pass *analysis.Pass, value dispatch.Value, format string) {
	failure := encode.Find(stored(value))
	if failure == nil {
		return
	}
	if words := schema.TypeWords(format, value.Type); words != "" {
		pass.ReportRangef(value.At, "%s", words+failure.Words())
	}
}

// stored returns the type that the queue encodes value as (marshal,
// queue/job.go:407), which is a pointer when it may be nil: json/v2 encodes a nil
// job as null.
func stored(value dispatch.Value) types.Type {
	t := value.Type
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		address, ok := ast.Unparen(value.At.(ast.Expr)).(*ast.UnaryExpr)
		if !ok || address.Op != token.AND {
			return t
		}
		t = pointer.Elem()
	}
	if s, ok := t.Underlying().(*types.Struct); ok {
		return keyed(t, s)
	}

	return t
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
