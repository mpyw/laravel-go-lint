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
	// named is a host with a domain name, which anyone may register one like.
	named = regexp.MustCompile(`^([a-z0-9-]+\.)+[a-z]{2,}$`)
	// origin is an origin with or without a port.
	origin = regexp.MustCompile(`^(https?://)((?:[a-z0-9-]+\.)*[a-z0-9-]+)(:[0-9]+)?$`)
	// second is the end of a domain name under a country's, such as co.jp, where
	// a site's name comes before both.
	second = regexp.MustCompile(`\.(ac|co|com|edu|go|gov|ne|net|or|org)\.[a-z]{2}$`)
)

// site is the part of a host that its owner has registered, such as example.com
// of app.example.com. It is the whole of a host without a domain name.
func site(host string) string {
	if !named.MatchString(host) {
		return host
	}
	labels := strings.Split(host, ".")
	n := 2
	if second.MatchString(host) {
		n = 3
	}

	return strings.Join(labels[max(0, len(labels)-n):], ".")
}

// siteOf is the site of an origin.
func siteOf(o string) string { return site(origin.FindStringSubmatch(o)[2]) }

// A reading is what a pattern lets in, as far as its samples show.
type reading struct {
	pattern  string
	compiled *regexp.Regexp
	samples  []sample
	// escaped is the pattern with a \ before each dot that stands for one.
	escaped string
	// sites are those that the pattern is written for. open is whether a part of
	// each stands for others, as in [a-z]+\.com. When only some of them are like
	// that, they are here too, after the others.
	sites []string
	open  bool
	// origins are some of these sites, whether the pattern matches them or not.
	origins []string
	// holes are the origins of other sites that the pattern matches.
	holes []string
}

// understand reads a pattern. It returns nil for one that doesn't compile.
func understand(pattern string) *reading {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	r := &reading{pattern: pattern, compiled: compiled, escaped: escape(pattern)}
	// What a dot is written for is read from the pattern that escapes it, which
	// syntax.Parse takes as it does the other.
	tree, _ := syntax.Parse(r.escaped, syntax.Perl)
	r.samples = samples(tree)
	add := func(o string) {
		r.origins = append(r.origins, o)
		if s := siteOf(o); !slices.Contains(r.sites, s) {
			r.sites = append(r.sites, s)
		}
	}
	for _, o := range r.matched(false) {
		add(o)
	}
	r.open = len(r.sites) == 0
	listed := slices.Clone(r.sites)
	for _, o := range r.matched(true) {
		// The aexample.com of .*example\.com is a mistake, as the example.com shows
		// that the pattern matches too. Without one, it may be what is meant.
		if !slices.ContainsFunc(listed, func(s string) bool { return strings.HasSuffix(siteOf(o), s) }) {
			add(o)
		}
	}
	for _, s := range r.sites {
		befores := []string{""}
		if named.MatchString(s) {
			befores = append(befores, "www.", "a.b.")
		}
		for _, before := range befores {
			for _, port := range []string{"", ":3000"} {
				r.origins = append(r.origins, "https://"+before+s+port, "http://"+before+s+port)
			}
		}
	}
	for _, o := range r.others() {
		if compiled.MatchString(o) {
			r.holes = append(r.holes, o)
		}
	}

	return r
}

// matched are the origins of the samples that the pattern matches, with and
// without a scheme and a subdomain, of the sites that are open or not.
func (r *reading) matched(open bool) []string {
	var found []string
	for _, s := range r.samples {
		// A name that a domain ends with, as in evil-example.com, is another
		// site's, and one before a subdomain may be the application's.
		befores := []string{"", "http", "https", "http:", "https:", "http://", "https://", "https://www."}
		if host, _, _ := strings.Cut(s.text, ":"); !named.MatchString(host) || site(host) != host {
			befores = append(befores, "https://www")
		}
		for _, before := range befores {
			o := before + s.text
			parts := origin.FindStringSubmatchIndex(o)
			if parts == nil || !r.compiled.MatchString(o) {
				continue
			}
			end := parts[5] - len(before)
			start := end - len(site(o[parts[4]:parts[5]]))
			if strings.Contains(s.open[max(0, start):end], "o") == open {
				found = append(found, o)
			}
		}
	}

	return found
}

