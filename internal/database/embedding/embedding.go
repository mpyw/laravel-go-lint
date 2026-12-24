// Package embedding reports the values that go.laravel.com/db refuses as an
// embedding, such as a []float64, in calls of WhereVectorSimilarTo and
// OrderByVectorDistance of db.Query and of model.Builder. The query keeps the
// error, and the method that runs the query returns it.
package embedding

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// places holds, for each method that hands a value to the framework's
// coerceVectorInput, the place of that value. TestPlacesAreTheFrameworks
// reads them from the framework's source.
var places = map[string]map[string]int{
	call.Query:   {"WhereVectorSimilarTo": 1, "OrderByVectorDistance": 1},
	call.Builder: {"WhereVectorSimilarTo": 1, "OrderByVectorDistance": 1},
}

// The framework's words (db/vector.go:160), with the method's name and the
// type that its %T prints. TestCheckIsTheFrameworks reads them from its source.
const embeddingFormat = "%s expects a string, db.Vector, or []float32, got %s"

// Run reports each value whose type the framework refuses as an embedding.
//
// A method of model.Builder first checks its column, and panics on a wrong
// one, so a call of one is reported only when that check passes.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		place, ok := places[c.Owner][c.Name]
		if !ok || place >= len(c.Args) {
			return
		}
		t := pass.TypesInfo.TypeOf(c.Args[place])
		if types.IsInterface(t) || embeds(t) || !schema.TypeSpellable(t) || !c.ReachesQuery(pass, reader) {
			return
		}
		pass.ReportRangef(c.Args[place], "%s", hint.Add(fmt.Sprintf(embeddingFormat, c.Name, schema.TypeString(t)), convert(t)))
	})
}

// convert is the hint for a []float64, or a pointer to one, which Go can't convert to a
// []float32 at once. It is "" for any other type.
func convert(t types.Type) string {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	s, ok := t.Underlying().(*types.Slice)
	if !ok || !types.Identical(s.Elem().Underlying(), types.Typ[types.Float64]) {
		return ""
	}

	return "make a new []float32, and convert each number to float32"
}

// embeds mirrors the type switch of coerceVectorInput (db/vector.go:144),
// which takes each type itself, and not one defined as it. The type that
// db.Embed returns isn't exported, so a value of it has an interface's type.
func embeds(t types.Type) bool {
	if types.Identical(t, types.Typ[types.String]) || types.Identical(t, types.NewSlice(types.Typ[types.Float32])) {
		return true
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)

	return ok && n.Obj().Name() == "Vector" && n.Obj().Pkg().Path() == call.DB
}
