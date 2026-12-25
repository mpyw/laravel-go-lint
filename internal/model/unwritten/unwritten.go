// Package unwritten reports the fields that a model's Updating hook sets and that are
// never written, such as
//
//	func (p *Post) Updating(ctx context.Context, values db.Values) error {
//		p.Slug = slug(p.Title)
//		return nil
//	}
//
// model.Update and model.Save write values, after the hook has added to it
// (model/write.go:448). A field of the model that the hook sets is never read, so the
// row keeps what it had. A Creating hook does write its fields. Line numbers are
// those of go.laravel.com v0.5.0.
//
// A field is reported only when nothing may write it: its column is no key of values
// that the hook reads or writes, the hook reads the field nowhere else, and neither the
// model nor values is given to anything.
package unwritten

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

const report = "model.Update and model.Save don't write this to %[1]s, since they write values, not what Updating sets on the model: set values[%[1]q] instead"

// Run reports each such field of each Updating hook of the package.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		check(pass, n.(*ast.FuncDecl))
	})
}

// check reads a method that is an Updating hook.
func check(pass *analysis.Pass, fn *ast.FuncDecl) {
	info := pass.TypesInfo
	method, ok := info.Defs[fn.Name].(*types.Func)
	if !ok || fn.Recv == nil || fn.Body == nil || fn.Name.Name != "Updating" || !hook(method.Signature()) ||
		len(fn.Recv.List[0].Names) == 0 {
		return
	}
	recv := info.Defs[fn.Recv.List[0].Names[0]]
	model := method.Signature().Recv().Type()
	if pointer, ok := model.(*types.Pointer); ok {
		model = pointer.Elem()
	}
	if _, ok := model.Underlying().(*types.Struct); !ok || recv == nil {
		return
	}
	// A method that the package calls may be called for its fields.
	for _, used := range info.Uses {
		// A call of a generic type's method uses an instance of it.
		if f, ok := used.(*types.Func); ok && f.Origin() == method {
			return
		}
	}
	columns, _ := schema.ColumnFields(model)
	key, ok := schema.ColumnID(model)
	if !ok {
		return
	}
	var values types.Object
	if params := fn.Type.Params.List; len(params) == 2 && len(params[1].Names) == 1 {
		values = info.Defs[params[1].Names[0]]
	} else if len(params) == 1 && len(params[0].Names) == 2 {
		values = info.Defs[params[0].Names[1]]
	}
	h := &body{info: info, recv: recv, values: values, keys: map[string]bool{}, set: map[*types.Var]ast.Expr{}, read: map[*types.Var]bool{}}
	ast.Inspect(fn.Body, h.visit)
	if h.given {
		return
	}
	for _, c := range columns {
		// The key finds the row, so there is no advice for it.
		if to := h.set[c.Field]; to != nil && !h.read[c.Field] && !h.keys[c.Column] && !slices.Equal(c.Index, key) {
			pass.ReportRangef(to, report, c.Column)
		}
	}
}

// hook reports whether s is the signature of an Updating hook.
func hook(s *types.Signature) bool {
	params, results := s.Params(), s.Results()

	return params.Len() == 2 && results.Len() == 1 &&
		types.TypeString(params.At(0).Type(), nil) == "context.Context" &&
		types.TypeString(params.At(1).Type(), nil) == "go.laravel.com/db.Values" &&
		types.TypeString(results.At(0).Type(), nil) == "error"
}

// A body is what the body of a hook does with the model and values.
type body struct {
	info         *types.Info
	recv, values types.Object
	// keys are the columns that the hook names in values.
	keys map[string]bool
	// set holds the first assignment to each field of the model, and read the fields
	// that are used in any other way.
	set  map[*types.Var]ast.Expr
	read map[*types.Var]bool
	// given reports that the model or values may be used elsewhere.
	given bool
}

func (h *body) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		h.assignment(n.Lhs, n.Rhs)

		return false
	case *ast.IncDecStmt:
		h.assignment([]ast.Expr{n.X}, nil)

		return false
	case *ast.IndexExpr:
		if h.isValues(n.X) {
			h.key(n.Index)
			ast.Inspect(n.Index, h.visit)

			return false
		}
	case *ast.CallExpr:
		builtin, ok := ast.Unparen(n.Fun).(*ast.Ident)
		if !ok || h.info.Uses[builtin] == nil || h.info.Uses[builtin].Parent() != types.Universe || len(n.Args) == 0 || !h.isValues(n.Args[0]) {
			break
		}
		switch builtin.Name {
		case "delete":
			h.key(n.Args[1])

			return false
		case "len":
			return false
		}
	case *ast.SelectorExpr:
		if field := h.field(n); field != nil {
			h.read[field] = true

			return false
		}
	case *ast.Ident:
		// A method, or anything else that is given the model or values.
		h.given = h.given || h.info.Uses[n] != nil && (h.info.Uses[n] == h.recv || h.info.Uses[n] == h.values)
	}

	return true
}

// assignment reads an assignment to to. A field that is set from itself, as in
// p.Slug = lower(p.Slug), is not read by that.
func (h *body) assignment(to, from []ast.Expr) {
	var set []*types.Var
	for _, e := range to {
		selector, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if field := h.field(selector); ok && field != nil {
			set = append(set, field)
			if h.set[field] == nil {
				h.set[field] = e
			}

			continue
		}
		ast.Inspect(e, h.visit)
	}
	read := h.read
	h.read = map[*types.Var]bool{}
	for _, e := range from {
		ast.Inspect(e, h.visit)
	}
	for field := range h.read {
		if !slices.Contains(set, field) {
			read[field] = true
		}
	}
	h.read = read
}

// field is the field of the model that selector, which may be nil, selects, or nil.
func (h *body) field(selector *ast.SelectorExpr) *types.Var {
	if selector == nil {
		return nil
	}
	if x, ok := ast.Unparen(selector.X).(*ast.Ident); !ok || h.info.Uses[x] != h.recv {
		return nil
	}
	field, _ := h.info.Uses[selector.Sel].(*types.Var)

	return field
}

func (h *body) isValues(e ast.Expr) bool {
	name, ok := ast.Unparen(e).(*ast.Ident)

	return ok && h.values != nil && h.info.Uses[name] == h.values
}

// key notes a key of values. One that isn't a constant may be any column.
func (h *body) key(e ast.Expr) {
	value := h.info.Types[e].Value
	if value == nil {
		h.given = true

		return
	}
	h.keys[constant.StringVal(value)] = true
}
