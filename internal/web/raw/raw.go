// Package raw reports the text of a request that becomes a part of raw SQL, a shell line,
// HTML, Slack markup, or the path of a file, so that a visitor can write a query, a command,
// a script, or a mention of their own.
package raw

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/web/input"
)

// A language is what a function reads its text as.
type language int

const (
	query language = iota
	shell
	html
	// slack is what a conversion to slack.Markdown makes of its text (slack/text.go:9-16 of
	// go.laravel.com v0.5.0).
	slack
	path
)

// A taker is a function that takes a text as it is.
type taker struct {
	// at is the place of the text among the arguments.
	at int
	in language
	// whole is set for one whose text is a whole query, not a part of one.
	whole bool
	// binds says how the function takes the values of a query.
	binds binding
}

// A binding is how a function takes the values of a query.
type binding int

const (
	// The zero binding is a ? for each value, on every database.
	_ binding = iota
	// native is a placeholder of the database's own, such as $1.
	native
	// none is no value at all.
	none
)

const (
	dbPath    = "go.laravel.com/db"
	queryType = "(*" + dbPath + ".Query)."
	model     = "(*go.laravel.com/model.Builder[T])."
	conn      = "(*" + dbPath + ".DB)."
	runner    = "(*go.laravel.com/process.Runner)."
)

// takers are the functions of the framework that take such a text, by their full names.
var takers = map[string]taker{
	dbPath + ".Raw":           {},
	queryType + "SelectRaw":   {},
	queryType + "WhereRaw":    {},
	queryType + "OrWhereRaw":  {},
	queryType + "HavingRaw":   {},
	queryType + "OrderByRaw":  {},
	model + "WhereRaw":        {},
	model + "OrWhereRaw":      {},
	model + "HavingRaw":       {},
	model + "OrderByRaw":      {},
	dbPath + ".Exec":          {at: 1, whole: true},
	dbPath + ".Unprepared":    {at: 1, whole: true, binds: none},
	dbPath + ".Select":        {at: 1, whole: true},
	dbPath + ".SelectInto":    {at: 2, whole: true},
	dbPath + ".SelectOne":     {at: 1, whole: true},
	dbPath + ".SelectOneInto": {at: 2, whole: true},
	dbPath + ".SelectSets":    {at: 2, whole: true},
	dbPath + ".Cursor":        {at: 1, whole: true},
	conn + "Exec":             {at: 1, whole: true},
	conn + "Unprepared":       {at: 1, whole: true, binds: none},
	conn + "Select":           {at: 1, whole: true},
	conn + "SelectInto":       {at: 2, whole: true},
	conn + "SelectOne":        {at: 1, whole: true},
	conn + "SelectOneInto":    {at: 2, whole: true},
	conn + "SelectSets":       {at: 2, whole: true},
	conn + "ExecContext":      {at: 1, whole: true, binds: native},
	conn + "QueryContext":     {at: 1, whole: true, binds: native},
	conn + "QueryRowContext":  {at: 1, whole: true, binds: native},
	conn + "PrepareContext":   {at: 1, whole: true, binds: none},

	"go.laravel.com/process.Shell":      {at: 1, in: shell, whole: true},
	"go.laravel.com/process.StartShell": {at: 1, in: shell, whole: true},
	runner + "Shell":                    {at: 1, in: shell, whole: true},
	runner + "StartShell":               {at: 1, in: shell, whole: true},

	"go.laravel.com/web.HTML":     {in: html},
	"go.laravel.com/web.File":     {in: path},
	"go.laravel.com/web.Download": {in: path},
}

// programs are the functions that start a program, which may be a shell with its line.
var programs = []string{"go.laravel.com/process.Run", "go.laravel.com/process.Start", runner + "Run", runner + "Start"}

// meant match the names of an input, or of a function, whose text is a query, a command, or
// HTML on purpose, as in a console or a preview for the people who may use one.
var meant = map[language]*regexp.Regexp{
	query: regexp.MustCompile(`(?i)sql|statement|expression|console|explain`),
	shell: regexp.MustCompile(`(?i)command|cmd|script|shell|args|options|flags|console|terminal`),
	html:  regexp.MustCompile(`(?i)html|markup|body|content|preview|template|snippet|svg|source|code|embed|css|style`),
	slack: regexp.MustCompile(`(?i)markdown|markup|mrkdwn|slack|mention|emoji|template|body|content|message|text|snippet|code`),
}

