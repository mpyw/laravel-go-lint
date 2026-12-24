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
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	function = "go.laravel.com/storage."
	method   = "(*go.laravel.com/storage.Disk)."
)

// An argument is a path that a call is given.
type argument struct {
	// at is its place in the arguments.
	at int
	// empty is whether it may name no file: the directory of a list, the path
	// of Path, which is then the disk's root, and the last argument of
	// CopyToDisk and MoveToDisk, which is then the path of the file.
	empty bool
}

// arguments are the paths of each function of package storage, and of the method
// of *storage.Disk with the same name and the same parameters, in the order in
// which the framework checks them. TestArgumentsAreTheFrameworks reads them from
// its source.
var arguments = map[string][]argument{
	"AllDirectories":             {{1, true}},
	"AllFiles":                   {{1, true}},
	"Copy":                       {{1, false}, {2, false}},
	"CopyToDisk":                 {{1, false}, {3, true}},
	"Delete":                     {{1, false}},
	"DeleteDirectory":            {{1, false}},
	"Directories":                {{1, true}},
	"DirectoryExists":            {{1, false}},
	"Exists":                     {{1, false}},
	"Files":                      {{1, true}},
	"Get":                        {{1, false}},
	"GetWithLimit":               {{1, false}},
	"JSON":                       {{1, false}},
	"LastModified":               {{1, false}},
	"MakeDirectory":              {{1, false}},
	"MimeType":                   {{1, false}},
	"Missing":                    {{1, false}},
	"Move":                       {{1, false}, {2, false}},
	"MoveToDisk":                 {{1, false}, {3, true}},
	"Path":                       {{1, true}},
	"Put":                        {{1, false}},
	"ReadStream":                 {{1, false}},
	"Size":                       {{1, false}},
	"Stat":                       {{1, false}},
	"TemporaryURL":               {{1, false}},
	"TemporaryUploadURL":         {{1, false}},
	"TemporaryUploadURLWithType": {{1, false}},
	"URL":                        {{1, false}},
	"WriteStream":                {{1, false}},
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
			pass.ReportRangef(at, "%v", why)
		}
	})
}

// refused gives the first argument of a call of the function called name that is
// certain to make its path one that a disk refuses, and why.
func refused(info *types.Info, name string, args []ast.Expr) (ast.Expr, error) {
	switch name {
	case "go.laravel.com/web.DiskFile", "go.laravel.com/web.DiskDownload":
		return first(info, args, []argument{{1, false}})
	case "(*go.laravel.com/web.Upload).Store", "(*go.laravel.com/web.Upload).StoreAs":
		return stored(info, args)
	}
	name, ok := strings.CutPrefix(name, function)
	if !ok {
		name, _ = strings.CutPrefix(name, method)
	}

	return first(info, args, arguments[name])
}

func first(info *types.Info, args []ast.Expr, paths []argument) (ast.Expr, error) {
	for _, path := range paths {
		// One call may give all the arguments, as in storage.Put(file(r)).
		if path.at >= len(args) {
			break
		}
		if why := reason(text(info, args[path.at], unknown), path.empty); why != nil {
			return args[path.at], why
		}
	}

	return nil, nil
}

// stored reads the directory and the name that an upload is stored under, as
// Upload.StoreAs joins them (web/upload.go:93). Store gives a name of its own.
func stored(info *types.Info, args []ast.Expr) (ast.Expr, error) {
	if len(args) < 3 {
		return nil, nil
	}
	directory := parent(text(info, args[2], unknown), text(info, args[2], ""))
	if why := reason(directory+unknown, false); why != nil {
		return args[2], why
	}
	if len(args) > 3 {
		if why := reason(directory+text(info, args[3], unknown), false); why != nil {
			return args[3], why
		}
	}

	return nil, nil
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

// The rest is the framework's (storage/storage.go:745, :751), which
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
