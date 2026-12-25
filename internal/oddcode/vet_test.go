package oddcode_test

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/oddcode/once"
)

// TestNoAnalyzerPanicsUnderGoVet runs the linter as go vet does, on a package that uses
// the framework through another one. There, a package of the framework holds only what
// the other one refers to, and a name that is looked up in its scope may be missing. The
// linter must report what it does on its own, where it reads the source of each package.
func TestNoAnalyzerPanicsUnderGoVet(t *testing.T) {
	if !once.Runs {
		t.Skip("coverage.sh runs the tests of odd code, without -race and the tag leanmodel")
	}
	tool := filepath.Join(t.TempDir(), "laravelgolint")
	if out, err := exec.Command("go", "build", "-o", tool, "../../cmd/laravelgolint").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	place := regexp.MustCompile(`(?m)^\S*?(used\.go:\d+:\d+: .*)$`)
	reports := func(name string, args ...string) (all []string, out []byte) {
		cmd := exec.Command(name, append(args, "./through/...")...)
		cmd.Dir = "../../testdata"
		// Both exit with an error when they report.
		out, _ = cmd.CombinedOutput()
		for _, m := range place.FindAllSubmatch(out, -1) {
			all = append(all, string(m[1]))
		}
		slices.Sort(all)
		if bytes.Contains(out, []byte("panic:")) || bytes.Contains(out, []byte("internal error")) {
			t.Errorf("%s panics:\n%s", name, out)
		}

		return all, out
	}
	alone, printed := reports(tool)
	// Package used has a mistake of most areas.
	if len(alone) < 20 {
		t.Fatalf("the linter reports %d mistakes on its own:\n%s", len(alone), printed)
	}
	if vetted, printed := reports("go", "vet", "-vettool="+tool); !slices.Equal(vetted, alone) {
		t.Errorf("go vet gives other reports than %q:\n%s", alone, printed)
	}
}
