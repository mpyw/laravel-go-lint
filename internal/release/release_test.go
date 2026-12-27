package release

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCompare(t *testing.T) {
	const wrong = "laravelgolint: some reports may be wrong, since this release is for go.laravel.com v0.7 and the project has "
	for _, c := range []struct{ theirs, want string }{
		{"v0.7.0", ""},
		{"v0.7.3", ""},
		{"", ""},
		{"v0.6.1", wrong + "v0.6.1: use laravelgolint v0.6.x\n"},
		{"v0.3.0", wrong + "v0.3.0: use laravelgolint v0.3.x\n"},
		{"v0.2.0", wrong + "v0.2.0\n"},
		{"v0.10.0", wrong + "v0.10.0: update laravelgolint\n"},
	} {
		if got := compare("v0.7.0", c.theirs); got != c.want {
			t.Errorf("a project with %q gets %q, not %q", c.theirs, got, c.want)
		}
	}
}

func TestMirroredIsTheVersionOfGoMod(t *testing.T) {
	if got := required(); got != mirrored {
		t.Errorf("go.mod requires %s, and mirrored is %s", got, mirrored)
	}
}

// TestNotice runs in a project whose version a replace gives. The go command finds it in the
// module cache, or gives none.
func TestNotice(t *testing.T) {
	dir := t.TempDir()
	mod := func(replace string) {
		t.Helper()
		text := "module example.com/a\n\ngo 1.27.0\n\nrequire go.laravel.com v0.6.0\n\nreplace go.laravel.com => " + replace + "\n"
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	framework, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "go.laravel.com").Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	mod("go.laravel.com " + mirrored)
	if got := Notice([]string{"./..."}); got != "" {
		t.Errorf("a project that replaces the framework with ours gets %q", got)
	}
	mod(string(framework[:len(framework)-1]))
	if got := Notice([]string{"./..."}); got != "" {
		t.Errorf("a project that replaces the framework with a folder gets %q", got)
	}
}

// TestGoVetGetsNoNotice asks for the version of each package that go vet would run the linter on.
func TestGoVetGetsNoNotice(t *testing.T) {
	for _, args := range [][]string{{"-V=full"}, {"-flags"}, {"-model", "/tmp/vet.cfg"}} {
		if !byVet(args) {
			t.Errorf("a run with %q isn't go vet's", args)
		}
	}
	if byVet([]string{"-json", "./..."}) {
		t.Error("a run with -json is go vet's")
	}
}
