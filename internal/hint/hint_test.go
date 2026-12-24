package hint_test

import (
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
)

func TestAdd(t *testing.T) {
	for _, c := range []struct {
		words string
		hints []string
		want  string
	}{
		{"no channel sends it", nil, "no channel sends it"},
		{"no channel sends it", []string{""}, "no channel sends it"},
		{"no channel sends it", []string{"remove the &"}, "no channel sends it (remove the &)"},
		{"no channel sends it", []string{"", "a", "b"}, "no channel sends it (a) (b)"},
		{"", []string{"remove the &"}, ""},
	} {
		if got := hint.Add(c.words, c.hints...); got != c.want {
			t.Errorf("Add(%q, %q) = %q, want %q", c.words, c.hints, got, c.want)
		}
	}
}

func TestEditable(t *testing.T) {
	in := func(path string) types.Type {
		return types.NewNamed(types.NewTypeName(token.NoPos, types.NewPackage(path, "p"), "T", nil), types.NewStruct(nil, nil), nil)
	}
	module := &analysis.Module{Path: "example.com/app"}
	for _, c := range []struct {
		typ    types.Type
		module *analysis.Module
		want   bool
	}{
		{in("example.com/app"), module, true},
		{in("example.com/app/models"), module, true},
		{in("example.com/apples"), module, false},
		{in("net/url"), module, false},
		{types.NewPointer(in("example.com/app")), module, false},
		{types.Universe.Lookup("error").Type(), module, false},
		{in("example.com/app/web"), nil, true},
		{in("example.com/app/models"), nil, false},
		{in("example.com/app/models"), &analysis.Module{}, false},
	} {
		pass := &analysis.Pass{Pkg: types.NewPackage("example.com/app/web", "web"), Module: c.module}
		if got := hint.Editable(pass, c.typ); got != c.want {
			t.Errorf("Editable(%v) in the module %v = %t, want %t", c.typ, c.module, got, c.want)
		}
	}
}
