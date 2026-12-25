// Package program tells what an analyzer needs to report a mistake that only a whole program
// shows, such as a call that another package's option would make right. Each package's fact
// holds what it and all its imports say, and the report is in package main.
package program

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const framework = "go.laravel.com"

// Main gives the name of the main function of a program, or nil for any other package. The
// one that go test writes, whose path ends in .test, is no program of the user's.
func Main(pkg *types.Package) *ast.Ident {
	if pkg.Name() != "main" || strings.HasSuffix(pkg.Path(), ".test") {
		return nil
	}
	main := pkg.Scope().Lookup("main")
	if main == nil {
		return nil
	}

	return &ast.Ident{NamePos: main.Pos(), Name: main.Name()}
}

// Place is the package, the file, and the line of pos, on any machine.
func Place(pass *analysis.Pass, pos token.Pos) string {
	at := pass.Fset.Position(pos)

	return fmt.Sprintf("%s/%s:%d", pass.Pkg.Path(), filepath.Base(at.Filename), at.Line)
}

// ReadsOptions reports whether pkg is the framework's own that makes an application of its
// options, and so names each option. The other packages of the framework, and those that
// extend it, may set an application up as any other package does.
func ReadsOptions(pkg *types.Package) bool {
	return pkg.Path() == framework || pkg.Path() == framework+"/laraveltest"
}

// Facts gives the facts of the packages that a file of the program itself imports. One that
// only a test imports is no part of the program. Each fact holds what is below its package,
// so those of the packages further down, which some drivers give too, add nothing.
func Facts(pass *analysis.Pass) (facts []analysis.PackageFact) {
	imported := map[string]bool{}
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		for _, spec := range file.Imports {
			if name := pass.TypesInfo.PkgNameOf(spec); name != nil {
				imported[name.Imported().Path()] = true
			}
		}
	}
	for _, f := range pass.AllPackageFacts() {
		if imported[f.Package.Path()] {
			facts = append(facts, f)
		}
	}

	return facts
}

// Framework reports whether pkg is one of the framework's. A nil is the package of what Go
// itself declares, such as the method of an error.
func Framework(pkg *types.Package) bool {
	return pkg != nil && (pkg.Path() == framework || strings.HasPrefix(pkg.Path(), framework+"/"))
}

// Option gives the name of the field of laravel.Options that id names, or "". Without the
// options, it gives that of any field of the package.
func Option(info *types.Info, id *ast.Ident) string {
	field, ok := info.Uses[id].(*types.Var)
	if !ok || !field.IsField() || field.Pkg() == nil || field.Pkg().Path() != framework {
		return ""
	}
	options := field.Pkg().Scope().Lookup("Options")
	if options == nil {
		// go vet gives a package only the parts of the framework that its imports refer to.
		// So the field is of another struct, or of a type that is declared as the options
		// are. Its name tells, since no other struct has a field HTTP or Middleware.
		return field.Name()
	}
	for option := range options.Type().Underlying().(*types.Struct).Fields() {
		if option == field {
			return field.Name()
		}
	}

	return ""
}

// Reports are the reports of an analyzer on a package, which another analyzer makes.
type Reports []analysis.Diagnostic

// Messages gives the words of each.
func (r Reports) Messages() (words []string) {
	for _, d := range r {
		words = append(words, d.Message)
	}

	return words
}
