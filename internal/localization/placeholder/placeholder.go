// Package placeholder reports a text of go.laravel.com/lang with a placeholder that no
// name fills, while a name that is given fills nothing. The framework leaves such a
// placeholder as written (internal/translations/replace.go:49). Line numbers are those of
// go.laravel.com v0.5.0.
//
// lang.Get fills the placeholders of the translation of the text, or of the text itself
// when the language has no translation. So a report needs the text to be wrong, and no
// translation of it to read a name that the text leaves unused. The translations are
// read from the lang directories of the folders that hold the package, up to its module.
// Without one that the analyzer can read, there is no report.
package placeholder

import (
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// A function is a function of lang that fills placeholders.
type function struct {
	// texts are the places of the texts that it may show. The last is the key of the
	// translations.
	texts []int
	// pairs is the place of the first name.
	pairs int
	// own is the name that it fills itself, or "".
	own string
}

var functions = map[string]function{
	"go.laravel.com/lang.Get":    {texts: []int{1}, pairs: 2},
	"go.laravel.com/lang.Choice": {texts: []int{2, 3}, pairs: 4, own: "count"},
}

// Run reports each call with a placeholder that no name fills.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	var read *translations
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		f, ok := functions[fn.Origin().FullName()]
		// Spread pairs aren't written out, and pairs that don't pair up panic.
		if !ok || call.Ellipsis.IsValid() || len(call.Args) <= f.pairs || (len(call.Args)-f.pairs)%2 != 0 {
			return
		}
		var names []string
		for i := f.pairs; i < len(call.Args); i += 2 {
			name, ok := text(pass.TypesInfo, call.Args[i])
			if !ok {
				return
			}
			names = append(names, name)
		}
		var texts []string
		for _, place := range f.texts {
			written, ok := text(pass.TypesInfo, call.Args[place])
			if !ok {
				return
			}
			texts = append(texts, written)
		}
		key := texts[len(texts)-1]
		// A key without a space may name a line of a file elsewhere, such as
		// "quotes:greeting".
		if !strings.Contains(key, " ") {
			return
		}
		unused, left := compare(texts, names, f.own)
		if len(unused) == 0 || len(left) == 0 {
			return
		}
		if read == nil {
			read = find(pass)
		}
		if !read.readable || read.fills(key, unused) {
			return
		}
		pass.ReportRangef(call, "%s", words(fn.Name(), unused, left))
	})
}

// text is the value of a constant string. A value of a named type panics as a name.
func text(info *types.Info, e ast.Expr) (string, bool) {
	tv := info.Types[e]
	if tv.Value == nil || !types.Identical(types.Default(tv.Type), types.Typ[types.String]) {
		return "", false
	}

	return constant.StringVal(tv.Value), true
}

// compare returns the names that fill no placeholder of texts, and the placeholders that
// start with a letter and that no name fills. own is a name that the function fills
// itself. A placeholder that starts with a digit, as in "10:30", is most likely no
// placeholder.
func compare(texts, names []string, own string) (unused, left []string) {
	var found []string
	for _, t := range texts {
		found = append(found, placeholders(t)...)
	}
	for _, name := range names {
		if !slices.ContainsFunc(found, func(p string) bool { return filled(p, name) }) {
			unused = append(unused, name)
		}
	}
	if own != "" {
		names = append(names, own)
	}
	for _, p := range found {
		first, _ := utf8.DecodeRuneInString(p)
		if (first|0x20) < 'a' || (first|0x20) > 'z' || slices.Contains(left, p) {
			continue
		}
		if !slices.ContainsFunc(names, func(name string) bool { return filled(p, name) }) {
			left = append(left, p)
		}
	}

	return unused, left
}

// placeholders returns the names after each colon of text, as replace reads them
// (internal/translations/replace.go:34).
func placeholders(text string) []string {
	var out []string
	for {
		colon := strings.IndexByte(text, ':')
		if colon < 0 {
			return out
		}
		text = text[colon+1:]
		end := 0
		for end < len(text) && named(text[end]) {
			end++
		}
		if end > 0 {
			out = append(out, text[:end])
		}
		text = text[end:]
	}
}

