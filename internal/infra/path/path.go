// Package path reports the paths that every disk of go.laravel.com/storage
// refuses, such as "/avatars/1.png". The framework checks a path before it looks
// at the disk, so such a call fails each time that it runs.
package path

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
)

const (
	function = "go.laravel.com/storage."
	method   = "(*go.laravel.com/storage.Disk)."
)

// An argument is a path that a call is given.
type argument struct {
	// at is its place in the arguments.
	at int
	// takes is what it may be when it names no file.
	takes kind
}

// A kind is what a path that names no file stands for.
type kind int

const (
	// file is nothing: the path has to name a file, or a directory below the root.
	file kind = iota
	// orRoot is the disk's root: of a list, and of Path.
	orRoot
	// orSame is the path of the file on the other disk, when the text is empty: of
	// CopyToDisk and MoveToDisk (storage/transfer.go:36, :45). "." isn't.
	orSame
	// each is as file is, for each path of a list: of DeleteMany.
	each
)

// arguments are the paths of each function of package storage, and of the method
// of *storage.Disk with the same name and the same parameters, in the order in
// which the framework checks them. TestArgumentsAreTheFrameworks reads them from
// its source.
var arguments = map[string][]argument{
	"AllDirectories":             {{1, orRoot}},
	"AllFiles":                   {{1, orRoot}},
	"Copy":                       {{1, file}, {2, file}},
	"CopyToDisk":                 {{1, file}, {3, orSame}},
	"Delete":                     {{1, file}},
	"DeleteDirectory":            {{1, file}},
	"DeleteMany":                 {{1, each}},
	"Directories":                {{1, orRoot}},
	"DirectoryExists":            {{1, file}},
	"Exists":                     {{1, file}},
	"Files":                      {{1, orRoot}},
	"Get":                        {{1, file}},
	"GetWithLimit":               {{1, file}},
	"JSON":                       {{1, file}},
	"LastModified":               {{1, file}},
	"MakeDirectory":              {{1, file}},
	"MimeType":                   {{1, file}},
	"Missing":                    {{1, file}},
	"Move":                       {{1, file}, {2, file}},
	"MoveToDisk":                 {{1, file}, {3, orSame}},
	"Path":                       {{1, orRoot}},
	"Put":                        {{1, file}},
	"ReadStream":                 {{1, file}},
	"Size":                       {{1, file}},
	"Stat":                       {{1, file}},
	"TemporaryURL":               {{1, file}},
	"TemporaryUploadURL":         {{1, file}},
	"TemporaryUploadURLWithType": {{1, file}},
	"URL":                        {{1, file}},
	"WriteStream":                {{1, file}},
}

// Run reports the first path of each call that every disk refuses. The report is
// the framework's error without its start, such as "write /avatars/1.png: ",
// which holds the whole path: a part of it may not be known.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		if at, why := refused(pass.TypesInfo, fn.FullName(), call.Args); why != nil {
			pass.ReportRangef(at, "%s", hint.Add(why.Error(), root(fn.FullName(), text(pass.TypesInfo, at, unknown))))
		}
	})
}

// refused gives the first argument of a call of the function called name that is
// certain to make its path one that a disk refuses, and why.
func refused(info *types.Info, name string, args []ast.Expr) (ast.Expr, error) {
	switch name {
	case "go.laravel.com/web.DiskFile", "go.laravel.com/web.DiskDownload":
		return first(info, args, []argument{{1, file}})
	case "(*go.laravel.com/laraveltest.Disk).AssertExists", "(*go.laravel.com/laraveltest.Disk).AssertMissing", "(*go.laravel.com/laraveltest.Disk).AssertContents":
		return first(info, args, []argument{{0, file}})
	case "(*go.laravel.com/web.Upload).Store", "(*go.laravel.com/web.Upload).StoreAs":
		return stored(info, args)
	}

	return first(info, args, arguments[own(name)])
}

// own is the key in arguments of the function called name, when it has one.
func own(name string) string {
	name, ok := strings.CutPrefix(name, function)
	if !ok {
		name, _ = strings.CutPrefix(name, method)
	}

	return name
}

// root is the hint for a path that stands for the root of the disk, which a disk
// refuses: a list wants it without a slash, and what makes, deletes, or looks for a
// directory doesn't take it at all.
func root(name, path string) string {
	paths := arguments[own(name)]
	switch {
	case len(paths) == 0:
	case paths[0].takes == orRoot && strings.Trim(path, "/") == "":
		return `write "" for the root of the disk`
	case strings.Contains(own(name), "Directory") && strings.Trim(path, "./") == "":
		return "name a directory below the root of the disk"
	}

	return ""
}

