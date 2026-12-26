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
	"github.com/mpyw/laravel-go-lint/internal/typename"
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
			if literal, ok := e.(*ast.CompositeLit); ok && typename.Is(pass.TypesInfo.TypeOf(literal), handleCORS) {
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
			match(pass, call.Args[0], pattern, fn.Name() == "MustCompilePOSIX")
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
	// named is a host with a domain name.
	named = regexp.MustCompile(`^([a-z0-9-]+\.)+[a-z]{2,}$`)
	// local is a host of the developer's machine, and private a name that no one can
	// register: one that is kept for tests, or for networks of a home or a company.
	local   = regexp.MustCompile(`^(localhost|\d+(\.\d+){3})$`)
	private = regexp.MustCompile(`\.(corp|example|home|internal|invalid|lan|local|localhost|test)$`)
	// origin is an origin with or without a port.
	origin = regexp.MustCompile(`^(https?://)((?:[a-z0-9-]+\.)*[a-z0-9-]+)(:[0-9]+)?$`)
	// second is the end of a domain name under a country's, such as co.jp, where
	// a site's name comes before both.
	second = regexp.MustCompile(`\.(ac|co|com|edu|go|gov|ne|net|or|org)\.[a-z]{2}$`)
)

// site is the part of a host that its owner has registered, such as example.com
// of app.example.com. It is the whole of a local one, and "" for a host that names no
// site, such as local or co.jp.
func site(host string) string {
	if local.MatchString(host) {
		return host
	}
	labels := strings.Split(host, ".")
	n := 2
	if second.MatchString("." + host) {
		n = 3
	}
	if !named.MatchString(host) || len(labels) < n {
		return ""
	}

	return strings.Join(labels[len(labels)-n:], ".")
}

// registrable reports whether host is a site that anyone may register one like.
func registrable(host string) bool {
	return named.MatchString(host) && site(host) == host && !private.MatchString(host)
}

// A reading is what a pattern lets in, as far as its samples show.
type reading struct {
	// escaped is the pattern with a \ before each dot that stands for one.
	escaped string
	matches func(string) bool
	// sites are those that the pattern writes out, and origins those of them that it
	// matches, the ones without a port first.
	sites, origins []string
}

// understand reads a pattern. It returns nil for one that doesn't compile.
func understand(pattern string) *reading {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	r := &reading{escaped: escape(pattern), matches: compiled.MatchString}
	// What a dot is written for is read from the pattern that escapes it, which
	// syntax.Parse takes as it does the other.
	tree, _ := syntax.Parse(r.escaped, syntax.Perl)
	found := samples(tree)
	for _, s := range found {
		if own := s.site(); own != "" && !slices.Contains(r.sites, own) {
			r.sites = append(r.sites, own)
		}
	}
	add := func(o string) {
		if parts := origin.FindStringSubmatch(o); parts != nil && r.matches(o) && slices.Contains(r.sites, site(parts[2])) {
			r.origins = append(r.origins, o)
		}
	}
	for _, s := range found {
		// The pattern may begin within the scheme or the host.
		for _, before := range []string{"", "https:", "http:", "https://", "http://", "https", "http", "https://a"} {
			add(before + s.text)
		}
	}
	for _, own := range r.sites {
		for _, before := range []string{"", "www.", "a.b."} {
			for _, port := range []string{"", ":3000"} {
				add("https://" + before + own + port)
				add("http://" + before + own + port)
			}
		}
	}
	slices.SortStableFunc(r.origins, func(a, b string) int { return strings.Count(a, ":") - strings.Count(b, ":") })

	return r
}

// lets reports whether the pattern matches an origin of another site, and lets in no site
// that nobody lists, as \.com$ does.
func (r *reading) lets(scheme, host, port string) bool {
	anyone := func(top string) bool { return r.matches(scheme + "evil" + top + port) }

	return named.MatchString(host) && !slices.Contains(r.sites, site(host)) && r.matches(scheme+host+port) &&
		!anyone(host[strings.LastIndexByte(host, '.'):]) && !anyone(".com")
}

// escape puts a \ before each dot of a pattern that stands between two parts of a
// host, as that of app.example\.com does. A dot with a star after it stands for
// other characters. One in a class stands for itself, with a \ or without.
func escape(pattern string) string {
	var escaped strings.Builder
	literal := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case literal:
			literal = !strings.HasPrefix(pattern[i:], `\E`)
		case c == '\\' && i+1 < len(pattern):
			literal = pattern[i+1] == 'Q'
			escaped.WriteByte(c)
			i++
		case c == '.' && i > 0 && joins(pattern[i-1:i], ")]}*+?") && joins(following(pattern[i+1:]), "("):
			escaped.WriteByte('\\')
		}
		escaped.WriteByte(pattern[i])
	}

	return escaped.String()
}

// following is what a pattern goes on with after the groups that end first.
func following(rest string) string {
	if strings.HasPrefix(rest, ")") {
		return strings.TrimLeft(rest, ")?*+")
	}

	return rest
}

