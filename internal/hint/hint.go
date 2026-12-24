// Package hint adds a few words of ours to a report in the framework's words, where
// those don't show what to change. The words stay whole, and each hint follows them in
// parentheses. A want marks the hints, so that the oracle and the site list compare the
// framework's words without them.
package hint

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Editable reports whether the user can change the declaration of t, as a hint that
// names one asks: t has a name, and a package of the module that pass checks. Without a
// module, only the package that pass checks is known to be the user's.
func Editable(pass *analysis.Pass, t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	path, module := named.Obj().Pkg().Path(), pass.Pkg.Path()
	if pass.Module != nil && pass.Module.Path != "" {
		module = pass.Module.Path
	}

	return path == module || strings.HasPrefix(path, module+"/")
}

// Add returns words with each hint after them. An empty hint is none. Words that are
// empty, since what the framework says isn't known, stay so.
func Add(words string, hints ...string) string {
	if words == "" {
		return ""
	}
	for _, hint := range hints {
		if hint != "" {
			words += " (" + hint + ")"
		}
	}

	return words
}
