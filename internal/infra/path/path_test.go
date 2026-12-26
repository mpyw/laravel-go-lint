package path

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

func storage(t *testing.T) *packages.Package {
	t.Helper()

	return framework.Routing(t).Imports["go.laravel.com/web"].Imports["go.laravel.com/storage"]
}

// TestCleanIsTheFrameworks holds clean, and the prefix that it refuses, to the
// framework's source, comments apart. So a change of what a disk refuses, of the
// order, or of the words fails it.
func TestCleanIsTheFrameworks(t *testing.T) {
	fset := token.NewFileSet()
	ours, err := parser.ParseFile(fset, "path.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	theirs := storage(t)
	for _, name := range []string{"clean", "temporaryPrefix"} {
		got, want := source(t, fset, []*ast.File{ours}, name), source(t, theirs.Fset, theirs.Syntax, name)
		if got == "" || got != want {
			t.Errorf("path.go has\n%s\nbut the framework has\n%s", got, want)
		}
	}
}

// source is the declaration called name in files, without comments.
func source(t *testing.T, fset *token.FileSet, files []*ast.File, name string) string {
	t.Helper()
	var b strings.Builder
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Name.Name != name || d.Recv != nil {
					continue
				}
				d.Doc = nil
			case *ast.GenDecl:
				spec, ok := d.Specs[0].(*ast.ValueSpec)
				if !ok || spec.Names[0].Name != name {
					continue
				}
				d.Doc = nil
			}
			if err := printer.Fprint(&b, fset, d); err != nil {
				t.Fatal(err)
			}
		}
	}

	return strings.Join(strings.Fields(b.String()), " ")
}

// pieces are texts that a path may be made of, and texts of up to two of them.
func pieces() []string {
	one := []string{"", "/", ".", "..", "a", "\\", ".laravel-", "storage-"}
	var out []string
	for _, a := range one {
		for _, b := range one {
			out = append(out, a+b)
		}
	}

	return out
}

// TestAPathWithAnUnknownPartIsRefusedForAnyText puts every text of pieces in the
// place of the unknown part of a path. When the path with the stand-in is refused,
// each of these must be too, also as the directory of an upload, which StoreAs
// joins with the name (web/upload.go:94).
func TestAPathWithAnUnknownPartIsRefusedForAnyText(t *testing.T) {
	texts := pieces()
	refusals := 0
	for _, before := range texts {
		for _, after := range texts {
			path := reason(before+unknown+after, false) != nil
			upload := reason(parent(before+unknown, before)+after, false) != nil
			if path {
				refusals++
			}
			for _, text := range texts {
				if path && reason(before+text+after, false) == nil {
					t.Errorf("%q is reported for %q + rest + %q, but a disk takes it", before+text+after, before, after)
				}
				joined := after
				if directory := strings.TrimSuffix(before+text, "/"); directory != "" {
					joined = directory + "/" + after
				}
				if upload && reason(joined, false) == nil {
					t.Errorf("%q is reported for the directory %q + rest and the name %q, but a disk takes it", joined, before, after)
				}
			}
		}
	}
	if refusals < 1000 {
		t.Errorf("only %d paths are refused", refusals)
	}
}

// TestArgumentsAreTheFrameworks holds the table to the framework's source: a
// function of package storage, or a method of *storage.Disk, takes a path in each
// string parameter that the framework calls path, destination, directory, or as,
// and a list of them in one that it calls paths.
func TestArgumentsAreTheFrameworks(t *testing.T) {
	pkg := storage(t).Types
	takes := func(function, param string) kind {
		switch {
		case param == "directory" || function == "Path":
			return orRoot
		case param == "as":
			return orSame
		case param == "paths":
			return each
		}

		return file
	}
	read := func(funcs []*types.Func) map[string][]argument {
		out := map[string][]argument{}
		for _, fn := range funcs {
			at := 0
			for p := range fn.Signature().Params().Variables() {
				if slices.Contains([]string{"path", "destination", "directory", "as", "paths"}, p.Name()) {
					out[fn.Name()] = append(out[fn.Name()], argument{at, takes(fn.Name(), p.Name())})
				}
				at++
			}
		}

		return out
	}
	var functions, methods []*types.Func
	for _, name := range pkg.Scope().Names() {
		if fn, ok := pkg.Scope().Lookup(name).(*types.Func); ok && fn.Exported() {
			functions = append(functions, fn)
		}
	}
	for m := range pkg.Scope().Lookup("Disk").Type().(*types.Named).Methods() {
		if m.Exported() {
			methods = append(methods, m)
		}
	}
	for of, want := range map[string]map[string][]argument{"functions": read(functions), "methods": read(methods)} {
		for name := range arguments {
			if !slices.Equal(arguments[name], want[name]) {
				t.Errorf("of the %s, %s takes its paths in %v, not in %v", of, name, want[name], arguments[name])
			}
		}
		for name := range want {
			if arguments[name] == nil {
				t.Errorf("the table lacks %s, of the framework's %s", name, of)
			}
		}
	}
}
