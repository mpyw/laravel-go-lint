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

// Framework reports whether pkg is one of the framework's.
func Framework(pkg *types.Package) bool {
	return pkg.Path() == framework || strings.HasPrefix(pkg.Path(), framework+"/")
}

// Option gives the name of the field of laravel.Options that id names, or "".
func Option(info *types.Info, id *ast.Ident) string {
	field, ok := info.Uses[id].(*types.Var)
	if !ok || !field.IsField() || field.Pkg() == nil || field.Pkg().Path() != framework {
		return ""
	}
	for option := range field.Pkg().Scope().Lookup("Options").Type().Underlying().(*types.Struct).Fields() {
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