// composing matches the names of the functions that show markup on purpose. One whose name
// has message in it, such as SendMessage, is where most messages are made.
var composing = regexp.MustCompile(`(?i)markdown|markup|mrkdwn|template|preview`)

// explained matches what comes before a whole query of its own.
var explained = regexp.MustCompile(`(?i)^\s*(explain|describe|desc|analyze)\b`)

// Run reports each such text. It is silent when anything may have checked the text, and for
// a query or a command that is the visitor's as a whole.
func Run(pass *analysis.Pass, facts *credential.Facts) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	c := &check{pass: pass, facts: facts, functions: map[ast.Node]*input.Function{}, reported: map[ast.Expr]bool{}, holding: map[*types.Var]bool{}}
	tests := testfile.Of(pass)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || tests.Has(n.Pos()) {
			return push
		}
		call := n.(*ast.CallExpr)
		if t, at := c.taker(call); at >= 0 && at < len(call.Args) {
			c.text(stack[1], call, call.Args[at], t, c.name(call))
		}
		if c.formats(stack[1], call) {
			c.text(stack[1], call, call.Args[0], taker{in: slack}, "slack.Markdown")
		}
		c.message(stack[1], call)

		return true
	})
}

// check is the check of a package.
type check struct {
	pass      *analysis.Pass
	facts     *credential.Facts
	functions map[ast.Node]*input.Function
	// reported are the texts that have a report. One may be in a query twice.
	reported map[ast.Expr]bool
	// holding are the variables of markup whose uses are being read.
	holding map[*types.Var]bool
}

// name gives the words for what call calls: web.HTML, or WhereRaw for a method.
func (c *check) name(call *ast.CallExpr) string {
	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn.Signature().Recv() != nil {
		return fn.Name()
	}

	return fn.Pkg().Name() + "." + fn.Name()
}

// taker gives how call takes a text as it is, and the place of the text, or -1.
func (c *check) taker(call *ast.CallExpr) (taker, int) {
	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn == nil {
		return taker{}, -1
	}
	shift := 0
	fun := ast.Unparen(call.Fun)
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if selection := c.pass.TypesInfo.Selections[sel]; selection != nil && selection.Kind() == types.MethodExpr {
			// The receiver is the first argument.
			shift = 1
		}
	}
	name := fn.Origin().FullName()
	if t, ok := takers[name]; ok {
		return t, t.at + shift
	}
	if slices.Contains(programs, name) && len(call.Args) == shift+4 && shells.MatchString(c.constant(call.Args[shift+1])) && c.constant(call.Args[shift+2]) == "-c" {
		return taker{in: shell, whole: true}, shift + 3
	}

	return taker{}, -1
}

// shells matches the programs that read a line as Shell does.
var shells = regexp.MustCompile(`^(/usr/bin/|/bin/)?(sh|bash|zsh|dash|ksh)$`)

func (c *check) constant(e ast.Expr) string {
	return input.Constant(c.pass, e)
}

// message checks the HTML of a mail.Message that call sends, which it does as it is when the
// message has no View. One in a variable may get a View later.
func (c *check) message(root ast.Node, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn == nil || !program.Framework(fn.Pkg()) || len(call.Args) != 2 {
		return
	}
	lit, ok := ast.Unparen(call.Args[1]).(*ast.CompositeLit)
	if !ok || !typename.Is(c.pass.TypesInfo.TypeOf(lit), "go.laravel.com/mail.Message") {
		return
	}
	var text ast.Expr
	for _, element := range lit.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			switch pair.Key.(*ast.Ident).Name {
			case "View":
				return
			case "HTML":
				text = pair.Value
			}
		}
	}
	if text != nil {
		c.text(root, call, text, taker{in: html}, "mail.Message")
	}
}