func named(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// filled reports whether name fills placeholder: as it is written, with its first letter
// in capitals, or all in capitals (internal/translations/replace.go:68).
func filled(placeholder, name string) bool {
	_, size := utf8.DecodeRuneInString(name)

	return placeholder == name || placeholder == strings.ToUpper(name[:size])+name[size:] || placeholder == strings.ToUpper(name)
}

// words are those of a report on a call of function.
func words(function string, unused, left []string) string {
	verb := " fills nothing"
	if len(unused) > 1 {
		verb = " fill nothing"
	}
	quoted := make([]string, len(left))
	for i, p := range left {
		quoted[i] = strconv.Quote(":" + p)
	}
	shown := " as it is"
	if len(left) > 1 {
		shown = " as they are"
	}
	words := "lang." + function + " shows " + list(quoted) + shown + ", since "
	for i, name := range unused {
		unused[i] = strconv.Quote(name)
	}
	if len(unused) == 1 && len(left) == 1 {
		return words + "nothing fills it: rename " + unused[0] + " to " + strconv.Quote(written(left[0]))
	}

	return words + list(unused) + verb
}

// written is the name that fills placeholder, as it is most likely written: in lower case
// for a placeholder that is all in capitals, or with a lower first letter.
func written(placeholder string) string {
	if len(placeholder) > 1 && placeholder == strings.ToUpper(placeholder) {
		return strings.ToLower(placeholder)
	}

	return strings.ToLower(placeholder[:1]) + placeholder[1:]
}

// list joins items as in "a, b, and c".
func list(items []string) string {
	switch len(items) {
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	}

	return strings.Join(items[:len(items)-1], ", ") + ", and " + items[len(items)-1]
}

// translations are the texts that the lang directories give for each key.
type translations struct {
	// readable says that a lang directory was found, and that each of its files is
	// one that the framework reads.
	readable bool
	lines    map[string][]string
}

// fills reports whether a translation of key has a placeholder that one of names fills.
func (t *translations) fills(key string, names []string) bool {
	return slices.ContainsFunc(t.lines[key], func(line string) bool {
		return slices.ContainsFunc(placeholders(line), func(p string) bool {
			return slices.ContainsFunc(names, func(name string) bool { return filled(p, name) })
		})
	})
}

// find reads the lang directory of each folder from that of the package up to that of
// its module, which has go.mod. A module without go.mod, as under GOPATH, ends at the
// root of the file system.
func find(pass *analysis.Pass) *translations {
	found := &translations{lines: map[string][]string{}}
	dir := filepath.Dir(pass.Fset.Position(pass.Files[0].Package).Filename)
	for {
		if !found.read(filepath.Join(dir, "lang")) {
			return &translations{}
		}
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil || filepath.Dir(dir) == dir {
			return found
		}
		dir = filepath.Dir(dir)
	}
}

// read adds the files of dir that the framework reads, those named for a language
// (internal/translations/files.go:62). It returns false for one that it can't read. A
// directory that isn't there adds nothing.
func (t *translations) read(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return os.IsNotExist(err)
	}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || name == "" || name[0] == '.' || entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil || !t.add(data) {
			return false
		}
		t.readable = true
	}

	return true
}

// add adds the texts of a file: a string for each key, or an object of the plural forms
// (internal/translations/files.go:80).
func (t *translations) add(data []byte) bool {
	var entries map[string]json.RawMessage
	if json.Unmarshal(data, &entries) != nil {
		return false
	}
	for key, value := range entries {
		var text string
		if json.Unmarshal(value, &text) == nil {
			t.lines[key] = append(t.lines[key], text)

			continue
		}
		var forms map[string]string
		if json.Unmarshal(value, &forms) != nil {
			return false
		}
		for _, form := range forms {
			t.lines[key] = append(t.lines[key], form)
		}
	}

	return true
}
