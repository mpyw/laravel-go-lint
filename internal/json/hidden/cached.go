package hidden

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

const cache = "go.laravel.com/cache"

// cachedReads are the functions whose first result may be a value that the cache holds,
// each with the name that a report gives it. Get reads JSON each time, and Remember and
// Flexible give the function's value, whole, only on the call that runs it
// (cache/cache.go:171, :382, :405).
var cachedReads = map[string]string{}

func init() {
	for _, name := range []string{"Get", "Pull", "Remember", "Flexible"} {
		cachedReads[cache+"."+name] = "cache." + name
		cachedReads["(*"+cache+".Cache)."+name] = "cache." + name
	}
}

// Cached reports the first use of such a column of a model that a variable gets from the
// cache: a read of it, or model.Save, which empties it in the row.
func Cached(pass *analysis.Pass) {
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push {
			cachedModel(pass, reader, n.(*ast.AssignStmt), stack)
		}

		return true
	})
}

// cachedModel reports the variable that assign declares for a model of the cache.
func cachedModel(pass *analysis.Pass, reader *schema.Reader, assign *ast.AssignStmt, stack []ast.Node) {
	call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok || assign.Tok != token.DEFINE {
		return
	}
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil {
		return
	}
	from := cachedReads[fn.Origin().FullName()]
	// A value that lasts no time isn't stored (cache/cache.go:230-232). The duration is
	// before the function.
	if from == "" || (from == "cache.Remember" || from == "cache.Flexible") && len(call.Args) > 3 && lasts(pass.TypesInfo, call.Args[len(call.Args)-2]) {
		return
	}
	// A variable that is there already isn't declared by it.
	v, ok := pass.TypesInfo.Defs[assign.Lhs[0].(*ast.Ident)].(*types.Var)
	if !ok {
		return
	}
	model := cachedType(reader, v.Type())
	if model == nil {
		return
	}
	columns, others := columnsOf(model.Type)
	if columns == nil {
		return
	}
	// The statement is in the body of a function.
	var body *ast.BlockStmt
	for _, n := range slices.Backward(stack) {
		switch f := n.(type) {
		case *ast.FuncDecl:
			body = f.Body
		case *ast.FuncLit:
			body = f.Body
		default:
			continue
		}

		break
	}
	u := cachedUse(pass, body, v, model, columns, others)
	if u == nil {
		return
	}
	var names, tags []string
	for _, c := range u.columns {
		names, tags = append(names, c.name), append(tags, c.tagged)
	}
	what := types.ExprString(u.at.(ast.Expr)) + " is empty when the model comes from the cache"
	if u.saves {
		what = "model.Save empties " + listed(names) + " in the row of a model that comes from the cache"
	}
	pass.ReportRangef(u.at, `%s, since %s reads it from JSON, which leaves out %s for the tag json:"-": cache its ID, and find the model by it`, what, from, listed(slices.Compact(tags)))
}

// lasts reports whether d is a constant that isn't positive.
func lasts(info *types.Info, d ast.Expr) bool {
	value := info.Types[d].Value

	return value != nil && constant.Sign(value) <= 0
}

// cachedType is the model of t, itself or a pointer's, when JSON may hold it, or nil.
func cachedType(reader *schema.Reader, t types.Type) *schema.Model {
	s := types.NewStruct([]*types.Var{types.NewField(token.NoPos, nil, "Model", t, false)}, nil)

	return stored(reader, s, 0)
}

// cachedUse is the first use of one of columns through v, or nil.
func cachedUse(pass *analysis.Pass, body *ast.BlockStmt, v *types.Var, model *schema.Model, columns, others []column) *use {
	r := reader{info: pass.TypesInfo, parents: parentsIn(body), columns: columns, stored: others}
	for _, id := range r.named(v, body) {
		r.model(id)
	}
	uses, saved := r.kept(), r.saved()
	for _, copied := range r.copies {
		if saved.IsValid() && saved < copied.Pos() {
			// It is a copy of the row.
			continue
		}
		c := reader{info: r.info, parents: r.parents, columns: columns, stored: others, filled: slices.Clone(r.filled)}
		for _, id := range c.named(copied, body) {
			c.model(id)
		}
		if !c.unsure {
			uses = append(uses, c.kept()...)
		}
	}
	if r.unsure {
		return nil
	}

	return earliest(model, uses)
}