// function gives the declaration root with its texts.
func (c *check) function(root ast.Node) *input.Function {
	if c.functions[root] == nil {
		c.functions[root] = input.Of(c.pass, c.facts, root, func(call *ast.CallExpr, at int) bool {
			_, place := c.taker(call)

			return place == at || c.formats(root, call)
		})
	}

	return c.functions[root]
}

const slackPath = "go.laravel.com/slack"

// formats reports whether call, in the declaration root, is a conversion to slack.Markdown
// whose text goes into a message. Other code may still check the text of any other, as a
// function of the program that is given it does.
func (c *check) formats(root ast.Node, call *ast.CallExpr) bool {
	t := c.pass.TypesInfo.Types[call.Fun]

	return t.IsType() && typename.Is(t.Type, slackPath+".Markdown") && c.placed(c.function(root), call)
}

// placed reports whether markup does nothing but go into a value of the slack package, there
// or through variables of the function.
func (c *check) placed(f *input.Function, markup ast.Expr) bool {
	among := func(list []ast.Expr) int {
		return slices.IndexFunc(list, func(e ast.Expr) bool { return ast.Unparen(e) == markup })
	}
	switch up := f.Parent(markup).(type) {
	case *ast.BinaryExpr:
		return up.Op == token.ADD && c.placed(f, up)
	case *ast.KeyValueExpr:
		return ast.Unparen(up.Value) == markup && c.placed(f, up)
	case *ast.CompositeLit:
		return c.ofSlack(up) || c.placed(f, up)
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(c.pass.TypesInfo, up)

		return fn != nil && fn.FullName() == slackPath+".Markdownf" && c.placed(f, up)
	case *ast.AssignStmt:
		// A conversion has one result, so each place has a value of its own.
		target := ast.Unparen(up.Lhs[among(up.Rhs)])
		if field, ok := target.(*ast.SelectorExpr); ok {
			return c.ofSlack(field.X)
		}

		return c.held(f, target)
	case *ast.ValueSpec:
		return c.held(f, up.Names[among(up.Values)])
	}

	return false
}

// held reports whether e is a variable of the function that does nothing but go into a value
// of the slack package.
func (c *check) held(f *input.Function, e ast.Expr) bool {
	v, uses := f.Uses(e)
	if v == nil || c.holding[v] {
		return v != nil
	}
	c.holding[v] = true
	defer delete(c.holding, v)

	return !slices.ContainsFunc(uses, func(id *ast.Ident) bool {
		if assign, ok := f.Parent(id).(*ast.AssignStmt); ok && slices.ContainsFunc(assign.Lhs, func(lhs ast.Expr) bool { return ast.Unparen(lhs) == id }) {
			return false
		}

		return !c.placed(f, id)
	})
}

// ofSlack reports whether e is a value of a type of the slack package, or points to one.
func (c *check) ofSlack(e ast.Expr) bool {
	t := c.pass.TypesInfo.TypeOf(e)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == slackPath
}

// text reports each input of a request in e, which use takes as t says.
func (c *check) text(root ast.Node, use ast.Node, e ast.Expr, t taker, name string) {
	if c.pass.TypesInfo.Types[e].Value != nil {
		return
	}
	shown := meant[t.in]
	if t.in == slack {
		shown = composing
	}
	if decl, ok := root.(*ast.FuncDecl); ok && shown != nil && shown.MatchString(decl.Name.Name) {
		return
	}
	f := c.function(root)
	pieces := f.Pieces(e)
	// A text alone may be markup on purpose, such as an announcement that someone writes.
	// A piece that isn't known may be no more than a line break beside it.
	if t.in == slack && !slices.ContainsFunc(pieces, func(p input.Piece) bool { return p.Input == nil && strings.TrimSpace(p.Constant) != "" }) {
		return
	}
	line := ""
	for _, piece := range pieces {
		line += piece.Constant
		if !piece.Known && piece.Input == nil {
			// It may hold anything, a pipe included.
			line += "|"
		}
	}
	before, known := "", true
	for i, piece := range pieces {
		if piece.Input == nil {
			before += piece.Constant
			known = known && piece.Known

			continue
		}
		if t.whole && (strings.TrimSpace(before) == "" || explained.MatchString(before)) || meant[t.in] != nil && meant[t.in].MatchString(piece.Input.Name) {
			return
		}
		after := ""
		if i+1 < len(pieces) {
			after = pieces[i+1].Constant
		}
		if words := c.words(f, use, t, name, piece, before, after, line, known); words != "" && !c.reported[piece.Expr] && f.Unchecked(piece.Input, use) {
			c.reported[piece.Expr] = true
			c.pass.Report(analysis.Diagnostic{Pos: piece.Expr.Pos(), End: piece.Expr.End(), Message: words})
		}
		// What follows the input is no longer known to begin the text.
		before += "\x00"
	}
}

