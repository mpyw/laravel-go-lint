// Package services reports the services that an application registers as a type
// one pointer away from the one that laravel.ServicesOf asks for, such as those
// of a constructor that returns a *Services. Line numbers are those of
// go.laravel.com v0.5.0.
//
// ServicesOf takes the first of the application's services that is a T
// (laravel.go:822-829), so a T and a *T are two types, and one never gives the
// other. laravel.BuildServices keeps a pointer to what its function returns
// (:803-809), so a function that returns a *T gives a **T.
//
// The code that asks is mostly a From function beside the type, which the
// package that registers it imports. So what a package asks for is a fact, which
// the packages that import it read.
package services

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

const laravel = "go.laravel.com"

// A Fact is the types of the services that a package asks for with
// laravel.ServicesOf, and those of the ones that it registers.
type Fact struct {
	Asked, Registered []string
	// Unknown is whether it registers one of a type that it doesn't show.
	Unknown bool
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

func (f *Fact) String() string {
	return fmt.Sprintf("asks for %q, registers %q", f.Asked, f.Registered)
}

// add adds what another package's fact says.
func (f *Fact) add(other Fact) {
	f.Asked = append(f.Asked, other.Asked...)
	f.Registered = append(f.Registered, other.Registered...)
	f.Unknown = f.Unknown || other.Unknown
}

// A registration gives an application services of the type held. Built is
// whether laravel.BuildServices does, which keeps a pointer.
type registration struct {
	at    ast.Node
	held  types.Type
	built bool
}

// Run reports each registration of a package whose type is one pointer away from
// one that the package, or one that it imports, asks for. When either is seen to
// register the type that is asked for, the code that asks may run in an
// application that has it, and there is no report.
func Run(pass *analysis.Pass) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == laravel }) {
		return
	}
	fact, registrations := read(pass)
	own := fact
	pass.ExportPackageFact(&own)
	for _, p := range pass.Pkg.Imports() {
		var imported Fact
		if pass.ImportPackageFact(p, &imported) {
			fact.add(imported)
		}
	}
	if fact.Unknown {
		return
	}
	for _, r := range registrations {
		near := []types.Type{types.NewPointer(r.held)}
		// What asks for an interface may find another of the services.
		if value := pointee(r.held); value != nil && !types.IsInterface(value) {
			near = append(near, value)
		}
		for _, asked := range near {
			if name := nameOf(asked); slices.Contains(fact.Asked, name) && !slices.Contains(fact.Registered, name) {
				pass.ReportRangef(r.at, "%s", r.words(asked))
			}
		}
	}
}

// read finds what a package asks for and registers. It leaves out a registered
// type whose text isn't known, such as one with a type parameter.
func read(pass *analysis.Pass) (fact Fact, registrations []registration) {
	register := func(at ast.Node, held types.Type, built bool) {
		if schema.TypeSpellable(held) {
			fact.Registered = append(fact.Registered, nameOf(held))
			registrations = append(registrations, registration{at, held, built})
		}
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.Ident)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.Ident:
			fn, ok := pass.TypesInfo.Uses[n].(*types.Func)
			if !ok {
				return
			}
			switch fn.FullName() {
			case laravel + ".ServicesOf":
				fact.Asked = append(fact.Asked, nameOf(pass.TypesInfo.Instances[n].TypeArgs.At(0)))
			case laravel + ".BuildServices":
				register(n, types.NewPointer(pass.TypesInfo.Instances[n].TypeArgs.At(0)), true)
			}
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(pass.TypesInfo, n)
			if fn == nil || fn.FullName() != "(*"+laravel+".Registrar).Services" {
				return
			}
			// A method expression is given the registrar first.
			value := n.Args[len(n.Args)-1]
			held := pass.TypesInfo.TypeOf(value)
			if types.IsInterface(held) {
				fact.Unknown = true
				return
			}
			register(value, held, false)
		}
	})

	return fact, registrations
}

// nameOf is a type's name with its package's path.
func nameOf(t types.Type) string { return types.TypeString(t, nil) }

// pointee is the type that t is a pointer to, or nil when t is no pointer.
func pointee(t types.Type) types.Type {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return pointer.Elem()
	}

	return nil
}

// words says that a registration doesn't give the services that are asked for,
// and the fix: one of the two is changed, so that both are a plain pointer.
func (r registration) words(asked types.Type) string {
	const format = "the application holds its services as %s, so laravel.ServicesOf[%s] panics: "
	value := pointee(asked)
	switch {
	case value == nil || pointee(value) != nil:
		return schema.TypeWords(format+"read them with laravel.ServicesOf[%s]", r.held, asked, r.held)
	case r.built:
		return schema.TypeWords(format+"laravel.BuildServices keeps a pointer to what its function returns, so return %s", r.held, asked, value)
	}

	return schema.TypeWords(format+"register %s", r.held, asked, asked)
}
