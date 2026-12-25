// Package wholemodel reports the fields of a workflow that are tagged queue:"model". Only a
// job's tag is read (modelsOf, queue/models.go:92), so the run stores the whole model, and
// every step sees the row as it was at the start. Nothing says so. Line numbers are those
// of go.laravel.com v0.5.0.
package wholemodel

import (
	"go/ast"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each of these fields in the types that the package declares with the Handle
// method of a workflow.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.TypeSpec)(nil)}, func(n ast.Node) {
		spec := n.(*ast.TypeSpec)
		literal, ok := ast.Unparen(spec.Type).(*ast.StructType)
		if !ok || spec.Assign.IsValid() {
			return
		}
		t := pass.TypesInfo.Defs[spec.Name].Type()
		if !jobtype.IsWorkflow(types.NewPointer(t)) {
			return
		}
		s := t.Underlying().(*types.Struct)
		i := 0
		for _, field := range literal.Fields.List {
			tag, tagged := reflect.StructTag(s.Tag(i)).Lookup("queue")
			// An embedded field has no name.
			i += max(1, len(field.Names))
			if what, _, _ := strings.Cut(tag, ","); !tagged || what != "model" {
				continue
			}
			name := types.ExprString(field.Type)
			if len(field.Names) > 0 {
				name = field.Names[0].Name
			}
			pass.ReportRangef(field, `a run of %s never reads the row of %s again, since only a job's tag queue:"model" is read, and a workflow stores the whole model as JSON: give the workflow the ID of the model instead, and read the model in each step that needs it`, jobtype.Text(t), name)
		}
	})
}
