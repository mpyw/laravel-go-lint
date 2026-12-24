// Package printed tells what the framework's words hold for a value, for any
// area.
package printed

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Of is what %v prints for e, when e is nil or a constant that fmt prints
// without calling a method of its type. A constant that isn't a text, a whole
// number, or a bool has no text here.
func Of(info *types.Info, e ast.Expr) (string, bool) {
	tv := info.Types[e]
	if tv.IsNil() {
		return "<nil>", true
	}
	if tv.Value == nil || types.NewMethodSet(tv.Type).Len() > 0 {
		return "", false
	}
	switch kind := tv.Type.Underlying().(*types.Basic).Info(); {
	case kind&types.IsString != 0:
		return constant.StringVal(tv.Value), true
	case kind&(types.IsInteger|types.IsBoolean) != 0:
		return tv.Value.ExactString(), true
	}

	return "", false
}
