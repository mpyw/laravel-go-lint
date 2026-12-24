// The hints read the problems that the walks find, so they join their namespace.
//
//declscope:namespace form

package form

import (
	"go/types"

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
	spelled := types.TypeString(declared.Type(), func(pkg *types.Package) string {
		if pkg == declared.Pkg() {
			return ""
		}

		return pkg.Name()
	})

	return "make that call, since nothing else runs it, and write the field as " + declared.Name() + " " + spelled
}

// NilInterface is the name of the embedded interface that a form made by the call leaves
// nil, or "" for any other problem.
func (p *Problem) NilInterface() string {
	if p.Web != nilInterface {
		return ""
	}

	return p.embed.Name()
}
