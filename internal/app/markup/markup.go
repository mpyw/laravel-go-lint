// Package markup reports the tags that Console.Markup prints as text, since it doesn't
// know them. It copies the framework's grammar (console/markup.go:164-247), which a test
// compares with its source. Line numbers are those of go.laravel.com v0.5.0.
package markup

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/schedule/boot"
)

const markup = "(*go.laravel.com/console.Console).Markup"

// styles are the tags of Laravel's console, which Laravel Go prints as text, each with
// the tag of the same colors.
var styles = map[string]string{
	"info":     "<fg=green>",
	"comment":  "<fg=yellow>",
	"error":    "<fg=white;bg=red>",
	"question": "<fg=black;bg=cyan>",
	"warning":  "<fg=yellow>",
}

// Run reports the first such tag of each constant text given to Markup.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
		if fn == nil || fn.FullName() != markup {
			return
		}
		arg := call.Args[len(call.Args)-1]
		if text, ok := boot.String(pass.TypesInfo, arg); ok {
			if words := printed(text); words != "" {
				pass.ReportRangef(arg, "%s", words)
			}
		}
	})
}

// A tag is one that text opens, with where it stands: from at, to before end.
type tag struct {
	at, end int
	name    string
}

// printed is the report of the first tag of text that is meant as one and prints as
// text, or "". A tag is meant as one when text closes it, with the </> that render pairs
// with it, or with a closing tag of its own name. One that nothing closes may be meant as
// text, as in <name>, and so may one with no word before the tag that closes it, as in
// <info>...</info>. It reads the tags as render does (console/markup.go:80-160): a
// backslash keeps the next < or \ from being read, a </> closes the last tag that is open,
// and any other tag opens one, whether it is known or not, </info> too.
func printed(text string) string {
	first, words := len(text), ""
	closed := func(t tag, end int) {
		if w := unknown(t.name); w != "" && t.at < first && strings.ContainsFunc(text[t.end:end], isWord) {
			first, words = t.at, w
		}
	}
	var open []tag
	for i := 0; i < len(text); i++ {
		if text[i] == '\\' && i+1 < len(text) && (text[i+1] == '\\' || text[i+1] == '<') {
			i++

			continue
		}
		if text[i] != '<' {
			continue
		}
		end := strings.IndexByte(text[i:], '>')
		if end < 0 {
			break
		}
		t := tag{i, i + end + 1, text[i+1 : i+end]}
		i += end
		if t.name == "/" {
			if len(open) > 0 {
				closed(open[len(open)-1], t.at)
				open = open[:len(open)-1]
			}

			continue
		}
		for _, o := range open {
			if t.name == "/"+o.name {
				closed(o, t.at)
			}
		}
		open = append(open, t)
	}

	return words
}

// isWord reports whether r is of a word or a number.
func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// unknown is the report of a tag that Markup doesn't know, though it is one of Laravel's
// styles or has a key of Markup's, or "".
func unknown(name string) string {
	if style, ok := styles[name]; ok {
		return "Markup prints <" + name + "> as text, since it has no style of that name: write " + style + " before the text and </> after it"
	}
	attributes := strings.Split(name, ";")
	if !slices.ContainsFunc(attributes, isStyle) || slices.ContainsFunc(attributes, isPlaceholder) || taken(attributes) {
		return ""
	}
	cause := "it gives one key twice"
	if at := slices.IndexFunc(attributes, func(a string) bool { return !known(a) }); at >= 0 {
		cause = "it doesn't know " + attributes[at]
	}

	return "Markup prints <" + name + "> as text, since " + cause
}

// isPlaceholder reports whether an attribute's value stands for one that the reader is to
// choose, as in fg=COLOR or fg=..., so that the tag may be there to be read.
func isPlaceholder(attribute string) bool {
	_, value, ok := strings.Cut(attribute, "=")

	return ok && !strings.ContainsFunc(value, unicode.IsLower)
}

// isStyle reports whether an attribute of a tag has a key of Markup's.
func isStyle(attribute string) bool {
	key, _, ok := strings.Cut(attribute, "=")

	return ok && (key == "fg" || key == "bg" || key == "options")
}

// taken reports whether Markup takes a tag of these attributes: it knows each one, and
// each has a key of its own.
func taken(attributes []string) bool {
	seen := map[string]bool{}
	for _, a := range attributes {
		key, _, _ := strings.Cut(a, "=")
		if seen[key] || !known(a) {
			return false
		}
		seen[key] = true
	}

	return true
}

// known reports whether Markup takes an attribute, such as fg=red.
func known(attribute string) bool {
	key, value, ok := strings.Cut(attribute, "=")
	switch {
	case !ok:
	case key == "fg" || key == "bg":
		return isColor(value)
	case key == "options":
		for option := range strings.SplitSeq(value, ",") {
			if !slices.Contains(options, option) {
				return false
			}
		}

		return true
	}

	return false
}

// options are the framework's markupOptions, ansiNames its names of the 16 ANSI colors,
// families the families of its palette, and shades their shades.
var (
	options   = []string{"bold", "underscore", "blink", "reverse", "conceal"}
	ansiNames = []string{
		"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
		"gray", "bright-red", "bright-green", "bright-yellow", "bright-blue", "bright-magenta", "bright-cyan", "bright-white",
	}
	families = []string{
		"amber", "blue", "cyan", "emerald", "fuchsia", "gray", "green", "indigo", "lime", "mauve", "mist", "neutral", "olive",
		"orange", "pink", "purple", "red", "rose", "sky", "slate", "stone", "taupe", "teal", "violet", "yellow", "zinc",
	}
	shades = []string{"50", "100", "200", "300", "400", "500", "600", "700", "800", "900", "950"}
)

// isColor reports whether parseColor takes value: an ANSI color's name, a hex value of
// three or six digits, or a shade of the palette.
func isColor(value string) bool {
	if slices.Contains(ansiNames, value) {
		return true
	}
	if hex, ok := strings.CutPrefix(value, "#"); ok {
		if len(hex) == 3 {
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		}
		_, err := strconv.ParseUint(hex, 16, 32)

		return len(hex) == 6 && err == nil
	}
	family, shade, ok := cutLast(value, "-")

	return ok && slices.Contains(families, family) && slices.Contains(shades, shade)
}

func cutLast(s, sep string) (string, string, bool) {
	at := strings.LastIndex(s, sep)
	if at < 0 {
		return "", "", false
	}

	return s[:at], s[at+len(sep):], true
}
