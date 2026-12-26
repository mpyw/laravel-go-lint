// Package testfile tells which code of a package is in its test files, for any area.
package testfile

import (
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Files are the test files of a package, by where they start and end.
type Files [][2]token.Pos

// Of gives the test files of the package. Call it once before a walk: it asks the
// token.FileSet, whose lock all analyzers of all packages share, and Has doesn't.
func Of(pass *analysis.Pass) Files {
	var files Files
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.FileStart).Name(), "_test.go") {
			files = append(files, [2]token.Pos{file.FileStart, file.FileEnd})
		}
	}

	return files
}

// Has reports whether pos is in one of the files.
func (f Files) Has(pos token.Pos) bool {
	for _, file := range f {
		if file[0] <= pos && pos <= file[1] {
			return true
		}
	}

	return false
}