func first(info *types.Info, args []ast.Expr, paths []argument) (ast.Expr, error) {
	for _, path := range paths {
		// One call may give all the arguments, as in storage.Put(file(r)).
		if path.at >= len(args) {
			break
		}
		given := args[path.at : path.at+1]
		if path.takes == each {
			given = elements(given[0])
		}
		for _, arg := range given {
			written := text(info, arg, unknown)
			if path.takes == orSame && written == "" {
				continue
			}
			if why := reason(written, path.takes == orRoot); why != nil {
				return arg, why
			}
		}
	}

	return nil, nil
}

// elements gives the elements of a literal of a slice, which the framework checks in
// their order. It gives none of another expression, or of a literal with an index, whose
// elements may have another order.
func elements(e ast.Expr) []ast.Expr {
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || slices.ContainsFunc(literal.Elts, func(e ast.Expr) bool { _, keyed := e.(*ast.KeyValueExpr); return keyed }) {
		return nil
	}

	return literal.Elts
}

// stored reads the directory and the name that an upload is stored under, as
// Upload.StoreAs joins them (web/upload.go:93). Store gives a name of its own. The
// reason is that of the whole path. It is at the directory when that has it too.
func stored(info *types.Info, args []ast.Expr) (ast.Expr, error) {
	if len(args) < 3 {
		return nil, nil
	}
	directory := parent(text(info, args[2], unknown), text(info, args[2], ""))
	name := unknown
	if len(args) > 3 {
		name = text(info, args[3], unknown)
	}
	why := reason(directory+name, false)
	if why == nil {
		return nil, nil
	}
	if own := reason(directory+unknown, false); own == nil || own.Error() != why.Error() {
		return args[3], why
	}

	return args[2], why
}

// parent is what StoreAs puts before the name for a directory, which is shortest
// when each unknown part of it is empty. "/" + team is then "/", which StoreAs
// drops, so its slash isn't certain to be there. A slash at the end of another
// directory counts for nothing.
func parent(directory, shortest string) string {
	if directory == "" || shortest == "/" {
		return ""
	}

	return directory + "/"
}

// unknown stands for each part of a path that isn't known. A disk takes it
// anywhere in a path, and it makes no segment with the text beside it that a disk
// refuses, so a path with it is refused only for a part that is known.
const unknown = "x"

// text is the string e, with rest for each part that isn't a constant: of a sum,
// or of what fmt.Sprintf gives for a constant format.
func text(info *types.Info, e ast.Expr, rest string) string {
	e = ast.Unparen(e)
	if value := info.Types[e].Value; value != nil {
		return constant.StringVal(value)
	}
	switch e := e.(type) {
	case *ast.BinaryExpr:
		return text(info, e.X, rest) + text(info, e.Y, rest)
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(info, e)
		if fn == nil || fn.FullName() != "fmt.Sprintf" {
			break
		}

		// Sprintf writes the arguments that no verb takes after the format.
		return verb.ReplaceAllLiteralString(text(info, e.Args[0], rest), rest) + rest
	}

	return rest
}

// verb matches a verb of a format, and more than one in a format that go vet
// refuses.
var verb = regexp.MustCompile(`%[^a-zA-Z%]*[a-zA-Z%]`)

// reason is why a disk refuses path, in the framework's words, or nil.
func reason(path string, empty bool) error {
	_, err := clean("", path, empty)
	if refusal, ok := errors.AsType[*fs.PathError](err); ok {
		return refusal.Err
	}

	return nil
}

// The rest is the framework's (storage/storage.go:832, :838), which
// TestCleanIsTheFrameworks compares with its source.

const temporaryPrefix = ".laravel-storage-"

func clean(op, path string, directory bool) (string, error) {
	invalid := func(reason string) (string, error) {
		return "", &fs.PathError{Op: op, Path: path, Err: fmt.Errorf("%w: %s", fs.ErrInvalid, reason)}
	}
	if strings.HasPrefix(path, "/") || strings.ContainsFunc(path, func(r rune) bool { return r == '\\' || unicode.IsControl(r) }) {
		return invalid("storage paths are relative, with no backslashes or control characters")
	}

	var segments []string
	for segment := range strings.SplitSeq(path, "/") {
		switch {
		case segment == "" || segment == ".":
		case segment == "..":
			return invalid("storage paths can't climb with ..")
		case strings.HasPrefix(segment, temporaryPrefix):
			return invalid("the " + temporaryPrefix + " prefix is kept for files that are still being written")
		default:
			segments = append(segments, segment)
		}
	}
	if len(segments) == 0 && !directory {
		return invalid("the path names no file")
	}

	return strings.Join(segments, "/"), nil
}
