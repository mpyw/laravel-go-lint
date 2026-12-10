package oracle_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"example.com/app/model/tag"
)

// TestFrameworkPanicsOnExactlyTheTagsReported runs each type's trigger in
// each file of package tag. A type with a want comment must make the
// framework panic with a message one of its comments matches, and one
// without must not.
func TestFrameworkPanicsOnExactlyTheTagsReported(t *testing.T) {
	files, err := filepath.Glob("../model/tag/*.go")
	if err != nil {
		t.Fatal(err)
	}
	// A type with several wants makes the framework panic with only one of
	// them. Each of the others must be the panic of some type, with that
	// type's name in place of its own: a copy of it with the first mistake
	// fixed.
	attested := map[string]bool{}
	ran := map[string]bool{}
	var all []string
	for _, file := range files {
		all = append(all, runTagCases(t, file, attested, ran)...)
	}
	// A struct type the harness skips drops its wants with it, so a trigger
	// no run reached means the harness skipped the type it was written for.
	for name := range tag.Triggers {
		if !ran[name] {
			t.Errorf("tag.Triggers has a trigger for %s, but no struct type %s is run", name, name)
		}
	}
	for _, w := range all {
		if !attested[w] {
			t.Errorf("no type makes the framework panic with %q, with its name for \\x00; give it a type of its own", w)
		}
	}
}

func runTagCases(t *testing.T, file string, attested, ran map[string]bool) (wants []string) {
	t.Helper()
	file, err := filepath.Abs(file)
	if err != nil {
		t.Fatal(err)
	}
	byLine := readWants(t, file)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		spec := gen.Specs[0].(*ast.TypeSpec)
		var want []*regexp.Regexp
		for line := fset.Position(spec.Pos()).Line; line <= fset.Position(spec.End()).Line; line++ {
			want = append(want, byLine[line]...)
		}
		if _, ok := ast.Unparen(spec.Type).(*ast.StructType); !ok {
			if len(want) > 0 {
				t.Errorf("%s has a want comment but isn't a struct type, so no case runs it", spec.Name.Name)
			}
			continue
		}
		ran[spec.Name.Name] = true
		for _, w := range want {
			wants = append(wants, strings.ReplaceAll(w.String(), spec.Name.Name, "\x00"))
		}
		name := spec.Name.Name
		t.Run(name, func(t *testing.T) {
			trigger, ok := tag.Triggers[name]
			if !ok {
				t.Fatalf("tag.Triggers has no trigger for %s", name)
			}
			got := panicOf(func() { trigger(context.Background()) })
			if p := matching(want, strings.TrimPrefix(strings.TrimPrefix(got, "model: "), "db: ")); p != nil {
				attested[strings.ReplaceAll(p.String(), name, "\x00")] = true
			}
			own := strings.HasPrefix(got, "model: ") || strings.HasPrefix(got, "db: ")
			switch {
			case len(want) == 0 && own:
				t.Errorf("the framework panics with %q, but no analyzer reports the type", got)
			case len(want) > 0 && got == "":
				t.Errorf("an analyzer reports the type, but the framework doesn't panic on it")
			case len(want) > 0 && matching(want, strings.TrimPrefix(strings.TrimPrefix(got, "model: "), "db: ")) == nil:
				t.Errorf("the framework panics with %q, which isn't what the analyzer says, %v", got, want)
			}
		})
	}

	return wants
}