// joins reports whether text begins with a character of a host's name, or with
// one of others.
func joins(text, others string) bool {
	const name = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	return text != "" && strings.Contains(name+others, text[:1])
}

// match reports a pattern that matches an origin of another site.
func match(pass *analysis.Pass, at ast.Expr, pattern string, posix bool) {
	other, cause := hole(pattern)
	if other == "" {
		return
	}
	advice := ""
	// POSIX has no \d.
	if !posix {
		advice = mend(pattern)
	}
	pass.ReportRangef(at, "this pattern also matches the origin of another site, such as %s, since %s%s", other, cause, advice)
}

// hole finds an origin of another site that a pattern matches, from an origin of a site
// that the pattern writes out: a domain that ends like it, a host that goes on, or a host
// with a letter where a dot isn't escaped. It returns the cause too. The origin is ""
// when there is none.
func hole(pattern string) (other, cause string) {
	r := understand(pattern)
	if r == nil {
		return "", ""
	}
	const dot = "a . in it matches any character"
	escaped := regexp.MustCompile(r.escaped)
	dotted := func(o string) bool { return !escaped.MatchString("https://"+o) && !escaped.MatchString("http://"+o) }
	// A find gives an origin of another site that is like one of the pattern's own.
	type find func(scheme, host, port string) (other, cause string)
	longer := func(cause string, holds func(name string) bool) find {
		return func(scheme, host, port string) (string, string) {
			own := site(host)
			for _, name := range []string{"evil-" + strings.TrimPrefix(own, "-"), "evil" + own} {
				if registrable(own) && r.lets(scheme, name, port) && holds(name+port) {
					return scheme + name + port, cause
				}
			}

			return "", ""
		}
	}
	undotted := func(scheme, host, port string) (string, string) {
		own := site(host)
		cause := `it doesn't require a \. before ` + own
		if strings.HasPrefix(own, "-") {
			// A . there would name no host.
			cause = "any name may stand before " + own
		}

		return longer(cause, func(string) bool { return true })(scheme, host, port)
	}
	onward := func(cause, rest string) find {
		return func(scheme, host, port string) (string, string) {
			other := scheme + host + ".evil.test" + port
			// A pattern of a developer's may let each .test in.
			if r.matches(other+rest) && r.lets(scheme, host+".evil.invalid", port) {
				return other, cause
			}

			return "", ""
		}
	}
	letter := func(scheme, host, port string) (string, string) {
		// No domain ends in a name with a letter for the last dot.
		for i := range max(0, strings.LastIndexByte(host, '.')) {
			if name := host[:i] + "x" + host[i+1:]; host[i] == '.' && registrable(site(name)) && r.lets(scheme, name, port) && dotted(name+port) {
				return scheme + name + port, dot
			}
		}

		return "", ""
	}
	for _, find := range []find{
		// No .* takes a new line, and no [^/]* a slash, so a match goes past these
		// only when no ^ or $ is in its way.
		longer("no ^ starts its match", func(o string) bool { return r.matches("/\n" + o) }),
		onward("no $ ends its match", "/\n"),
		longer(dot, dotted),
		letter,
		undotted,
		onward("its host may go on before the $", ""),
	} {
		for _, o := range r.origins {
			parts := origin.FindStringSubmatch(o)
			if other, cause := find(parts[1], parts[2], parts[3]); other != "" {
				return other, cause
			}
		}
	}

	return "", ""
}

// anyPort ends a match at the end of an origin, with or without a port.
const anyPort = `(:\d+)?$`

// written is a pattern of one host that is written out, once its dots are escaped: a ^, a
// scheme, what stands before the host, the host, a port, a .* that lets it go on, and a $.
// Before the host is a .* or its like, or names that end in a dot. mend is certain of what
// such a pattern is written for, and of no other's.
var written = func() *regexp.Regexp {
	const (
		word  = `[a-z0-9](?:[a-z0-9-]*[a-z0-9])?`
		part  = `(?:[a-z0-9-]|\\[dw]|\[[^\[\]]+\]|\.[*+]|\((?:\?:)?[a-z0-9-]+(?:\|[a-z0-9-]+)*\))[*+?]?`
		names = `(?:(?:` + part + `)+?\\\.)+?`
		digit = `(?:\\d|\[0-9\])(?:[*+]|\{\d+(?:,\d*)?\})?|\d+`
		port  = `:(?:` + digit + `|\((?:\?:)?\d+(?:\|\d+)*\))`
	)

	return regexp.MustCompile(`^(\^?)((?:https\?|https?):(?://|\\/\\/))?` +
		`(|\.|\\\.|(?:\.|\[\^/\])[*+]|` + names + `|\((?:\?:)?` + names + `\)[?*])` +
		`(` + word + `(?:\\\.` + word + `)+|localhost)` +
		`(` + port + `|\((?:\?:)?` + port + `\)\??)?(\.\*)?(\$?)$`)
}()