// words gives the report on piece, between the constant texts before and after it, or "" for
// one that is no hole. line has the constant parts of the whole text, and
// known is false when something else than an input comes before piece too.
func (c *check) words(f *input.Function, use ast.Node, t taker, name string, piece input.Piece, before, after, line string, known bool) string {
	text := types.ExprString(piece.Expr)
	origin := piece.Input.Origin
	switch t.in {
	case query:
		return fmt.Sprintf("this query allows SQL injection, since %s comes from the request and %s runs it as SQL%s", text, name, bound(t, before, after, known, strings.HasSuffix(name, "OrderByRaw")))
	case shell:
		return fmt.Sprintf("this command allows shell injection, since %s comes from the request and %s runs it%s", text, name, run(text, name, before, line))
	case slack:
		return "a visitor can write links and <!channel> into this message, since " + text + " comes from the request and slack.Markdown doesn't escape it: use slack.Markdownf"
	case html:
		if origin == input.Header {
			return ""
		}
		if name == "mail.Message" {
			return "this email allows HTML injection, since " + text + " comes from the request and HTML is sent unescaped: set View and Data in place of HTML"
		}
		if !c.answered(f, use) {
			return ""
		}

		return "this page allows cross-site scripting (XSS), since " + text + " comes from the request and web.HTML doesn't escape it: render a view with web.View"
	}
	// The parameters of a signed URL are the application's own, so only the body is surely the
	// visitor's. A relative path is cleaned before it is opened, so that /.. after a folder's
	// name that doesn't exist leads out too.
	if origin != input.Body || before == "" || (!known || strings.HasPrefix(before, "/")) && !strings.HasSuffix(before, "/") {
		return ""
	}

	return fmt.Sprintf("this path allows path traversal, since %s comes from the request and %s follows each .. in it: serve the file from a storage disk with web.Disk%s", text, name, strings.TrimPrefix(name, "web."))
}

// kept are the methods of a response that leave its body HTML, but for WithHeader.
var kept = []string{"WithStatus", "WithCookie", "WithoutCookie", "With", "WithInput", "WithHeader"}

// answered reports whether the handler returns the response that call makes as HTML. A header
// may make it another type, or keep its scripts from running.
func (c *check) answered(f *input.Function, call ast.Node) bool {
	for {
		sel, ok := f.Parent(call).(*ast.SelectorExpr)
		if !ok {
			stmt, ok := f.Parent(call).(*ast.ReturnStmt)

			return ok && f.Answers(stmt)
		}
		next, ok := f.Parent(sel).(*ast.CallExpr)
		if !ok || !slices.Contains(kept, sel.Sel.Name) {
			return false
		}
		if sel.Sel.Name == "WithHeader" {
			if key := http.CanonicalHeaderKey(c.constant(next.Args[0])); key == "" || strings.HasPrefix(key, "Content-") {
				return false
			}
		}
		call = next
	}
}

var (
	// compared matches SQL that a value follows, and opened one that a quoted value does.
	compared = regexp.MustCompile(`(?i)(=|<|(^|[^->])>|\blike)\s*$`)
	opened   = regexp.MustCompile(`(?i)([=<(,]|(^|[^->])>|\|\||\b(like|and|between|then|else))\s*$`)
	// ended matches SQL that can follow a value.
	ended = regexp.MustCompile(`^($|[\s),;])`)
	// listing and listed match the SQL around a text that is all of a list.
	listing = regexp.MustCompile(`(?i)\bin\s*\(\s*$`)
	listed  = regexp.MustCompile(`^\s*\)`)
	// valued matches the start of an order that may have a value next.
	valued = regexp.MustCompile(`(?i)\(|\bcase\b`)
)

