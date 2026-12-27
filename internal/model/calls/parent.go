package calls

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// A RefusedParent is a value given to a factory's For or Recycle that the
// framework's modelValue (factory/factory.go:621-634 of go.laravel.com
// v0.6.0) panics on.
type RefusedParent struct {
	Expr ast.Expr
	// Type is the value's type, or the model's for a ZeroID.
	Type types.Type
	// ZeroID reports that the value is a model whose ID is zero. Otherwise
	// it isn't a model.
	ZeroID bool
}

// givenParent returns the model of the parent that call, a call of For,
// gives: M for a *factory.Factory[M], or the struct of a struct or a pointer
// to one. For a parent that For panics on, it returns that parent instead,
// and for one it can't judge, neither. pkg is the factory package.
//
//declscope:shared // calls.go reads the parent that For checks
func givenParent(info *types.Info, call *ast.CallExpr, pkg *types.Package) (types.Type, []RefusedParent) {
	if len(call.Args) == 0 {
		// A method expression, given its arguments by one call.
		return nil, nil
	}
	arg := call.Args[0]
	t := info.TypeOf(arg)
	// For asks whether the parent is its creator interface before anything
	// else. A struct that embeds a factory is one too, whose model isn't
	// read here.
	if types.NewMethodSet(t).Lookup(pkg, "modelType") != nil {
		if n, ok := types.Unalias(deref(t)).(*types.Named); ok && n.Obj().Pkg() == pkg && n.Obj().Name() == "Factory" {
			return n.TypeArgs().At(0), nil
		}
		return nil, nil
	}
	model, id := parentID(info, arg)
	if id == parentIDSet {
		return model, nil
	}

	return nil, refuseParent(arg, model, id)
}

// recycledParents returns the arguments of call, a call of Recycle, that it
// panics on. Recycle reads each element of a slice, whose length the
// analyzer doesn't know. It takes a factory as any other struct, and never
// uses it.
//
//declscope:shared // calls.go reads the models that Recycle checks
func recycledParents(info *types.Info, call *ast.CallExpr) []RefusedParent {
	if call.Ellipsis.IsValid() {
		return nil
	}
	var refused []RefusedParent
	for _, arg := range call.Args {
		if _, slice := info.TypeOf(arg).Underlying().(*types.Slice); slice {
			continue
		}
		model, id := parentID(info, arg)
		refused = append(refused, refuseParent(arg, model, id)...)
	}

	return refused
}

// refuseParent returns arg, whose parentID is t and id, when modelValue
// panics on it. It isn't for a tuple, the results of one call that gives
// every argument.
func refuseParent(arg ast.Expr, t types.Type, id parentIDState) []RefusedParent {
	if id != parentIDZero && id != parentNotModel {
		return nil
	}

	return []RefusedParent{{arg, t, id == parentIDZero}}
}

// A parentIDState is what modelValue finds in a value.
type parentIDState int

const (
	// parentIDUnknown is a value that the analyzer can't judge, or that
	// panics in other words.
	parentIDUnknown parentIDState = iota
	// parentIDSet is a model that modelValue returns. A model that isn't
	// written out in the call is taken to be one, as a pointer in a
	// variable is taken to be non-nil, since the checks after modelValue
	// need it.
	parentIDSet
	// parentIDZero is a model whose ID is zero.
	parentIDZero
	// parentNotModel is a value that is neither a struct nor a pointer to
	// one, or a nil pointer.
	parentNotModel
)

// parentID returns what modelValue finds in arg, with the type that its
// message names: the struct's for a model, and arg's own otherwise.
func parentID(info *types.Info, arg ast.Expr) (types.Type, parentIDState) {
	t := info.TypeOf(arg)
	if types.IsInterface(t) {
		return nil, parentIDUnknown
	}
	model := t
	if p, ok := t.Underlying().(*types.Pointer); ok {
		model = p.Elem()
	}
	if _, ok := model.Underlying().(*types.Struct); !ok || parentNil(info, parentOperand(info, arg)) {
		return t, parentNotModel
	}
	index, ok := schema.ColumnID(model)
	if !ok {
		// modelValue takes a struct without an ID.
		return model, parentIDSet
	}

	return model, parentIDAt(info, arg, index)
}

