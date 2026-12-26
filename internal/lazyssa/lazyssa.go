// Package lazyssa builds the SSA form of a package only when a check asks for it, for any
// area. Most packages have nothing for the checks that need it, and buildssa takes longer
// than all else that is done with a package.
package lazyssa

import (
	"reflect"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/ssa"
)

// Analyzer gives the function that Functions calls.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelssa",
	Doc:        "build the SSA form of a package when another analyzer asks for it",
	Requires:   buildssa.Analyzer.Requires,
	ResultType: reflect.TypeFor[func() []*ssa.Function](),
	Run: func(pass *analysis.Pass) (any, error) {
		own := *pass

		return sync.OnceValue(func() []*ssa.Function {
			result, err := buildssa.Analyzer.Run(&own)
			if err != nil {
				panic(err)
			}

			return result.(*buildssa.SSA).SrcFuncs
		}), nil
	},
}

// Functions are the functions of the package in SSA form, or none when its code doesn't name
// the function or the variable called name of the package path. Its analyzer requires Analyzer.
func Functions(pass *analysis.Pass, path, name string) []*ssa.Function {
	for _, object := range pass.TypesInfo.Uses {
		if object.Name() == name && object.Pkg() != nil && object.Pkg().Path() == path {
			return pass.ResultOf[Analyzer].(func() []*ssa.Function)()
		}
	}

	return nil
}
