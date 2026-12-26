// The hints read the problems that the walks find, so they join their namespace.
//
//declscope:namespace form

package form

import (
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
)

// Hint says what to change where the framework's words don't, or "" where they do, or
// where no fix is certain. They advise to call an Authorize method from the form's own,
// and panic all the same as long as the type that has it is where it is. The hints say
// what to do beside the call, and never to take the method off its type: that may be a
// form too, which everyone could then send.
func (p *Problem) Hint(pass *analysis.Pass) string {
	switch p.Web {
	case unboundInterface:
		return p.uploadHint(pass)
	case nestedMethod, nestedInterface:
		return p.nestedHint(pass)
	case hiddenType, embeddedNonStruct:
		return p.fieldHint(pass)
	}
	switch p.format {
	case hiddenStructRules:
		return p.exportHint(pass)
	case hiddenInterfaceRules, hiddenTypeRules, ignoredStructRules, embeddedTypeRules:
		return p.nameHint(pass)
	case textRules:
		return p.scalarHint(pass)
	}

	return ""
}

// nestedHint is the hint for a type inside the form that has an Authorize method. It names
// the field, since the report may be at the call. There is none for a type that the call
// gives as a type argument, or for a field of another module.
func (p *Problem) nestedHint(pass *analysis.Pass) string {
	if len(p.Places) == 0 || !hint.Ours(pass, p.Places[0].Pkg()) {
		return ""
	}

	return "calling it isn't enough: also give the field " + p.Places[0].Name() + " a type without an Authorize method"
}

// uploadHint is the hint for a field of an interface that stands for an upload, or of a
// list of them. Input binds an upload to another type.
func (p *Problem) uploadHint(pass *analysis.Pass) string {
	t := p.unbound.Type()
	list, isList := types.Unalias(t).(*types.Slice)
	switch {
	case !hint.Ours(pass, p.unbound.Pkg()):
		return ""
	case isUploadHint(t):
		return "for an upload, use *web.Upload"
	case isList && isUploadHint(list.Elem()):
		return "for uploads, use []*web.Upload"
	}

	return ""
}

// isUploadHint reports whether t is the interface that validation's rules read an upload
// as, or the one of the standard library.
func isUploadHint(t types.Type) bool {
	return isDeclared(t, validationPath, "File") || isDeclared(t, "mime/multipart", "File")
}

// fieldHint is the hint for an embedded type that isn't a struct, whose Authorize method
// the framework can't run. It looks for no method of a field with a name, so then the call
// from the form's own method is all that runs it, and the hint starts with that. There is
// no hint for a pointer, which may be nil in the call, and for a type with a Rules method,
// which nothing runs in a field with a name.
func (p *Problem) fieldHint(pass *analysis.Pass) string {
	declared := p.embed.Origin()
	_, isPointer := declared.Type().Underlying().(*types.Pointer)
	if isPointer || mayHaveMethod(declared.Type(), "Rules") || p.nested || !hint.Ours(pass, declared.Pkg()) {
		return ""
	}

	return "make that call, since nothing else runs it, and write the field as " + written(declared)
}

// exportHint is the hint for an unexported embedded struct with a Rules method. The
// framework runs the method once the type is exported, and panics on it before that, also
// when the form's own Rules method calls it. There is no hint when the field has the name
// of an alias, for which the type may be exported already, or when the framework refuses
// or may refuse the exported type too, as it does for one that is tagged json:"-".
func (p *Problem) exportHint(pass *analysis.Pass) string {
	declared := p.embed.Origin()
	inner := deref(declared.Type())
	named, ok := types.Unalias(inner).(*types.Named)
	if !ok || named.Obj().Name() != declared.Name() || !hint.Editable(pass, named) || jsonName(p.tag()) == "-" || mayHaveMethod(inner, "Authorize") || readsText(inner) {
		return ""
	}
	if exported := (walk{schema: true}); exported.visit(inner, false, nil, nil) {
		return ""
	}

	return "calling it isn't enough: export the type"
}

// nameHint is the hint for another embedded type with a Rules method. The framework looks
// for no such method in a field with a name, so then only the form's own rules run. There is
// no hint for a type with an Authorize method, which nothing runs in a field with a name.
// A tag stays, since without a json:"-" input could fill the fields.
func (p *Problem) nameHint(pass *analysis.Pass) string {
	declared := p.embed.Origin()
	if mayHaveMethod(deref(declared.Type()), "Authorize") || !hint.Ours(pass, declared.Pkg()) {
		return ""
	}
	kept := ""
	if p.tag() != "" {
		kept = ", with its tag"
	}

	return "defining it isn't enough: also write the field as " + written(declared) + kept
}

// tag is the tag of the embedded field.
func (p *Problem) tag() string {
	st := p.Type.Underlying().(*types.Struct)

	return st.Tag(slices.Index(slices.Collect(st.Fields()), p.embed))
}

// scalarHint is the hint for a struct that reads text and has a Rules method. The framework
// panics on the method also when the form has rules for the field. The hint doesn't say to
// take the method off its type, which may be a form too. The form itself is walked as a
// struct, so a field always holds this one. There is no hint for a field of another module.
func (p *Problem) scalarHint(pass *analysis.Pass) string {
	if !hint.Ours(pass, p.Places[0].Pkg()) {
		return ""
	}

	return "also give the field " + p.Places[0].Name() + " a type without a Rules method"
}

// written is the declaration of an embedded field as one with a name.
func written(declared *types.Var) string {
	return declared.Name() + " " + types.TypeString(declared.Type(), func(pkg *types.Package) string {
		if pkg == declared.Pkg() {
			return ""
		}

		return pkg.Name()
	})
}

// NilInterface is the name of the embedded interface that a form made by the call leaves
// nil, or "" for any other problem.
func (p *Problem) NilInterface() string {
	if p.Web != nilInterface {
		return ""
	}

	return p.embed.Name()
}
