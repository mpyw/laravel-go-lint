package oddcode_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/analyzers"
	"github.com/mpyw/laravel-go-lint/internal/oddcode"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/once"
)

// TestNoAnalyzerPanicsOnTheFixtures gives the analyzers the fixtures of all of
// them, as they are and with each change. LGL_ODD_FIXTURES, such as ./model/...,
// gives it only those, so that a control needs seconds and not minutes.
func TestNoAnalyzerPanicsOnTheFixtures(t *testing.T) {
	if !once.Runs {
		t.Skip("Check would skip it too, once the packages are loaded")
	}
	pattern, fixtures, variants := "./...", 100, 7500
	if part := os.Getenv("LGL_ODD_FIXTURES"); part != "" {
		pattern, fixtures, variants = part, 1, 0
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: "../../testdata"}, pattern)
	if err != nil {
		t.Fatal(err)
	}
	// The oracle calls the framework only through the fixtures, and the changes
	// have to find what oddcode holds without it.
	pkgs = slices.DeleteFunc(pkgs, func(p *packages.Package) bool {
		return strings.HasSuffix(p.PkgPath, "/oracle") || strings.HasSuffix(p.PkgPath, "/oddcode")
	})
	if packages.PrintErrors(pkgs) > 0 || len(pkgs) < fixtures {
		t.Fatalf("found %d packages of fixtures that build", len(pkgs))
	}
	oddcode.Check(t, analyzers.All, pkgs, 1, variants)
}

// TestNoAnalyzerPanicsAgain gives the analyzers the code that they panicked on.
func TestNoAnalyzerPanicsAgain(t *testing.T) {
	if !once.Runs {
		t.Skip("Check would skip it too, once the packages are loaded")
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: "../../testdata"}, "./oddcode")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("the code doesn't build")
	}
	oddcode.Check(t, analyzers.All, pkgs, 0, 0)
}