// others are origins like those that the pattern matches, of sites that it isn't
// written for: with a host that goes on, with more before the site's name, and
// with a letter in place of a dot, but for the last, since no domain ends in
// such a name.
func (r *reading) others() []string {
	var found []string
	for _, o := range r.origins {
		if !r.compiled.MatchString(o) {
			continue
		}
		parts := origin.FindStringSubmatch(o)
		scheme, host, port := parts[1], parts[2], parts[3]
		hosts := []string{host + ".evil.test"}
		if named.MatchString(host) {
			hosts = append(hosts, "evil-"+site(host), "evil"+site(host))
			for i := range strings.LastIndex(host, ".") {
				if host[i] == '.' {
					hosts = append(hosts, host[:i]+"x"+host[i+1:])
				}
			}
		}
		for _, other := range hosts {
			if named.MatchString(other) && !slices.Contains(r.sites, site(other)) {
				found = append(found, scheme+other+port)
			}
		}
	}

	return found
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

const (
	// before lets in a scheme and any subdomain before a domain.
	before = `^https?://([^/]+\.)?`
	// anyPort ends a match at the end of an origin, with or without a port.
	anyPort = `(:\d+)?$`
	// orPort is the advice that names it.
	orPort = `with ` + anyPort + ` to allow any port`
)

// match reports a pattern that matches an origin of another site.
func match(pass *analysis.Pass, at ast.Expr, pattern string) {
	if other, cause, advice := hole(pattern); other != "" {
		pass.ReportRangef(at, "this pattern also matches the origin of another site, such as %s, since %s%s", other, cause, advice)
	}
}

// hole finds an origin of another site that a pattern matches, from an origin
// that the pattern is written for: a host that goes on, where no $ ends the
// match, a domain that ends like it, where no ^ starts it or nothing asks for a
// dot before it, or a host with a letter where a dot isn't escaped. It returns the cause, and what to change when
// that is certain. The origin is "" when there is none.
func hole(pattern string) (other, cause, advice string) {
	r := understand(pattern)
	if r == nil || len(r.holes) == 0 {
		return "", "", ""
	}
	if other := r.unended(); other != "" {
		return other, "no $ ends its match", r.end()
	}
	other, anything := r.unstarted()
	if !anything && other != "" {
		return other, "no ^ starts its match", r.start()
	}
	goes, ended := r.goes()
	prefixed, domain := r.prefixed()
	switch {
	case anything:
		// A pattern such as \w+\.com$ lets in domains that nobody lists.
	case goes != "" && !ended:
		return goes, "no $ ends its match", r.end()
	case r.takes(r.escaped, true):
		// One without a port, when the pattern matches one.
		other := slices.MinFunc(r.holes, func(a, b string) int { return strings.Count(a, ":") - strings.Count(b, ":") })

		return other, "a . in it matches any character", `: escape it with a \, as in ` + r.escaped
	case prefixed != "":
		return prefixed, `it doesn't require a \. before ` + domain, r.dotted()
	case goes != "":
		return goes, "its host may go on before the $", r.cut()
	}

	return "", "", ""
}

// unended returns the origin of another site whose host goes on after what the
// pattern matches, or "" when there is none.
func (r *reading) unended() string {
	for _, s := range r.samples {
		if other := s.text + ".evil.test"; !s.ends && slices.Contains(r.holes, other) {
			return other
		}
	}

	return ""
}

// unstarted returns the origin of another site whose domain ends like the one
// that a match of the pattern begins with, or "" when there is none. It reports
// whether the pattern matches domains that it doesn't list too.
func (r *reading) unstarted() (other string, anything bool) {
	for _, s := range r.samples {
		evil := "https://evil-" + s.text
		// The aexample.com of .example\.com is no domain that the pattern is
		// written for.
		longer := func(of string) bool { return s.text != of && strings.HasSuffix(s.text, of) }
		if s.starts || !named.MatchString(s.text) || site(s.text) != s.text || slices.ContainsFunc(r.sites, longer) || !r.compiled.MatchString(s.text) || !r.compiled.MatchString(evil) {
			continue
		}
		if strings.Contains(s.open, "o") {
			return "", true
		}
		if other == "" {
			other = evil
		}
	}

	return other, false
}

// goes returns the origin of another site whose host goes on after that of a site
// that the pattern is written for, where unended finds none: the pattern says no
// scheme, or has a .* before its $.
func (r *reading) goes() (other string, ended bool) {
	for _, hole := range r.holes {
		if strings.HasSuffix(origin.FindStringSubmatch(hole)[2], ".evil.test") && (other == "" || len(hole) < len(other)) {
			other = hole
		}
	}
	// Whether a $ ends the matches that the host goes on in.
	ended = !slices.ContainsFunc(r.samples, func(s sample) bool { return !s.ends })

	return other, ended
}

// cut returns the advice for a pattern whose host goes on before its $, or ""
// when none is certain.
func (r *reading) cut() string {
	// Without the .*, the pattern matches nothing that it doesn't match now.
	if rest, found := strings.CutSuffix(r.escaped, ".*$"); found {
		end := anyPort
		if r.ports() {
			end = "$"
		}
		if fixed := understand(rest + end); fixed != nil && len(fixed.holes) == 0 {
			return ": write " + rest + end
		}
	}

	return r.dotted()
}

// prefixed returns the origin of a domain whose name ends with that of a site
// that the pattern is written for, as evil-example.com does, and that site.
func (r *reading) prefixed() (other, domain string) {
	if r.open {
		return "", ""
	}
	for _, s := range r.sites {
		for _, hole := range r.holes {
			host := origin.FindStringSubmatch(hole)[2]
			// No one can register a name under localhost.
			if (host == "evil-"+s || host == "evil"+s) && named.MatchString(s) && !strings.HasSuffix(s, "localhost") {
				return hole, s
			}
		}
	}

	return "", ""
}

// ported is a part of a pattern that matches a port.
var ported = regexp.MustCompile(`:[0-9]`)

// ports reports whether the pattern says which ports it takes.
func (r *reading) ports() bool {
	return slices.ContainsFunc(r.samples, func(s sample) bool { return ported.MatchString(s.text) })
}

// ends returns the advice to end a pattern's match, with a $, or with any port
// where the pattern says nothing of ports. It is "" when neither is certain.
// Without the port, pattern is one that a $ can follow.
func (r *reading) ends(pattern, how, plain, or string) string {
	if !r.takes(pattern+"$", r.ports()) || !r.ports() && !r.takes(pattern+anyPort, true) {
		return ""
	}
	if r.ports() {
		return how + plain
	}

	return how + plain + or + orPort
}

// hosts are the hosts that a plain pattern may be written for: the first site,
// and the shortest host of it that the pattern matches.
func (r *reading) hosts() []string {
	shortest := ""
	for _, o := range r.origins {
		host := origin.FindStringSubmatch(o)[2]
		if site(host) == r.sites[0] && r.compiled.MatchString(o) && (shortest == "" || len(host) < len(shortest)) {
			shortest = host
		}
	}
	if shortest == "" || shortest == r.sites[0] {
		return r.sites[:1]
	}

	return []string{r.sites[0], shortest}
}

// dotted returns the advice for a pattern that takes a name that ends with its
// domain, or "" when none is certain.
func (r *reading) dotted() string {
	for _, host := range r.hosts() {
		for _, end := range []string{"$", anyPort} {
			if plain := r.plain(host) + end; r.takes(plain, true) {
				return ": write " + plain
			}
		}
	}

	return ""
}

// end returns the advice for a pattern whose match no $ ends, or "" when none is
// certain. Each advice is right with a $ and with any port.
func (r *reading) end() string {
	group := func(pattern string) string { return "(" + pattern + ")" }
	for _, a := range []string{
		r.ends(r.pattern, ": end it with $", "", ", or "),
		r.ends(group(r.pattern), ": put it in a group, and end that with $", "", ", or "),
		r.ends(r.escaped, ": escape its dots and end it with $, as in ", r.escaped+"$", ", or "),
		r.ends(group(r.escaped), ": escape its dots, put it in a group, and end that with $, as in ", group(r.escaped)+"$", ", or "),
	} {
		if a != "" {
			return a
		}
	}
	if r.open {
		return ""
	}
	for _, host := range r.hosts() {
		if a := r.ends(r.plain(host), ": write ", r.plain(host)+"$", ", or end it "); a != "" {
			return a
		}
	}

	return ""
}

// start returns the advice for a pattern whose match no ^ starts, or "" when none
// is certain.
func (r *reading) start() string {
	plain := r.plain(r.sites[0]) + "$"
	if !r.takes(plain, true) {
		plain = r.plain(r.sites[0]) + anyPort
	}
	alone := strings.TrimSuffix(r.escaped, "$") == regexp.QuoteMeta(r.sites[0])
	switch {
	case alone && r.takes(plain, true):
		return ": write " + plain
	case r.takes(before+r.pattern, true):
		return ": start it with " + before
	case r.takes(before+"("+r.pattern+")", true):
		return ": put it in a group, and write " + before + " before that"
	case r.takes(plain, true):
		return ": write " + plain
	}

	return r.ends(before+"("+r.pattern+")", ": put it in a group, write "+before+" before that, and end it with $", "", ", or ")
}

// plain is a pattern of a host and all its subdomains, without its end, for the
// schemes that the pattern matches.
func (r *reading) plain(host string) string {
	secure, open := false, false
	for _, o := range r.origins {
		secure = secure || strings.HasPrefix(o, "https:") && r.compiled.MatchString(o)
		open = open || strings.HasPrefix(o, "http:") && r.compiled.MatchString(o)
	}
	start := before
	if !open {
		start = strings.Replace(start, "s?", "s", 1)
	} else if !secure {
		start = strings.Replace(start, "s?", "", 1)
	}

	return start + regexp.QuoteMeta(host)
}

// takes reports whether a pattern is right in place of r's: it matches no other
// site, and of the sites that r's is written for, the same origins. Without
// ports, it may leave out the origins that have one.
func (r *reading) takes(pattern string, ports bool) bool {
	fixed := understand(pattern)
	if fixed == nil || len(fixed.holes) > 0 || slices.ContainsFunc(r.others(), fixed.compiled.MatchString) {
		return false
	}

	return !slices.ContainsFunc(r.origins, func(o string) bool {
		if !ports && origin.FindStringSubmatch(o)[3] != "" {
			return false
		}

		return r.compiled.MatchString(o) != fixed.compiled.MatchString(o)
	})
}

// A sample is a text that a pattern may match, whether the way that it takes
// through the pattern passes a ^ or a $.
type sample struct {
	text string
	// open has an o for each byte of text that stands for others, as that of a
	// class does, and a - for each other.
	open         string
	starts, ends bool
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
				found = append(found, sample{a.text + b.text, a.open + b.open, a.starts || b.starts, a.ends || b.ends})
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