// parentIDAt returns what reflect finds in the field at index of e, a
// struct or a pointer to one. It panics on a nil embedded pointer on the
// way.
func parentIDAt(info *types.Info, e ast.Expr, index []int) parentIDState {
	e = parentOperand(info, e)
	switch e := e.(type) {
	case *ast.Ident:
		if parentNil(info, e) {
			return parentIDUnknown
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return parentIDAt(info, e.X, index)
		}
	case *ast.StarExpr:
		return parentIDAt(info, e.X, index)
	case *ast.CallExpr:
		if b, ok := typeutil.Callee(info, e).(*types.Builtin); !ok || b.Name() != "new" {
			return parentIDSet
		}
		if info.Types[e.Args[0]].IsType() {
			return parentZeroAt(info.TypeOf(e.Args[0]), index)
		}
		return parentIDAt(info, e.Args[0], index)
	case *ast.CompositeLit:
		if _, ok := info.TypeOf(e).Underlying().(*types.Struct); !ok {
			// A type parameter's literal, converted to a struct.
			return parentIDUnknown
		}
		value, field, rest := parentElement(info, e, index)
		switch {
		case value == nil:
			return parentZeroAt(info.TypeOf(e), index)
		case len(rest) > 0:
			return parentIDAt(info, value, rest)
		case parentZero(info, value, field.Type()):
			return parentIDZero
		}
	}

	return parentIDSet
}

// parentElement returns the value that lit, a struct's literal, gives a field
// on the way to the one at index, with that field and the index from there on.
// The value is nil when lit gives none of them. A key may name the field of an
// embedded struct.
func parentElement(info *types.Info, lit *ast.CompositeLit, index []int) (value ast.Expr, field *types.Var, rest []int) {
	t := info.TypeOf(lit)
	for depth, i := range index {
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		field = t.Underlying().(*types.Struct).Field(i)
		for at, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			switch {
			case !ok && at == index[0]:
				// A literal without keys gives every field.
				return elt, field, index[1:]
			case ok && info.Uses[kv.Key.(*ast.Ident)].(*types.Var).Origin() == field.Origin():
				return kv.Value, field, index[depth+1:]
			}
		}
		t = field.Type()
	}

	return nil, nil, nil
}

// parentZeroAt returns what reflect finds in the field at index of the
// zero value of t, whose pointers are nil.
func parentZeroAt(t types.Type, index []int) parentIDState {
	for _, i := range index {
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			return parentIDUnknown
		}
		t = st.Field(i).Type()
	}

	return parentIDZero
}

// parentZero reports whether e, given to a field of type t, is known to be
// what reflect's IsZero calls zero: a constant zero, a nil, or a literal of
// a struct or an array with no elements, such as uuid.UUID{}. A field of an
// interface type is zero only when it is nil, not when it holds a zero.
func parentZero(info *types.Info, e ast.Expr, t types.Type) bool {
	if types.IsInterface(t) {
		return parentNil(info, ast.Unparen(e))
	}
	if v := info.Types[e].Value; v != nil {
		if v.Kind() == constant.String {
			return constant.StringVal(v) == ""
		}
		// ToComplex makes a bool Unknown, whose sign is 1.
		return constant.Sign(constant.ToComplex(v)) == 0
	}
	e = parentOperand(info, e)
	if lit, ok := e.(*ast.CompositeLit); ok {
		// An empty slice or map isn't nil, so it isn't zero.
		switch info.TypeOf(lit).Underlying().(type) {
		case *types.Struct, *types.Array:
			return len(lit.Elts) == 0
		}
	}

	return parentNil(info, e)
}

// parentNil reports whether e is the predeclared nil. The type checker gives
// a nil the type it is converted to, so its type doesn't tell.
func parentNil(info *types.Info, e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	if !ok {
		return false
	}
	_, null := info.Uses[id].(*types.Nil)

	return null
}

// parentOperand returns e without its parentheses and the conversions
// around it, which change neither a struct's fields nor whether a pointer
// is nil. It keeps a conversion of an unsafe.Pointer, which may change both.
func parentOperand(info *types.Info, e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		call, ok := e.(*ast.CallExpr)
		if !ok || !info.Types[call.Fun].IsType() {
			return e
		}
		if b, ok := info.TypeOf(call.Args[0]).Underlying().(*types.Basic); ok && b.Kind() == types.UnsafePointer {
			return e
		}
		e = call.Args[0]
	}
}
