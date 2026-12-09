// Package tables defines an analyzer that finds the tables that models'
// TableName methods return, and the columns their RouteKeyName methods
// return, across packages, for the other analyzers.
package tables

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"
)

// Fact is the table that a TableName method returns, or the column that a
// RouteKeyName method returns, recorded where the method is declared so
// that packages that use the model can read it.
type Fact struct {
	Table string
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

func (f *Fact) String() string { return "table " + f.Table }

// Tables maps TableName and RouteKeyName methods, of this package and
// those it imports, to the strings they return.
type Tables map[*types.Func]string

// Lookup returns the string that fn returns, if it's known.
func (t Tables) Lookup(fn *types.Func) (string, bool) {
	table, ok := t[fn.Origin()]
	return table, ok
}

// Analyzer records a Fact for each TableName or RouteKeyName method whose
// body returns one constant string, and gives the Tables it and imported
// packages declare.
var Analyzer = &analysis.Analyzer{
	Name:       "laraveltables",
	Doc:        "find the strings that models' TableName and RouteKeyName methods return",
	Run:        run,
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Tables](),
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			named := fn.Name.Name == "TableName" || fn.Name.Name == "RouteKeyName"
			if !ok || fn.Recv == nil || !named || fn.Body == nil || len(fn.Body.List) != 1 {
				continue
			}
			ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				continue
			}
			tv := pass.TypesInfo.Types[ret.Results[0]]
			obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
			if ok && tv.Value != nil && tv.Value.Kind() == constant.String {
				pass.ExportObjectFact(obj, &Fact{constant.StringVal(tv.Value)})
			}
		}
	}
	tables := Tables{}
	for _, f := range pass.AllObjectFacts() {
		if fn, ok := f.Object.(*types.Func); ok {
			tables[fn] = f.Fact.(*Fact).Table
		}
	}

	return tables, nil
}
