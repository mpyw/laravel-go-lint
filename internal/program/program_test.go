package program_test

import (
	"go/token"
	"go/types"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/program"
)

func TestTheMainFunction(t *testing.T) {
	for _, c := range []struct {
		path, name string
		declares   bool
		program    bool
	}{
		{"example.com/app", "main", true, true},
		{"example.com/app", "main", false, false},
		{"example.com/app", "app", true, false},
		// The program that go test writes.
		{"example.com/app.test", "main", true, false},
	} {
		pkg := types.NewPackage(c.path, c.name)
		if c.declares {
			pkg.Scope().Insert(types.NewFunc(token.Pos(7), pkg, "main", types.NewSignatureType(nil, nil, nil, nil, nil, false)))
		}
		main := program.Main(pkg)
		if (main != nil) != c.program || main != nil && main.Pos() != 7 {
			t.Errorf("the main function of %+v is %v", c, main)
		}
	}
}

func TestFramework(t *testing.T) {
	for path, want := range map[string]bool{"go.laravel.com": true, "go.laravel.com/web": true, "go.laravel.community/web": false, "example.com/app": false} {
		if got := program.Framework(types.NewPackage(path, "p")); got != want {
			t.Errorf("%s is the framework's: %t", path, got)
		}
	}
}

func TestReadsOptions(t *testing.T) {
	for path, want := range map[string]bool{"go.laravel.com": true, "go.laravel.com/laraveltest": true, "go.laravel.com/horizon": false, "example.com/app": false} {
		if got := program.ReadsOptions(types.NewPackage(path, "p")); got != want {
			t.Errorf("%s reads the options: %t", path, got)
		}
	}
}
