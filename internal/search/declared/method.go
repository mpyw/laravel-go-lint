package declared

import (
	"go/types"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// readDocumentMethod mirrors documentOf (search/search.go:252): the struct that the
// SearchDocument method of a pointer to the model returns takes the model's place.
// name is the model's, as reflect's Name gives it.
//
//declscope:shared // declared.go reads the document before the tags
func (m *Model) readDocumentMethod(name string) {
	sig := m.methodSignature("SearchDocument")
	if sig == nil {
		return
	}
	fix := methodHint("SearchDocument")
	// The type of a variadic parameter is a slice.
	if sig.Params().Len() == 1 && jobtype.Spell(sig.Params().At(0).Type()) == "context.Context" &&
		sig.Results().Len() == 2 && jobtype.Spell(sig.Results().At(1).Type()) == "error" {
		if doc := sig.Results().At(0).Type(); methodStruct(doc) {
			m.tagged, m.document = doc, true
			return
		}
		// The method has the signature already, but for what its document is.
		if doc, ok := types.Unalias(sig.Results().At(0).Type()).(*types.Named); ok && doc.Obj().Pkg() == sig.Recv().Pkg() {
			fix = schema.TypeWords("make %s a struct", doc)
		}
	}
	m.unread = true
	m.problem(fix, "%s's SearchDocument has the wrong signature: it's func (%s) SearchDocument(ctx context.Context) (%[2]sDocument, error), returning a struct with search tags", m.typ, name)
}

// readMethods mirrors the checks of the other methods (search/search.go:215). s is
// the schema of the model.
//
//declscope:shared // declared.go reads the methods after the tags
func (m *Model) readMethods(reader *schema.Reader, s *schema.Model) {
	const wrong = "%s's %s has the wrong signature: it's func (%s) %[2]s"
	if name := "SearchIndexed"; m.methodSignature(name) != nil {
		builder, found := reader.ScopeModel(m.typ, name)
		if !found || builder != nil && builder.Usable() && !types.Identical(builder.Model, s.Model) {
			m.problem(methodHint(name), wrong+"(q *model.Builder[%[3]s]) *model.Builder[%[3]s]", m.typ, name, s.Name)
		}
		if param := m.methodEmbedsBuilder(name); param != nil {
			m.problem("", "a search on the database engine finds the rows that %s's %s leaves out, since the method takes a %s: declare it as func (%s) %[2]s(q *model.Builder[%[4]s]) *model.Builder[%[4]s]", m.typ, name, param, s.Name)
		}
	}
	if name := "SearchEmbeddingDimensions"; !methodReturns(m.methodSignature(name), 0, types.Int) {
		m.problem(methodHint(name), wrong+"() int", m.typ, name, s.Name)
	}
	if name := "SearchEmbeddingInput"; !methodReturns(m.methodSignature(name), 0, types.String) {
		m.problem(methodHint(name), wrong+"() string", m.typ, name, s.Name)
	}
	name := "SearchNeedsReindex"
	sig := m.methodSignature(name)
	switch {
	case !methodReturns(sig, 1, types.Bool):
		m.problem(methodHint(name), wrong+"(e model.Updated[%[3]s]) bool", m.typ, name, s.Name)
	case sig == nil || m.methodTakesUpdated(sig):
	case methodStruct(sig.Params().At(0).Type()):
		m.problem(methodHint(name), wrong+"(e model.Updated[%[3]s]) bool", m.typ, name, s.Name)
	default:
		// New looks for the fields of the parameter's type before it looks at its
		// kind, and reflect panics on a type without fields.
		m.problem("", "laravel.New panics on %s's %s, since its parameter isn't a struct: declare it as func (%s) %[2]s(e model.Updated[%[3]s]) bool", m.typ, name, s.Name)
	}
}

// methodHint is the hint for a method with a wrong signature. What the framework calls
// its signature is the one that it wants, and reads as the one that the method has.
func methodHint(name string) string {
	return "declare " + name + " with this signature, not the one it has now"
}

// methodSignature returns the signature of the method called name of a pointer to
// the model, or nil when it has none. New finds a method with either receiver.
func (m *Model) methodSignature(name string) *types.Signature {
	if method := jobtype.Method(types.NewPointer(m.typ), name); method != nil {
		return method.Signature()
	}

	return nil
}

// methodEmbedsBuilder returns the parameter of the method called name when it is a pointer
// to a struct that embeds the model's builder, and the method returns the same. New takes
// such a method (scopeOf, model/relation.go:604), and a sync calls it, but a search asks
// for the one signature (indexedQuery, search/query.go:479), and says nothing when the
// method has another.
func (m *Model) methodEmbedsBuilder(name string) types.Type {
	sig := m.methodSignature(name)
	if sig.Params().Len() != 1 || sig.Results().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), sig.Results().At(0).Type()) {
		return nil
	}
	param := sig.Params().At(0).Type()
	pointer, ok := param.Underlying().(*types.Pointer)
	if !ok {
		return nil
	}
	fields, ok := pointer.Elem().Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	// Another embedded struct may have methods of the same names.
	var embedded []*types.Var
	for f := range fields.Fields() {
		if f.Embedded() {
			embedded = append(embedded, f)
		}
	}
	if len(embedded) != 1 {
		return nil
	}
	builder, ok := types.Unalias(embedded[0].Type()).(*types.Named)
	if !ok || jobtype.Spell(builder) != "go.laravel.com/model.Builder" || !types.Identical(builder.TypeArgs().At(0), m.typ) {
		return nil
	}

	return param
}

func methodStruct(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)

	return ok
}

// methodReturns reports whether sig, when the method is there, takes so many
// parameters and returns one value of kind, whose type may have a name of its own.
func methodReturns(sig *types.Signature, params int, kind types.BasicKind) bool {
	if sig == nil {
		return true
	}
	if sig.Params().Len() != params || sig.Results().Len() != 1 {
		return false
	}
	basic, ok := sig.Results().At(0).Type().Underlying().(*types.Basic)

	return ok && basic.Kind() == kind
}

// methodTakesUpdated mirrors takesUpdated (search/search.go:266): model.Updated is
// the one struct of package model with the fields that it looks for.
func (m *Model) methodTakesUpdated(sig *types.Signature) bool {
	n, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Named)

	return ok && jobtype.Spell(n) == "go.laravel.com/model.Updated" && types.Identical(n.TypeArgs().At(0), m.typ)
}
