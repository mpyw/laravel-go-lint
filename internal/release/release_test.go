package release

import (
	"os"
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
		{"v0.7.1-0.20261230220945-37b0a07c2afe", ""},
	} {
		if got := compare("v0.7.0", c.theirs); got != c.want {
			t.Errorf("a project with %q gets %q, not %q", c.theirs, got, c.want)
		}
	}
}

// TestCompareForAnUnreleasedVersion is for a linter that is built from commits after v0.7.0.
func TestCompareForAnUnreleasedVersion(t *testing.T) {
	const wrong = "laravelgolint: some reports may be wrong, since this build is for the commits of go.laravel.com after v0.7 and the project has "
	for _, c := range []struct{ theirs, want string }{
		{"v0.7.1-0.20261230220945-37b0a07c2afe", ""},
		{"v0.7.1-0.20270105120000-0123456789ab", ""},
		{"", ""},
		{"v0.7.0", wrong + "v0.7.0: use laravelgolint v0.7.x\n"},
		{"v0.7.1", wrong + "v0.7.1: use laravelgolint v0.7.x\n"},
		{"v0.6.1", wrong + "v0.6.1: use laravelgolint v0.6.x\n"},
		{"v0.8.0", wrong + "v0.8.0: update laravelgolint\n"},
	} {
		if got := compare("v0.7.1-0.20261230220945-37b0a07c2afe", c.theirs); got != c.want {
			t.Errorf("a project with %q gets %q, not %q", c.theirs, got, c.want)
		}
	}
}

func TestMirroredIsTheVersionOfGoMod(t *testing.T) {
	if got := required(); got != mirrored {
		t.Errorf("go.mod requires %s, and mirrored is %s", got, mirrored)
	}
}

// TestNotice runs in a project whose version a replace gives. A folder is the proxy that the go
// command asks for it.
func TestNotice(t *testing.T) {
	proxy, dir := t.TempDir(), t.TempDir()
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, version := range []string{"v0.4.0", "v0.6.0", mirrored} {
		write(filepath.Join(proxy, framework, "@v", version+".mod"), "module "+framework+"\n")
		write(filepath.Join(proxy, framework, "@v", version+".info"), `{"Version":"`+version+`"}`)
	}
	write(filepath.Join(dir, "framework", "go.mod"), "module "+framework+"\n")
	t.Setenv("GOPROXY", "file://"+filepath.ToSlash(proxy))
	t.Setenv("GOMODCACHE", t.TempDir())
	t.Setenv("GOFLAGS", "-mod=mod -modcacherw")
	t.Setenv("GONOSUMDB", "*")
	t.Chdir(dir)
	for _, c := range []struct {
		replace, arg string
		want         bool
	}{
		{framework + " v0.4.0", "./...", true},
		{framework + " v0.4.0", "-V=full", false},
		{framework + " " + mirrored, "./...", false},
		{"./framework", "./...", false},
	} {
		write("go.mod", "module example.com/a\n\ngo 1.27.0\n\nrequire "+framework+" v0.6.0\n\nreplace "+framework+" => "+c.replace+"\n")
		if got := Notice([]string{c.arg}); (got != "") != c.want {
			t.Errorf("a run with %s in a project that replaces the framework with %s gets %q", c.arg, c.replace, got)
		}
	}
}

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
