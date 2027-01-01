// Package release tells a user that the linter is for another version of go.laravel.com
// than the project has, since its reports are the words of one version.
package release

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

const framework = "go.laravel.com"

// Notice is the line for a run with args in the current folder, or "" when there is nothing to
// say. Go's vet command runs the linter once for each package, so there is none then.
func Notice(args []string) string {
	if byVet(args) {
		return ""
	}

	return compare(mirrored, required())
}

// byVet says whether args are those that the go command runs a vet tool with.
func byVet(args []string) bool {
	return slices.ContainsFunc(args, func(a string) bool {
		return strings.HasSuffix(a, ".cfg") || strings.HasPrefix(a, "-V") || a == "-flags"
	})
}

// first is the first minor version that a release of the linter is for.
const first = "v0.3"

// compare says that the linter is for the version ours, and the project has theirs. It is ""
// when one isn't known, or both have the same minor version. A linter for commits that no
// release has isn't for a project on the release before them.
func compare(ours, theirs string) string {
	mine, its := semver.MajorMinor(ours), semver.MajorMinor(theirs)
	what, ahead := "this release is for "+framework+" "+mine, false
	if module.IsPseudoVersion(ours) {
		what, ahead = "this build is for the commits of "+framework+" after "+mine, !module.IsPseudoVersion(theirs)
	}
	if mine == "" || its == "" || mine == its && !ahead {
		return ""
	}
	notice := fmt.Sprintf("laravelgolint: some reports may be wrong, since %s and the project has %s", what, theirs)
	switch {
	case semver.Compare(its, mine) > 0:
		notice += ": update laravelgolint"
	case semver.Compare(its, first) >= 0:
		notice += ": use laravelgolint " + its + ".x"
	}

	return notice + "\n"
}

// mirrored is the version whose rules the analyzers mirror. A build with go tool may link
// another one, so it isn't read from the binary.
const mirrored = "v0.7.1-0.20261230220945-37b0a07c2afe"

// required is the version that the module in the current folder builds with, or "" when there is
// none, or when a folder replaces it.
func required() string {
	out, _ := exec.Command("go", "list", "-m", "-f", "{{with .Replace}}{{.Version}}{{else}}{{.Version}}{{end}}", framework).Output()

	return strings.TrimSpace(string(out))
}
