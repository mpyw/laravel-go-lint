// Package cors reports a middleware.HandleCORS that lets other sites in than
// the one who wrote it means: every origin, with the visitor's cookies, or an
// origin that a pattern matches in part. HandleCORS names each origin where
// browsers would refuse a * with cookies (middleware/cors.go:212-219), and asks
// a pattern whether it matches any part of an origin (:223). Line numbers are
// those of go.laravel.com v0.5.0.
package cors

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
)

const handleCORS = "go.laravel.com/middleware.HandleCORS"

// stacking are the names of the framework's functions that add a middleware to
// run. Remove and Without take one for its type alone.
var stacking = map[string]bool{"Append": true, "Prepend": true, "Replace": true, "Middleware": true}

// Run reports each HandleCORS that is written in a call that adds it, but for
// one in a test, and for one that the code adds only under a condition, as a
// program may do on a developer's machine. A declared function may be called
// under one, so it has a report only when the package gives it to the options.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	given := map[*ast.BlockStmt]bool{}
	for _, fn := range removed.Functions(pass, in) {
		given[fn.Body] = true
	}
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || !adds(pass.TypesInfo, n.(*ast.CallExpr)) || conditional(stack) || helps(stack, given) || strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return true
		}
		for _, arg := range n.(*ast.CallExpr).Args {
			e := ast.Unparen(arg)
			if address, ok := e.(*ast.UnaryExpr); ok {
				e = ast.Unparen(address.X)
			}
			if literal, ok := e.(*ast.CompositeLit); ok && types.TypeString(types.Unalias(pass.TypesInfo.TypeOf(literal)), nil) == handleCORS {
				check(pass, literal)
			}
		}

		return true
	})
}

func adds(info *types.Info, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(info, call).(*types.Func)

	return ok && fn.Pkg() != nil && stacking[fn.Name()] && (fn.Pkg().Path() == "go.laravel.com" || strings.HasPrefix(fn.Pkg().Path(), "go.laravel.com/"))
}

// conditional reports whether the code around a node runs it only sometimes: it
// is in a branch or a loop, also around the function literal that holds it, or a
// return may leave its function before it.
func conditional(stack []ast.Node) bool {
	for i, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.IfStmt, *ast.CaseClause, *ast.CommClause, *ast.ForStmt, *ast.RangeStmt:
			return true
		case *ast.BlockStmt:
			for _, stmt := range n.List {
				if stmt == stack[i+1] {
					break
				}
				if returns(stmt) {
					return true
				}
			}
		}
	}

	return false
}

// helps reports whether the innermost function around a node is a declared one
// that isn't given to the options of an application.
func helps(stack []ast.Node, given map[*ast.BlockStmt]bool) bool {
	helper := false
	for _, n := range stack {
		switch n := n.(type) {
		case *ast.FuncLit:
			helper = false
		case *ast.FuncDecl:
			helper = !given[n.Body]
		}
	}

	return helper
}

// returns reports whether a statement may leave the function that it is in.
func returns(stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		}

		return !found
	})

	return found
}

// check reports what a literal of HandleCORS lets in.
func check(pass *analysis.Pass, literal *ast.CompositeLit) {
	fields := map[string]*ast.KeyValueExpr{}
	for _, e := range literal.Elts {
		pair, ok := e.(*ast.KeyValueExpr)
		if !ok {
			// Every field is written, in the order of the framework's.
			return
		}
		fields[pair.Key.(*ast.Ident).Name] = pair
	}
	origins, originsKnown := list(pass.TypesInfo, fields["AllowedOrigins"])
	patterns, patternsKnown := list(pass.TypesInfo, fields["AllowedOriginPatterns"])
	star := slices.ContainsFunc(origins, func(e ast.Expr) bool { return text(pass.TypesInfo, e) == "*" })
	none := originsKnown && patternsKnown && len(origins) == 0 && len(patterns) == 0
	if credentials := fields["AllowCredentials"]; credentials != nil && truth(pass.TypesInfo, credentials.Value) && (star || none) {
		why := "no origin is listed"
		if star {
			why = "AllowedOrigins has \"*\""
		}
		pass.ReportRangef(credentials, "any site may call these paths with the visitor's cookies and read the answers, since AllowCredentials is set and %s: list the origins in AllowedOrigins, or remove AllowCredentials", why)

		return
	}
	// With a *, the patterns are never asked, and an origin that isn't written
	// here may be one.
	unknown := !originsKnown || slices.ContainsFunc(origins, func(e ast.Expr) bool { return pass.TypesInfo.Types[e].Value == nil })
	if star || unknown {
		return
	}
	for _, e := range patterns {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			continue
		}
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || fn.FullName() != "regexp.MustCompile" && fn.FullName() != "regexp.MustCompilePOSIX" {
			continue
		}
		if pattern := text(pass.TypesInfo, call.Args[0]); pattern != "" {
			match(pass, call.Args[0], pattern)
		}
	}
}