// bound says how to write an input without its text in the SQL. A ? takes the place of a
// value, and never that of a name or an order. SQLite orders each text after each number when
// neither side is a column, as in count(*) > ?, so a text without quotes that is a number has
// to be converted. One in quotes was a text before. orders is whether the SQL is an order,
// whose terms are columns but for the arguments of a function and the values of a case.
func bound(t taker, before, after string, known, orders bool) string {
	placeholder := "?"
	switch t.binds {
	case native:
		placeholder = "a placeholder of the database"
	case none:
		return ""
	}
	switch quote := strings.LastIndexByte(before, '\''); {
	case !known:
		// It may open a quote.
	case strings.Count(before, "'")%2 == 1 && opened.MatchString(before[:quote]):
		return fmt.Sprintf(": write %s for the whole text and its quotes, and pass the text as an argument", placeholder)
	case strings.Count(before, "'")%2 == 0 && compared.MatchString(before) && ended.MatchString(after):
		return fmt.Sprintf(": write %s for it, and pass it as an argument, converted with strconv if it is a number", placeholder)
	case strings.Count(before, "'")%2 == 0 && t.binds != native && listing.MatchString(before) && listed.MatchString(after):
		return ": write in (?), and pass db.In with a slice of the values, each converted with strconv if it is a number"
	case orders && !valued.MatchString(before):
		return ": choose the column or the order in a switch over the ones that you allow"
	}

	return fmt.Sprintf(": write %s for a value, and pass it as an argument, converted with strconv if it is a number; choose a column or an order in a switch over the ones that you allow", placeholder)
}

var (
	// nested matches a line whose arguments may be a program, or code of one, so that an
	// argument of its own makes no input safe there: a program that runs others or takes
	// code, and an option that does, such as the -TT of zip.
	nested = regexp.MustCompile(`(?i)\b(ssh|sh|bash|zsh|dash|ksh|fish|su|sudo|env|nohup|nice|time|timeout|watch|parallel|eval|exec|xargs|cmd|powershell|pwsh|awk|find|cd|export|source|sed|jq|mysql|psql|sqlite3|perl|python[\d.]*|ruby|node|deno|bun|php|lua|osascript|make|vim?|gdb)\b|\s-[a-z]{0,2}[cer]\b|\s--run\b|\s--[\w-]*(execute|command|expression|script|program|rsh|pack|askpass)\b|(?-i:\s-\w*TT)`)
	// plain matches a line of a program that takes its arguments for data, such as texts,
	// files, and hosts. Another may run what an argument names, as npx and docker run do.
	plain = regexp.MustCompile(`^\s*([^\s/]*/)*(basename|cat|chmod|chown|cksum|cp|curl|cut|date|df|diff|dig|dirname|du|echo|egrep|ffmpeg|ffprobe|fgrep|file|git\s+(add|blame|branch|cat-file|checkout|commit|diff|log|ls-files|ls-tree|merge-base|rev-list|rev-parse|shortlog|show|status|switch|tag)|grep|gunzip|gzip|head|host|id|kill|ln|ls|md5sum|mkdir|mv|nslookup|pdfinfo|pdftoppm|pdftotext|ping6?|printf|pwd|readlink|realpath|rm|rmdir|sha\d+sum|stat|tail|touch|traceroute|uname|unzip|wc|wget|whois|zip)\s`)
	// joined matches a line that only a shell can run, such as one that sets a variable first.
	joined = regexp.MustCompile("^\\s*\\w+=|[|&;<>*?$`(){}~\\n\\[]")
)

// run says how to give the input to a program as an argument, or "" when the line isn't one
// program that is known to take its arguments for data, or when an option takes code.
func run(text, name, before, line string) string {
	if !plain.MatchString(before) || nested.MatchString(line) || joined.MatchString(line) {
		return ""
	}
	method := "process.Run"
	if strings.Contains(name, "Start") {
		method = "process.Start"
	}

	return fmt.Sprintf(": start the program itself with %s, with %s as an argument of its own, and refuse one that starts with -", method, text)
}
