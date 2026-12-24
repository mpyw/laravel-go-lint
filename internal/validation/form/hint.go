// The hints read the problems that the walks find, so they join their namespace.
//
//declscope:namespace form

package form

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// Hint says what to change where the framework's words don't, or "" where they do, or
// where no fix is certain. They advise to call an Authorize method from the form's own,
// and panic all the same as long as the type that has it is where it is.
func (p *Problem) Hint(pass *analysis.Pass) string {
	switch p.Web {
	case unboundInterface:
		return p.uploadHint(pass)
	case nestedMethod:
		return schema.TypeWords("calling it isn't enough: this panics as long as %s has an Authorize method", p.args...)
	case nestedInterface:
		return schema.TypeWords("calling it isn't enough: this panics as long as %s embeds %s", p.args...)
	case hiddenStruct, hiddenType, embeddedNonStruct:
		return p.fieldHint(pass)
	}

	return ""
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

// fieldHint is the hint for an embedded type whose Authorize method the framework can't
// run. A field with a name has no such problem: the framework skips one that isn't
// exported, and looks for no method of one that isn't a struct. There is no hint for a
// pointer, which may be nil when the form's method calls the other, nor for a struct that
// embeds the type with the method, which may be a pointer or an interface that is nil.
func (p *Problem) fieldHint(pass *analysis.Pass) string {
	declared := p.embed.Origin()
	_, isPointer := declared.Type().Underlying().(*types.Pointer)
	_, own := methodNamed(declared.Type(), "Authorize")
	if isPointer || !own || p.nested || !hint.Ours(pass, declared.Pkg()) {
		return ""
	}
	spelled := types.TypeString(declared.Type(), func(pkg *types.Package) string {
		if pkg == declared.Pkg() {
			return ""
		}

		return pkg.Name()
	})

	return "to call it, don't embed it: write the field as " + declared.Name() + " " + spelled
}

// NilInterface is the name of the embedded interface that a form made by the call leaves
// nil, or "" for any other problem.
func (p *Problem) NilInterface() string {
	if p.Web != nilInterface {
		return ""
	}

	return p.embed.Name()
}