// list are the elements of the field's slice, when the literal shows them all.
// A field that isn't written is an empty one.
func list(info *types.Info, field *ast.KeyValueExpr) ([]ast.Expr, bool) {
	if field == nil || info.Types[field.Value].IsNil() {
		return nil, true
	}
	literal, ok := ast.Unparen(field.Value).(*ast.CompositeLit)
	if !ok {
		return nil, false
	}

	return literal.Elts, true
}

func text(info *types.Info, e ast.Expr) string {
	value := info.Types[e].Value
	if value == nil || value.Kind() != constant.String {
		return ""
	}

	return constant.StringVal(value)
}

func truth(info *types.Info, e ast.Expr) bool {
	value := info.Types[e].Value

	return value != nil && constant.BoolVal(value)
}

var (
	// whole is an origin of a whole host, without a port.
	whole = regexp.MustCompile(`^https?://(localhost|([a-z0-9-]+\.)+[a-z0-9-]+)$`)
	// domain is a name and a top-level domain, such as example.com.
	domain = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[a-z]{2,}$`)
	// origin is an origin with or without a port.
	origin = regexp.MustCompile(`^https?://([a-z0-9-]+\.)*[a-z0-9-]+(:[0-9]+)?$`)
	// bare is a pattern of a domain alone, with what may end it.
	bare = regexp.MustCompile(`^([a-z][a-z0-9-]*)\\?\.([a-z]{2,})(\$?)$`)
)

// start lets in a scheme and any subdomain before a domain.
const start = `^https?://([^/]+\.)?`

// match reports a pattern that matches an origin of another site, which it
// finds from an origin that the pattern is written for: a host that goes on,
// where no $ ends the match, or a domain that ends like it, where no ^ starts
// it.
func match(pass *analysis.Pass, at ast.Expr, pattern string) {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return
	}
	// What regexp.Compile takes, syntax.Parse takes too.
	tree, _ := syntax.Parse(pattern, syntax.Perl)
	found := samples(tree)
	report := func(other, lacks, advice string) {
		pass.ReportRangef(at, "this pattern also matches the origin of another site, such as %s, since no %s its match%s", other, lacks, advice)
	}

	var others []string
	for _, s := range found {
		if other := s.text + ".evil.test"; !s.ends && whole.MatchString(s.text) && compiled.MatchString(s.text) && compiled.MatchString(other) {
			others = append(others, other)
		}
	}
	if len(others) > 0 {
		advice := ""
		switch {
		case fixes(pattern+"$", compiled, found, others):
			advice = `: end it with $, or with (:\d+)?$ to allow any port`
		case fixes("("+pattern+")$", compiled, found, others):
			advice = `: put it in a group, and end that with $, or with (:\d+)?$ to allow any port`
		}
		report(others[0], "$ ends", advice)

		return
	}

	for _, s := range found {
		if other := "https://evil-" + s.text; !s.starts && domain.MatchString(s.text) && compiled.MatchString(s.text) && compiled.MatchString(other) {
			// A pattern such as \w+\.com$ lets in domains that nobody lists.
			if s.open {
				return
			}
			others = append(others, other)
		}
	}
	if len(others) == 0 {
		return
	}
	advice := ""
	if m := bare.FindStringSubmatch(pattern); m != nil {
		end := "$"
		if m[3] == "" {
			end = `(:\d+)?$`
		}
		advice = ": write " + start + m[1] + `\.` + m[2] + end
	} else if fixes(start+pattern, compiled, found, others) {
		advice = ": start it with " + start
	} else if fixes(start+"("+pattern+")", compiled, found, others) {
		advice = ": put it in a group, and write " + start + " before that"
	}
	report(others[0], "^ starts", advice)
}