// wild is a part of a name in a pattern that stands for more than what is written.
var wild = regexp.MustCompile(`(?:\\[dw]|\[[^\[\]]+\]|\([^()]*\)|[a-z0-9.-])[*+?]+|\\[dw]|\[[^\[\]]+\]`)

// mixes reports whether the last name of names, which stand before a host and end in a dot,
// is written out in part only, as those of .*?example\. and my-app-.*\. are. That host may
// be one that anyone registers a name under, as me.uk is, and then no change to its end
// keeps another site out.
func mixes(names string) bool {
	// No name has a #.
	all := strings.Split(strings.TrimSuffix(wild.ReplaceAllString(names, "#"), `\.`), `\.`)
	last := all[len(all)-1]

	return strings.Contains(last, "#") && strings.Trim(last, "#") != ""
}

// mend says how to change a pattern that a hole is found in, or "" when it isn't of the
// shape that written has, or its host names no site. Each change only takes origins away: it
// ends the match, escapes a dot, or takes a ([^/]+\.)? for what stands before the host and
// lets in any name.
func mend(pattern string) string {
	escaped := escape(pattern)
	m := written.FindStringSubmatch(escaped)
	if m == nil {
		return ""
	}
	start, scheme, before, host, port, goes, end := m[1], m[2], m[3], m[4], m[5], m[6], m[7]
	name := strings.ReplaceAll(host, `\`, "")
	if site(name) == "" {
		// What stands before co.uk holds the site's name, as .*example\. does.
		return ""
	}
	own := registrable(name)
	// optional is a group that the host may do without, as (www\.)? is and (www)\. isn't.
	optional := strings.HasPrefix(before, "(") && !strings.HasSuffix(before, `\.`)
	names := before
	if optional {
		names = strings.TrimPrefix(strings.TrimPrefix(strings.TrimRight(before, ")?*"), "("), "?:")
	}
	// joined is a .* or its like that takes a part of the host's name too.
	joined := before != "" && strings.Contains("*+", before[len(before)-1:]) && !optional
	// Without a scheme, a . before the host may be the / of one.
	loose := scheme == "" && strings.HasSuffix(before, `\.`) && !strings.HasPrefix(pattern, start+before)
	// open lets a name go on before the host.
	open := loose || joined || start+scheme == "" && (before == "" || before == "." || optional)
	rewrite := func(sub string) {
		start, before = "^", sub
		if scheme == "" {
			scheme = "https?://"
		}
	}
	switch {
	case mixes(names):
		return ""
	case loose && before != `.*\.` && before != `.+\.`, scheme == "" && start == "^" && !strings.HasPrefix(before, "."):
		// The scheme is matched by a part that isn't written for it.
		return ""
	case open && !own && strings.Count(name, ".") > 1 && named.MatchString(name):
		// The site may be the whole host, as example.me.uk is, and no $ closes its start.
		return ""
	case own && joined && before[len(before)-1] == '+' && (scheme != "" || before[0] == '['):
		// The host alone doesn't match.
		rewrite(`[^/]+\.`)
	case loose, own && open:
		rewrite(`([^/]+\.)?`)
	}
	fixed := start + scheme + before + host + port + "$"
	orPort := ""
	if port == "" && (end == "" || goes != "") {
		orPort = anyPort + " to allow any port"
	}
	switch {
	case fixed == pattern+"$":
		if orPort != "" {
			orPort = ", or with " + orPort
		}

		return ": end it with $" + orPort
	case fixed == escaped:
		return `: escape it with a \, as in ` + fixed
	case orPort != "":
		orPort = ", or end it with " + orPort
	}

	return ": write " + fixed + orPort
}

// A sample is a text that a pattern may match.
type sample struct {
	text string
	// open has an o for each byte of text that stands for others, as that of a
	// class does, and a - for each other.
	open string
}

// ending is the host that a text ends with, and its port.
var ending = regexp.MustCompile(`([^/:]*)(?::[0-9]*)?/?$`)

// site is the site that the sample shows in letters that stand for themselves, or "".
func (s sample) site() string {
	at := ending.FindStringSubmatchIndex(s.text)
	start := max(at[2], strings.LastIndexByte(s.open[:at[3]], 'o')+1)

	return site(strings.TrimLeft(s.text[start:at[3]], "."))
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

		return []sample{{text: literal, open: strings.Repeat("-", len(literal))}}
	case syntax.OpCharClass:
		text := string(member(tree.Rune))

		return []sample{{text: text, open: strings.Repeat("o", len(text))}}
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return []sample{{text: "a", open: "o"}, {text: ".", open: "-"}}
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

	// An empty match, such as that of a ^, a $, or a word boundary.
	return []sample{{}}
}

// joined are the samples of one tree followed by those of the next.
func joined(before, after []sample) []sample {
	var found []sample
	for _, a := range before {
		for _, b := range after {
			if len(found) < most {
				found = append(found, sample{a.text + b.text, a.open + b.open})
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