// fixes reports whether a pattern is right in place of the one that was
// compiled: it matches none of others, and each origin of the samples that the
// first matches, with and without a scheme and a subdomain.
func fixes(pattern string, compiled *regexp.Regexp, found []sample, others []string) bool {
	fixed, err := regexp.Compile(pattern)
	if err != nil || slices.ContainsFunc(others, fixed.MatchString) {
		return false
	}
	for _, s := range found {
		// A name that a domain ends with, as in evil-example.com, is another
		// site's, and one before a subdomain may be the application's.
		befores := []string{"", "http", "https", "http:", "https:", "http://", "https://", "https://www."}
		if host, _, _ := strings.Cut(s.text, ":"); !domain.MatchString(host) {
			befores = append(befores, "https://www")
		}
		for _, before := range befores {
			if o := before + s.text; origin.MatchString(o) && compiled.MatchString(o) && !fixed.MatchString(o) {
				return false
			}
		}
	}

	return true
}

// A sample is a text that a pattern may match, whether the way that it takes
// through the pattern passes a ^ or a $, and whether it is open: a part of it
// stands for others, as that of a class does.
type sample struct {
	text               string
	starts, ends, open bool
}

// most is how many samples of a pattern are tried.
const most = 64

// samples are some of the texts that a tree may match. It takes a star and a
// question mark once and not at all.
func samples(tree *syntax.Regexp) []sample {
	switch tree.Op {
	case syntax.OpLiteral:
		literal := string(tree.Rune)
		if tree.Flags&syntax.FoldCase != 0 {
			literal = strings.Map(unicode.ToLower, literal)
		}

		return []sample{{text: literal}}
	case syntax.OpCharClass:
		return []sample{{text: string(member(tree.Rune)), open: true}}
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return []sample{{text: "a", open: true}, {text: "."}}
	case syntax.OpBeginLine, syntax.OpBeginText:
		return []sample{{starts: true}}
	case syntax.OpEndLine, syntax.OpEndText:
		return []sample{{ends: true}}
	case syntax.OpCapture, syntax.OpPlus:
		return samples(tree.Sub[0])
	case syntax.OpStar, syntax.OpQuest:
		return append(samples(tree.Sub[0]), sample{})
	case syntax.OpRepeat:
		found := []sample{{}}
		// A pattern repeats at most 1000 times, and an origin is short.
		for range min(max(tree.Min, 1), most) {
			found = joined(found, samples(tree.Sub[0]))
		}
		if tree.Min == 0 {
			found = append(found, sample{})
		}

		return found
	case syntax.OpConcat:
		found := []sample{{}}
		for _, sub := range tree.Sub {
			found = joined(found, samples(sub))
		}

		return found
	case syntax.OpAlternate:
		var found []sample
		for _, sub := range tree.Sub {
			found = append(found, samples(sub)...)
		}

		return found
	}

	// An empty match, and a word boundary.
	return []sample{{}}
}

// joined are the samples of one tree followed by those of the next.
func joined(before, after []sample) []sample {
	var found []sample
	for _, a := range before {
		for _, b := range after {
			if len(found) < most {
				found = append(found, sample{a.text + b.text, a.starts || b.starts, a.ends || b.ends, a.open || b.open})
			}
		}
	}

	return found
}

// member is a rune of a class, a letter or a digit of a host when it has one.
// The runes of a class are pairs of the ends of its ranges.
func member(class []rune) rune {
	for _, r := range "a1-" {
		for i := 0; i+1 < len(class); i += 2 {
			if class[i] <= r && r <= class[i+1] {
				return r
			}
		}
	}
	if len(class) > 0 {
		return class[0]
	}

	return 0
}
