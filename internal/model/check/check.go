// Package check reports the names that calls into go.laravel.com/model
// pass and the framework would panic on.
package check

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"strings"

	lstr "go.laravel.com/str"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/calls"
	"github.com/mpyw/laravel-go-lint/internal/model/fix"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/suggest"
)

// A Category is a group of checks that one analyzer runs.
type Category int

const (
	// Relations checks relationship names, their kinds, the models that
	// calls pass with them, and the aggregate fields they need.
	Relations Category = 1 << iota
	// Columns checks column names, and the types that calls pass as
	// models.
	Columns
)

// Run reports the calls in pass that break a check of cat.
func Run(pass *analysis.Pass, cat Category) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	for cur := range insp.Root().Preorder((*ast.CallExpr)(nil)) {
		// A factory method makes its calls in order, and the framework
		// reaches the next only when the last returns.
		for _, c := range calls.Of(pass.TypesInfo, cur.Node().(*ast.CallExpr)) {
			ch := &checker{pass: pass, reader: reader, cat: cat, call: c}
			if !ch.run() {
				break
			}
		}
	}
}

// Passes reports whether the framework is known to get past every name that
// c, a call of a Builder method that checks a column, gives it, and to use
// each as a single column. So each name is a constant, the relationship path
// ends at a model, and each column is one that the framework finds, or
// leaves to the database as another table's, which an update can't write. A
// column that names an embedded struct doesn't pass, since the framework
// compares and writes its columns in a way of its own. It doesn't look for a mistake in the tag or the models of a
// relationship on the path, which can panic before the column is used.
// Passes reports no mistake: Run does, for the calls it finds one in.
func Passes(pass *analysis.Pass, reader *schema.Reader, c calls.Call) bool {
	// A checker without a Category reports nothing.
	ch := &checker{pass: pass, reader: reader, call: c}
	m := reader.Read(c.Model)
	for _, arg := range c.Spec.Args {
		exprs, ss := ch.exprs(arg), ch.strings(arg)
		// m is T, or the model at the end of the path before the column. A
		// morph_to relationship's interface isn't Usable.
		if m == nil || !m.Usable() || len(ss) == 0 || len(ss) < len(exprs) || arg.Shape == calls.Last && len(exprs) > 1 {
			return false
		}
		if arg.Role == calls.RelationPath {
			r, _, _ := ch.relation(m, ss[0], true)
			if r == nil {
				return false
			}
			m = reader.Read(r.Related)
			continue
		}
		if slices.ContainsFunc(ss, func(s str) bool { return !finds(m, arg.Role, s.value) }) {
			return false
		}
	}

	return true
}

// finds reports whether the framework is known to take column, given for a
// parameter of role, as a single column of m, or as another table's.
func finds(m *schema.Model, role calls.Role, column string) bool {
	if m.HasEmbed(column) {
		return false
	}
	if role == calls.WriteColumn {
		return m.HasColumn(written(column))
	}
	name, read := m.ReadColumn(column)

	return read && m.HasColumn(name) || !read && m.Table() != ""
}

// written is the column that an update looks for, given name, which may have a
// JSON path after it.
func written(name string) string {
	column, _, _ := strings.Cut(name, "->")

	return column
}

// Login gives the words that FindForLogin of an auth.ModelUsers of user panics with when
// its Username is the constant that column holds, or none.
func Login(pass *analysis.Pass, reader *schema.Reader, column ast.Expr, user types.Type) (words []string) {
	quiet := *pass
	quiet.Report = func(d analysis.Diagnostic) { words = append(words, d.Message) }
	ch := &checker{pass: &quiet, reader: reader, cat: Columns, call: calls.Login(column, user)}
	ch.run()

	return words
}

type checker struct {
	pass   *analysis.Pass
	reader *schema.Reader
	cat    Category
	call   calls.Call
}

// readsModel are the functions that read T's schema before anything else,
// beyond those with a Spec.
var readsModel = map[string]bool{
	"Query": true, "Find": true, "FindMany": true, "Create": true,
	"CreateMany": true, "InsertMany": true, "Save": true, "Delete": true,
	"Destroy": true, "Fresh": true, "Refresh": true, "Replicate": true,
	"FromRoute": true,
}

// queries are the functions that start with Query[T](), which can't read a
// T that holds a join row.
var queries = map[string]bool{
	"Query": true, "Find": true, "FindMany": true, "FromRoute": true,
	"FromRouteBy": true, "FirstOrCreate": true, "UpdateOrCreate": true,
}

// writes are the functions that take a model to write, which can't hold a
// join row, with the operation the framework's message names.
var writes = map[string]string{
	"Create": "Create", "CreateMany": "CreateMany", "Delete": "Delete",
	"Destroy": "Destroy", "Fresh": "Fresh", "InsertMany": "InsertMany",
	"Refresh": "Refresh", "Relate": "Relate", "Replicate": "Replicate",
	"Save": "Save", "Update": "Update", "Upsert": "Upsert",
	"Associate": "Associate", "Associated": "Associated",
	"CreateRelated": "CreateRelated", "CreateManyRelated": "CreateManyRelated",
	// Increment and Decrement call Update.
	"Increment": "Update", "Decrement": "Update",
}

// run reports the call's mistakes, and reports whether the framework is
// known to return from the call without a panic.
func (ch *checker) run() bool {
	c := ch.call
	if len(c.Refused) > 0 {
		ch.refused()
		return false
	}
	if !c.Method && c.Name == "FindMorph" {
		ch.findMorph()
		return false
	}
	if !calls.Usable(c.Model) {
		return false
	}
	m := ch.reader.Read(c.Model)
	if m == nil {
		return false
	}
	if !c.Method && (c.Spec != nil || readsModel[c.Name]) && ch.modelProblem(m) {
		return false
	}
	if c.Name == "FromRoute" {
		ch.routeParameters(m)
		return false
	}
	// A factory makes its call at Create after model.Create[T], and
	// FindForLogin its Where after model.Query[T], which panics first on a
	// T that holds a join row.
	if !m.Usable() || c.Spec == nil || (c.AtCreate || c.Name == "FindForLogin") && m.JoinRow {
		return false
	}
	if !ch.before(m) {
		return false
	}

	// first is the relationship of the call's first relation argument, and
	// passed reports whether the framework's checks of it are known to
	// pass, so that the checks after them are reached.
	var first *schema.Relation
	var firstOwner *schema.Model
	firstKnown, passed := false, false
	for _, arg := range c.Spec.Args {
		if arg.Role != calls.RelationName && arg.Role != calls.RelationPath {
			continue
		}
		for _, s := range ch.strings(arg) {
			r, owner, known := ch.relation(m, s, arg.Role == calls.RelationPath)
			if r == nil {
				continue
			}
			ok := ch.checks(m, r, s, known)
			if first == nil {
				first, firstOwner, firstKnown, passed = r, owner, known, ok
			}
		}
	}

	if c.Method && c.Name == "Ignore" {
		ch.ignore(m)
		return false
	}

	if !c.Method && (c.Name == "Unique" || c.Name == "Exists") {
		// The framework takes at most one column, and counts them before
		// it checks one.
		if c.Expr.Ellipsis.IsValid() {
			return false
		}
		if n := len(c.Expr.Args); n > 1 {
			if ch.cat&Columns != 0 {
				ch.report(c.Expr.Fun, "%s[%s] accepts at most one column name, got %d", c.Name, m.Name, n)
			}
			return false
		}
	}

	for _, arg := range c.Spec.Args {
		switch arg.Role {
		case calls.RelationName, calls.RelationPath:
		case calls.CountOperator:
			// The framework checks the operator once the relationship path
			// passes, and a final morph_to relationship after it.
			if !passed || ch.cat&Relations == 0 {
				continue
			}
			for _, s := range ch.strings(arg) {
				switch {
				case !countOperators[s.value]:
					ch.report(s.expr, "a count compares with =, <>, <, <=, >, or >=, not %q", s.value)
				case first.Kind == schema.MorphTo:
					ch.report(c.Expr, "%s's %s is a morph_to relationship, which refers to one model, so it has no count: filter with Has instead", firstOwner.Name, first.Name)
				}
			}
		case calls.RelatedColumn, calls.AggregateColumn:
			if first == nil || !firstKnown || first.Kind == schema.MorphTo {
				continue
			}
			// firstKnown says relation read this model, and it was usable.
			related := ch.reader.Read(first.Related)
			role := calls.WhereColumn
			if arg.Role == calls.AggregateColumn {
				role = calls.Column
			}
			for _, s := range ch.strings(arg) {
				// Without the aggregate's field, a function that needs one
				// panics before it reads the column.
				if arg.Role == calls.AggregateColumn && c.Spec.Aggregate != "" && !first.Has(c.Spec.Aggregate, s.value) {
					continue
				}
				if arg.Role == calls.AggregateColumn && c.Spec.Aggregate == "" && ch.unordered(related, s) {
					continue
				}
				ch.column(related, role, s)
			}
		default:
			if arg.Shape == calls.Keys {
				if ch.keys(m, arg) {
					// The framework panics on these values, so it doesn't
					// reach the arguments after them.
					return false
				}
				continue
			}
			for _, s := range ch.strings(arg) {
				ch.column(m, arg.Role, s)
			}
		}
	}

	switch {
	case c.Name == "Relate":
		// Relate returns once its checks pass, unless reading the keys
		// panics.
		return passed && ch.relates(m, first)
	case strings.HasPrefix(c.Name, "factory."):
		// hooks.FactoryRelation returns the relationship once its checks
		// pass.
		return passed
	}

	return false
}

// before runs the checks that the framework makes before it finds the
// call's relationship by name, and reports whether they are known to pass
// and a name is given, so that the framework goes on to find it.
func (ch *checker) before(m *schema.Model) bool {
	c := ch.call
	if c.Spec.Parent && !ch.parentArg(m) {
		return false
	}
	if c.Name == "Related" && !c.Method {
		// Related reads R's schema first, and panics on its problem or the
		// first mistake in its tags.
		if !calls.Usable(c.Related) {
			return false
		}
		if r := ch.reader.Read(c.Related); r == nil || !r.Usable() {
			return false
		}
	}
	for _, arg := range c.Spec.Args {
		if arg.Shape != calls.Last {
			continue
		}
		if c.Expr.Ellipsis.IsValid() {
			// The number of strings is known only at run time.
			return false
		}
		n := max(len(c.Expr.Args)-arg.Index, 0)
		switch {
		case n > 1 && arg.Role == calls.RelationName:
			ch.reportRelations(c.Expr.Fun, "pass at most one relationship name to %s", c.Spec.Caller)
			return false
		case n > 1:
			if ch.cat&Columns != 0 {
				ch.report(c.Expr.Fun, "%s accepts at most one column, got %d; chain calls to break ties", c.Spec.Caller, n)
			}
			return false
		case n == 0 && arg.Role == calls.RelationName:
			// The framework picks the relationship that fits the types,
			// which isn't mirrored.
			ch.inferred(m)
			return false
		}
	}
	if c.Spec.Infers != "" && !slices.ContainsFunc(c.Spec.Args, func(a calls.Arg) bool { return a.Role == calls.RelationName }) {
		ch.inferred(m)
		return false
	}

	return true
}

// inferred reports a call given no relationship name, which infers a
// join-table relationship, whose related values aren't models, so that the
// framework can't infer one (model/relation.go's joinRelation).
func (ch *checker) inferred(m *schema.Model) {
	c := ch.call
	if c.Spec.Infers == "" || !calls.Usable(c.Key) {
		return
	}
	t := c.Key
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	if isStruct(t) {
		return
	}
	ch.fixRelations(c.Expr.Fun, ch.site(m).Nameless(t), "pass a relationship name to %s when using keys of type %s", c.Spec.Infers, t)
}

// routeParameters reports a FromRoute given more than one route
// parameter, which it counts once Query[T] has read T.
func (ch *checker) routeParameters(m *schema.Model) {
	c := ch.call
	if ch.cat&Columns == 0 || !m.Usable() || m.JoinRow || c.Expr.Ellipsis.IsValid() || len(c.Expr.Args) <= 2 {
		return
	}
	ch.report(c.Expr.Fun, "model.FromRoute accepts at most one route parameter; pass the name that identifies the model")
}

// checks runs the checks of the relationship r that s names, once the
// framework finds it, in the framework's order. It reports whether they
// are all known to pass.
func (ch *checker) checks(m *schema.Model, r *schema.Relation, s str, known bool) bool {
	c := ch.call
	if !ch.kind(m, r, s.value) {
		return false
	}
	if c.Spec.Aggregate != "" && !ch.aggregate(m, r, s.value) {
		return false
	}
	// hooks.FactoryRelation reads no schema but M's, so its checks don't
	// need the relationship's model.
	if !known && !strings.HasPrefix(c.Name, "factory.") {
		return false
	}

	return ch.related(m, r, s) && ch.parent(m, r, s.value)
}

// modelProblem reports T, and for a query or a write a T that holds a join
// row, when the framework can't read it as a model. It reports whether it
// found one, in every category, so that the call's checks stop at it.
func (ch *checker) modelProblem(m *schema.Model) bool {
	c := ch.call
	var problem, change string
	switch {
	case m.Problem != "":
		problem, change = m.Problem, fix.Hook(ch.pass, m)
	case !m.Usable():
		// The framework panics reading the schema, on a tag that modeltag
		// reports where it is declared, or in a way that isn't mirrored.
		return true
	case !m.JoinRow:
		return false
	case c.Name == "Unique" || c.Name == "Exists":
		problem = fmt.Sprintf("%s[%s] requires a model type, not a join-row wrapper", c.Name, schema.TypeString(m.Type))
		change = fix.WithoutJoinRow(m)
	case queries[c.Name]:
		problem = fmt.Sprintf("%s holds a %s with its join row, so it's read through the relationship that joins them, with model.Related[%[1]s] or With", schema.TypeString(m.Type), m.Name)
	case writes[c.Name] != "":
		problem = fmt.Sprintf("%s takes a model, but %s holds a %s with its join row: pass the %[3]s it embeds, such as &x.%[3]s", writes[c.Name], schema.TypeString(m.Type), m.Name)
	default:
		return false
	}
	if ch.cat&Columns != 0 {
		ch.reportFix(c.Expr.Fun, change, "%s", problem)
	}

	return true
}

// A str is a constant string that a call passes.
type str struct {
	value string
	expr  ast.Expr
}

// strings returns the constant strings that the call passes for arg.
// Strings that aren't constants are left out, since they could be anything.
func (ch *checker) strings(arg calls.Arg) []str {
	if arg.Index >= len(ch.call.Expr.Args) && arg.Shape == calls.Last && ch.call.Spec.Default != "" && !ch.call.Expr.Ellipsis.IsValid() {
		// The framework names its default column, which the call
		// doesn't spell, so the report goes on the call.
		return []str{{ch.call.Spec.Default, ch.call.Expr}}
	}
	var out []str
	for _, e := range ch.exprs(arg) {
		tv, ok := ch.pass.TypesInfo.Types[e]
		if ok && tv.Value != nil && tv.Value.Kind() == constant.String {
			out = append(out, str{constant.StringVal(tv.Value), e})
		}
	}

	return out
}

// exprs returns the expressions that the call writes out for arg.
func (ch *checker) exprs(arg calls.Arg) []ast.Expr {
	args := ch.call.Expr.Args
	if arg.Index >= len(args) {
		return nil
	}
	switch arg.Shape {
	case calls.One:
		return args[arg.Index : arg.Index+1]
	case calls.Variadic, calls.Last:
		if !ch.call.Expr.Ellipsis.IsValid() {
			return args[arg.Index:]
		}
	case calls.List:
		if lit, ok := ast.Unparen(args[arg.Index]).(*ast.CompositeLit); ok {
			return lit.Elts
		}
	case calls.FullText:
		if lit, ok := ast.Unparen(fullTextColumns(args[arg.Index])).(*ast.CompositeLit); ok {
			return lit.Elts
		}
	case calls.Keys:
		if lit, ok := ast.Unparen(args[arg.Index]).(*ast.CompositeLit); ok {
			var keys []ast.Expr
			for _, elt := range lit.Elts {
				// Each element of a map literal has a key.
				keys = append(keys, elt.(*ast.KeyValueExpr).Key)
			}
			return keys
		}
	}

	return nil
}

// fullTextColumns returns the Columns of a db.FullText literal, or nil.
func fullTextColumns(e ast.Expr) ast.Expr {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || len(lit.Elts) == 0 {
		return nil
	}
	if _, keyed := lit.Elts[0].(*ast.KeyValueExpr); !keyed {
		// Columns is the struct's first field.
		return lit.Elts[0]
	}
	for _, elt := range lit.Elts {
		if key, ok := elt.(*ast.KeyValueExpr).Key.(*ast.Ident); ok && key.Name == "Columns" {
			return elt.(*ast.KeyValueExpr).Value
		}
	}

	return nil
}

// relation finds the relationship that s names, or the last one of the
// path it names, with the model it is looked up in. It returns nil when the
// framework would panic, which it reports, or when a model along the path
// can't be read. known reports whether the relationship's own model can be
// read too.
func (ch *checker) relation(m *schema.Model, s str, dotted bool) (r *schema.Relation, owner *schema.Model, known bool) {
	segments := []string{s.value}
	if dotted {
		segments = strings.Split(s.value, ".")
	}
	cur := m
	// segments is never empty, and the walk returns at its last one.
	for i := 0; ; i++ {
		segment, last := segments[i], i == len(segments)-1
		r = cur.Relation(segment)
		if r == nil {
			if ch.cat&Relations != 0 {
				rename := func(near string) string {
					fixed := append([]string{}, segments...)
					fixed[i] = near
					return strings.Join(fixed, ".")
				}
				ch.reportName(s, segment, fixable(cur, last), rename, "%s has no relationship %q: %s", cur.Name, segment, listRelations(cur))
			}
			return nil, nil, false
		}
		if r.Kind == schema.MorphTo {
			if !last {
				if ch.cat&Relations != 0 {
					ch.reportFix(s.expr, ch.site(m).PastMorph(segment), "%s's %s is a morph_to relationship, so %q can't load past it: load each model's relationships with WithWhere(%q, func(q *model.Builder[M]) *model.Builder[M] { return q.With(...) })", cur.Name, segment, s.value, strings.Join(segments[:i+1], "."))
				}
				return nil, nil, false
			}
			return r, cur, true
		}
		next := ch.reader.Read(r.Related)
		if next == nil || !next.Usable() {
			if last {
				return r, cur, false
			}
			return nil, nil, false
		}
		if last {
			return r, cur, true
		}
		cur = next
	}
}

// fixable returns the names of m's relationships that a fix may put in a
// path's segment. Before the last segment, a morph_to relationship can't
// be one, since the framework panics on a path that goes past it.
func fixable(m *schema.Model, last bool) []string {
	var names []string
	for _, r := range m.Relations {
		// A name is judged by the relationship it finds, which isn't r
		// when two relationships share a name.
		if found := m.Relation(r.Name); (last || found.Kind != schema.MorphTo) && !slices.Contains(names, r.Name) {
			names = append(names, r.Name)
		}
	}

	return names
}

// kind reports a relationship whose kind the call can't take, and reports
// whether the kind is one it takes.
func (ch *checker) kind(m *schema.Model, r *schema.Relation, name string) bool {
	c := ch.call
	var problem, change string
	switch c.Spec.Want {
	case calls.NotMorphTo:
		if r.Kind != schema.MorphTo {
			return true
		}
		switch {
		case c.Spec.Aggregate != "":
			problem = fmt.Sprintf("%s's %s is a morph_to relationship, which refers to one model, so it has no %s: filter with Has instead", m.Name, name, c.Spec.Aggregate)
		case c.Name == "Related":
			problem = fmt.Sprintf("%s's %s is a morph_to relationship, which Related can't query: load it with model.Load, or read it with model.FindMorph", m.Name, name)
		default:
			// Only OrderByCount, OrderBySum, and the like get here.
			problem = fmt.Sprintf("%s's %s is a morph_to relationship, which refers to one model, so it has no %s to order by", m.Name, name, ordering(c.Name))
		}
	case calls.JoinTable:
		if r.Kind.Joined() {
			return true
		}
		problem = fmt.Sprintf("%s writes a join table, but %s's %s is a %s relationship, not belongs_to_many, morph_to_many, or morphed_by_many", c.Name, m.Name, name, r.Kind)
		change = ch.site(m).Joinless(r)
	case calls.Parent:
		if r.Kind == schema.BelongsTo || r.Kind == schema.MorphTo {
			return true
		}
		if c.Method {
			problem = fmt.Sprintf("%s keeps models by a belongs_to or morph_to relationship, but %s's %s is %s: query the related models with model.Related", c.Name, m.Name, name, r.Kind)
		} else {
			problem = fmt.Sprintf("%s reads a foreign key of the %s, but %s's %s is a %s relationship, not belongs_to or morph_to", c.Name, m.Name, m.Name, name, r.Kind)
			change = ch.notParent(m, r)
		}
	case calls.Child:
		switch {
		case r.Kind == schema.MorphTo && c.Name != "Relate":
			problem = fmt.Sprintf("%s creates a model whose row refers to the %s, but %s's %s is the %s's own type and key columns: create the parent with model.Create, then set it with model.Associate", c.Name, m.Name, m.Name, name, m.Name)
		case r.Kind == schema.BelongsTo && c.Name != "Relate":
			related := ch.reader.Read(r.Related)
			if related == nil || !related.Usable() || !calls.Usable(c.Related) || ch.wrongModel(r) {
				// The framework reads the related model and checks R
				// first, and may panic on either.
				return true
			}
			problem = fmt.Sprintf("%s creates a model whose row refers to the %s, but %s's %s is the %s's foreign key: create the %s with model.Create, then set the key", c.Name, m.Name, m.Name, name, m.Name, related.Name)
		case r.Kind == schema.BelongsTo || r.Kind == schema.MorphTo:
			problem = fmt.Sprintf("Relate sets a foreign key that refers to the %s, but %s's %s is the %s's own foreign key: use Associate", m.Name, m.Name, name, m.Name)
			change = ch.site(m).OwnKey(r)
		case r.Kind.Through():
			// A through relationship only reads, which the framework
			// checks before R, naming the model it goes through. The
			// reader keeps a through relationship only with two hops.
			hops := r.Through()
			hop := m.Relation(hops[0])
			if hop == nil {
				return false
			}
			intermediate := ch.reader.Read(hop.Related)
			if intermediate == nil || !intermediate.Usable() {
				return false
			}
			problem = fmt.Sprintf("%s writes through %s's %s, but a through relationship only reads: write through %s's %s relationship instead", c.Name, m.Name, name, intermediate.Name, hops[1])
		default:
			return true
		}
	default:
		if r.Kind != schema.MorphTo || !hasRole(c.Spec, calls.RelatedColumn) {
			return true
		}
		problem = fmt.Sprintf("%s's %s is a morph_to relationship, which can point to different tables: filter it with HasWhere[Model](%q, ...)", m.Name, r.Name, name)
	}
	if ch.cat&Relations != 0 {
		ch.reportFix(ch.call.Expr, change, "%s", problem)
	}

	return false
}

// notParent returns the hint for a parent that a factory's For, or Associate,
// is given for r, which isn't belongs_to or morph_to.
func (ch *checker) notParent(m *schema.Model, r *schema.Relation) string {
	c := ch.call
	at := 0
	switch {
	case c.Spec.Parent:
		at = c.Spec.ParentIndex()
	case c.Name != "factory.For":
		return ""
	}
	given := ch.pass.TypesInfo.TypeOf(c.Expr.Args[at])
	if p, ok := given.Underlying().(*types.Pointer); ok {
		given = p.Elem()
	}
	if c.Name == "factory.For" {
		// Any other parent than the model is its factory.
		return ch.site(m).NotParent(r, c.Related, !types.Identical(given, c.Related))
	}

	return ch.site(m).NotParent(r, given, false)
}

// aggregate reports a relationship without the field that the call's
// aggregate fills, and reports whether it has one.
func (ch *checker) aggregate(m *schema.Model, r *schema.Relation, name string) bool {
	fn := ch.call.Spec.Aggregate
	column := ""
	for _, arg := range ch.call.Spec.Args {
		if arg.Role != calls.AggregateColumn {
			continue
		}
		ss := ch.strings(arg)
		if len(ss) == 0 {
			return false
		}
		column = ss[0].value
	}
	if r.Has(fn, column) {
		return true
	}
	if ch.cat&Relations == 0 {
		return false
	}
	if fn == "count" {
		ch.report(ch.call.Expr, "%s's %s has no count field: add %sCount *int `json:\"%s_count,omitzero\" model:\"count\"`", m.Name, name, r.Field.Name(), name)
		return false
	}
	tag := fn + "=" + name
	if column != "" {
		tag += "." + column
	}
	ch.report(ch.call.Expr, "%s has no field for the %s of its %s: add a field tagged model:%q", m.Name, fn, name, tag)

	return false
}

// wrongModel reports whether R isn't the model of r, for a function that
// checks ExactModel, called with a usable R.
func (ch *checker) wrongModel(r *schema.Relation) bool {
	model := ch.reader.ModelOf(r.Related)

	return model != nil && !types.Identical(ch.call.Related, model)
}

// relates reports whether the framework's Relate returns once its checks
// of r pass. For a join table it returns before it reads a key. Otherwise
// relater (model/write.go:211-222) reads r's keys with r.keys
// (model/relation.go:377-394), which first checks a morph_one or
// morph_many relationship's inverse (model/morph.go:114-122), and keyField
// panics on a key column that a model has no field for. It reads the
// local key first, and on a null one returns an error, which Has and
// HasWith drop (factory/factory.go:220, :222), before it reads the rest.
// The checks have read the related model and found it Usable.
func (ch *checker) relates(m *schema.Model, r *schema.Relation) bool {
	if r.Kind.Joined() {
		return true
	}
	related := ch.reader.Read(r.Related)
	morph := r.Option("name")
	if r.Kind == schema.MorphOne || r.Kind == schema.MorphMany {
		// The tag names the inverse.
		inverse := related.Relation(morph)
		if inverse == nil || inverse.Kind != schema.MorphTo {
			return false
		}
		// A morph_to relationship's Related is its interface.
		iface := inverse.Related.Underlying().(*types.Interface)
		if !types.Implements(types.NewPointer(m.Model), iface) {
			return false
		}
	}
	// The default local key is the key column, which a Usable model has.
	local := m.Key
	if key := r.Option("local_key"); key != "" {
		t, ok := m.ColumnType(key)
		if !ok {
			return false
		}
		local = t
	}
	// Factory's Has and HasWith pass a new(M), whose local key is the
	// zero value of its type.
	switch zeroKey(local) {
	case nullKey:
		return true
	case unknownKey:
		return false
	}
	if r.Kind == schema.HasOne || r.Kind == schema.HasMany {
		// The framework names the default after the model, with
		// db.ColumnName, which is str.Snake.
		return related.HasColumn(cmp.Or(r.Option("foreign_key"), lstr.Snake(m.Name)+"_id"))
	}

	return related.HasColumn(morph+"_id") && related.HasColumn(morph+"_type")
}

// A keyValue is what the framework's keyValue (model/relation.go:660-675)
// finds in a key that holds its type's zero value.
type keyValue int

const (
	// setKey is a value that isn't null.
	setKey keyValue = iota
	// nullKey is null: a nil pointer or interface.
	nullKey
	// unknownKey is what a driver.Valuer's Value returns, which the
	// analyzer doesn't run.
	unknownKey
)

// zeroKey returns what keyValue finds in the zero value of t.
func zeroKey(t types.Type) keyValue {
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Interface:
		return nullKey
	}
	// uuid.UUID's Value returns its string.
	if n, ok := types.Unalias(t).(*types.Named); ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "github.com/google/uuid" && n.Obj().Name() == "UUID" {
		return setKey
	}
	// keyValue calls Value on a value, so only the value's methods count.
	// Any method called Value is taken for driver.Valuer's.
	if types.NewMethodSet(t).Lookup(nil, "Value") != nil {
		return unknownKey
	}

	return setKey
}

// related reports an R that the relationship doesn't read. It reports
// whether R is known to pass.
func (ch *checker) related(m *schema.Model, r *schema.Relation, s str) bool {
	c := ch.call
	if c.Spec.Related == calls.NoRelated {
		return true
	}
	if !calls.Usable(c.Related) {
		return false
	}
	if c.Spec.Related == calls.ParentModel {
		// hooks.FactoryRelation's acceptsParent, which reads no schema.
		accepts := types.Identical(c.Related, r.Related)
		// A morph_to relationship holds an interface, or the model has
		// a Problem.
		if iface, ok := r.Related.Underlying().(*types.Interface); ok && r.Kind == schema.MorphTo {
			accepts = types.Implements(types.NewPointer(c.Related), iface)
		}
		if !accepts {
			ch.reportRelations(c.Expr, "%s's %s refers to a %s, but %s was given a %s", m.Name, s.value, r.Related, c.Name, c.Related)
		}
		return accepts
	}
	if c.Spec.Related == calls.ExactModel {
		if ch.wrongModel(r) {
			ch.fixRelations(c.Expr, ch.site(m).Children(r), "%s's %s are %s models, but %s was given a %s", m.Name, s.value, ch.reader.ModelOf(r.Related), c.Name, c.Related)
			return false
		}
		return ch.reader.ModelOf(r.Related) != nil
	}
	if r.Kind == schema.MorphTo {
		iface, _ := r.Related.Underlying().(*types.Interface)
		if _, isStruct := c.Related.Underlying().(*types.Struct); !isStruct || iface == nil || !types.Implements(types.NewPointer(c.Related), iface) {
			ch.reportRelations(c.Expr, "the %s relationship holds a %s, but %s was given a function of a *model.Builder[%s], and *%[4]s doesn't implement %[2]s", r.Name, r.Related, said(c.Name), c.Related)
			return false
		}
		return true
	}
	got := ch.reader.Read(c.Related)
	want := ch.reader.ModelOf(r.Related)
	// The framework reads R's schema first, and panics on its problem or
	// the first mistake in its tags.
	if got == nil || want == nil || !got.Usable() {
		return false
	}
	if !types.Identical(got.Model, want) {
		ch.fixRelations(c.Expr, ch.site(m).RelatedType(r), "%s's %s are %s models, but %s was given a function of a *model.Builder[%s]", m.Name, s.value, r.Related, said(c.Name), c.Related)
		return false
	}
	if got.JoinRow && !r.Kind.Joined() {
		ch.fixRelations(c.Expr, fix.WithoutJoinRow(got), "%s holds a join row, but %s's %s is a %s relationship, which has none", c.Related, m.Name, s.value, r.Kind)
		return false
	}

	return true
}

// refused reports the parents that a factory's For or Recycle panics on,
// in the words of the framework's modelValue (factory/factory.go:621-634).
func (ch *checker) refused() {
	for _, p := range ch.call.Refused {
		if p.ZeroID {
			ch.reportRelations(p.Expr, "%s takes a %s that exists, but its ID is zero: create it first", ch.call.Name, p.Type)
			continue
		}
		ch.reportRelations(p.Expr, "%s takes a model or a factory, but was given a %s", ch.call.Name, p.Type)
	}
}

// parentArg reports a parent argument that the framework rejects before it
// finds the relationship: for WhereBelongsTo, one that isn't a non-nil
// pointer to a struct, and for Associate, one that isn't a struct or a
// pointer to one. It reports whether the argument is known to pass. A
// pointer in a variable is taken to be non-nil, as the framework's checks
// after it need.
func (ch *checker) parentArg(m *schema.Model) bool {
	c := ch.call
	// The parent comes before the name, which may be variadic, so it is
	// there, unless the results of one call are all the arguments.
	at := c.Spec.ParentIndex()
	if at >= len(c.Expr.Args) {
		return false
	}
	arg := c.Expr.Args[at]
	t := ch.pass.TypesInfo.TypeOf(arg)
	null := isNil(ch.pass.TypesInfo, arg)
	if t == nil || !null && (types.IsInterface(t) || schema.HasTypeParam(t)) {
		return false
	}
	p, pointer := t.Underlying().(*types.Pointer)
	switch {
	case null:
	case c.Spec.Struct && (isStruct(t) || pointer && isStruct(p.Elem())):
		return true
	case !c.Spec.Struct && pointer && isStruct(p.Elem()):
		return true
	}
	if c.Spec.Struct {
		ch.reportRelations(arg, "%s takes a model or a non-nil pointer to a model, but was given %s", c.Name, t)
	} else {
		ch.reportRelations(arg, "%s takes a non-nil pointer to a parent model, but was given %s", c.Name, t)
	}

	return false
}

// parent reports a parent argument that the relationship doesn't refer to.
// It reports whether the argument is known to pass. As in parentArg,
// the parent is there, and kind has passed, so r is belongs_to or
// morph_to.
func (ch *checker) parent(m *schema.Model, r *schema.Relation, name string) bool {
	c := ch.call
	if !c.Spec.Parent {
		return true
	}
	// before has run parentArg, which passes only a struct or a pointer
	// to one.
	arg := c.Expr.Args[c.Spec.ParentIndex()]
	t := ch.pass.TypesInfo.TypeOf(arg)
	p, pointer := t.Underlying().(*types.Pointer)
	if c.Method {
		// parentArg has checked that t is a pointer to a struct.
		switch r.Kind {
		case schema.BelongsTo:
			if !types.Identical(p.Elem(), r.Related) {
				ch.reportRelations(arg, "%s's %s refers to a %s, not a %s", m.Name, name, r.Related, p.Elem())
				return false
			}
		case schema.MorphTo:
			if iface, ok := r.Related.Underlying().(*types.Interface); ok && !types.Implements(t, iface) {
				ch.reportRelations(arg, "%s's %s refers to a %s, which %s doesn't implement", m.Name, name, r.Related, t)
				return false
			}
		}
		return true
	}
	value := t
	if pointer {
		value = p.Elem()
	}
	if r.Kind == schema.MorphTo {
		iface, ok := r.Related.Underlying().(*types.Interface)
		if ok && (!isStruct(value) || !types.Implements(types.NewPointer(value), iface)) {
			ch.reportRelations(arg, "%s's %s holds a %s, but Associate was given a %s, which doesn't implement it", m.Name, r.Name, r.Related, t)
			return false
		}
		return ok
	}
	if model := ch.reader.ModelOf(r.Related); model != nil && !types.Identical(value, model) {
		ch.reportRelations(arg, "%s's %s is a %s, but Associate was given a %s", m.Name, name, model, t)
		return false
	}

	return true
}

// ignore reports a target of UniqueRule's Ignore that is a struct, or a
// pointer to one, other than T or T's key, as the framework checks it.
// Unique has already read T's schema, and panics on a join row. A method
// expression given the results of one call has no target to read.
func (ch *checker) ignore(m *schema.Model) {
	c := ch.call
	if ch.cat&Columns == 0 || m.JoinRow || len(c.Expr.Args) == 0 {
		return
	}
	arg := c.Expr.Args[0]
	t := ch.pass.TypesInfo.TypeOf(arg)
	if t == nil || types.IsInterface(t) || schema.HasTypeParam(t) {
		return
	}
	elem := t
	if p, ok := t.Underlying().(*types.Pointer); ok {
		elem = p.Elem()
	}
	if types.Identical(t, m.Type) || types.Identical(t, types.NewPointer(m.Type)) || !isStruct(elem) || types.Identical(elem, m.Key) {
		return
	}
	// The framework's format is "... or an ID, not %T" after an explicit
	// %[1]s, so its %T prints the type of the model's name: always string.
	ch.report(arg, "Unique[%s].Ignore takes a %[1]s, *%[1]s, or an ID, not string", m.Name)
}

// findMorph reports a type argument of FindMorph that isn't an interface,
// which it checks before anything else.
func (ch *checker) findMorph() {
	t := ch.call.Interface
	if ch.cat&Relations == 0 || !calls.Usable(t) || types.IsInterface(t) {
		return
	}
	ch.report(ch.call.Expr.Fun, "FindMorph's type argument is a morph_to relationship's interface, such as Commentable, but %s is a %s", t, schema.ReadKind(t))
}

// column reports a column that the framework would panic on for role.
func (ch *checker) column(m *schema.Model, role calls.Role, s str) {
	if ch.cat&Columns == 0 {
		return
	}
	v := s.value
	name := v
	switch role {
	case calls.WhereColumn, calls.Column:
		if role == calls.WhereColumn && m.HasEmbed(v) {
			if !ch.givenNil() {
				ch.embedCondition(m, s)
				return
			}
			// The framework checks the embed's name as a column, which it
			// isn't, so the check below reports it.
		}
		var read bool
		if name, read = m.ReadColumn(v); !read {
			return
		}
	case calls.WriteColumn:
		if m.HasEmbed(v) {
			if ch.call.Spec.Adds {
				ch.embedGiven(m, v, s.expr, "db.Expr")
			}
			return
		}
		name = written(v)
	case calls.CreateColumn:
		if m.HasEmbed(v) {
			return
		}
	default:
		// calls.Field: exactly one of T's columns. TestEveryRoleIsKnown
		// fails when a role is added, so that it gets a case above.
	}
	if m.HasColumn(name) {
		return
	}
	const format = "%s has no column %q: its columns are %s"
	columns := strings.Join(m.Columns, ", ")
	if s.expr == ast.Expr(ch.call.Expr) {
		ch.reportFix(s.expr, ch.site(m).Unnamed(name), format, m.Name, name, columns)
		return
	}
	var rename func(string) string
	if s.value == name {
		rename = func(near string) string { return near }
	}
	ch.reportName(s, name, m.Columns, rename, format, m.Name, name, columns)
}

// ordering is the aggregate that OrderBySum, or the like, orders by.
func ordering(name string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(name, "OrderBy"), "Desc"))
}

// unordered reports a column that OrderBySum, or the like, takes without a
// panic, and with which its query then fails each time it runs. An empty one
// is read as *, which db refuses (db/query.go:1213). One with a table before it
// gets into the name of the subquery that the framework joins
// (model/relation.go:1131), whose dot the database reads as one of its own. The
// name of the table is right, so the words are ours. It reports whether the
// framework gets past the column.
func (ch *checker) unordered(m *schema.Model, s str) bool {
	if s.value == "" {
		if ch.cat&Columns != 0 {
			ch.report(s.expr, "%s", hint.Add(ordering(ch.call.Name)+"(*) isn't an aggregate: only count takes *", fmt.Sprintf(`name one of %s's columns instead of ""`, m.Name)))
		}
		return true
	}
	name, read := m.ReadColumn(s.value)
	if !strings.Contains(s.value, ".") || strings.Contains(s.value, "->") || read && !m.HasColumn(name) {
		return false
	}
	if ch.cat&Columns != 0 {
		fix := ""
		if read {
			fix = fmt.Sprintf(": write %q", name)
		}
		ch.report(s.expr, "this query fails when it runs, since %q has a table before the column%s", s.value, fix)
	}

	return true
}

// givenNil reports whether the call passes a constant nil for its spec's
// NilValue. A nil pointer in a variable is nil to the framework too, but
// the analyzer can't tell.
func (ch *checker) givenNil() bool {
	c := ch.call
	return c.Spec.NilValue != 0 && c.Spec.NilValue < len(c.Expr.Args) && isNil(ch.pass.TypesInfo, c.Expr.Args[c.Spec.NilValue])
}

// said returns the name of the function whose check the framework's
// message names, which is another for the functions that call it.
func said(name string) string {
	switch name {
	case "OrHasWhere", "WithRequiredWhere":
		return "HasWhere"
	case "OrDoesntHaveWhere":
		return "DoesntHaveWhere"
	case "LoadWhere", "LoadManyWhere":
		return "WithWhere"
	}

	return name
}

// countOperators are the operators that compare a number of related
// models.
var countOperators = map[string]bool{"=": true, "<>": true, "!=": true, "<": true, "<=": true, ">": true, ">=": true}

// embedCondition reports a Where on the embedded struct that s names, as
// the framework's embed.equals checks it: an operator other than =, which
// can't compare several columns at once, and then a value that isn't of
// the embed's type.
func (ch *checker) embedCondition(m *schema.Model, s str) {
	c := ch.call
	operator, at := c.Spec.Compares, ast.Node(s.expr)
	switch {
	case c.Spec.Operator != 0:
		ss := ch.strings(calls.Arg{Index: c.Spec.Operator, Role: calls.Column, Shape: calls.One})
		if len(ss) == 0 {
			return
		}
		// A constant "" is an operator too, and not "=".
		operator, at = ss[0].value, ss[0].expr
	case operator == "":
		return
	}
	if operator == "=" {
		switch {
		case c.Spec.Gives != "":
			ch.embedGiven(m, s.value, s.expr, c.Spec.Gives, "the string is the login: set Username to a column that holds it")
		case c.Spec.Value != 0 && c.Spec.Value < len(c.Expr.Args):
			ch.embedValue(m, s.value, c.Expr.Args[c.Spec.Value])
		}
		return
	}
	first := m.EmbedFirst(s.value)
	if first == "" {
		// With no columns in the embed, the framework's message indexes
		// past their end and panics with a runtime error instead.
		return
	}
	ch.report(at, "%s's %s spans several columns, so a condition on it compares with =, not %s: compare one of its columns, such as %s", m.Name, s.value, operator, first)
}

// keys checks the keys of the db.Values literal that a call passes for
// arg. It reports whether the framework panics on one of its values, so
// that it doesn't reach the arguments after it.
func (ch *checker) keys(m *schema.Model, arg calls.Arg) bool {
	args := ch.call.Expr.Args
	if arg.Index >= len(args) {
		return false
	}
	lit, ok := ast.Unparen(args[arg.Index]).(*ast.CompositeLit)
	if !ok {
		return false
	}
	type entry struct {
		key   str
		value ast.Expr
	}
	var entries []entry
	for _, e := range lit.Elts {
		// Each element of a map literal has a key.
		kv := e.(*ast.KeyValueExpr)
		tv, ok := ch.pass.TypesInfo.Types[kv.Key]
		if ok && tv.Value != nil && tv.Value.Kind() == constant.String {
			entries = append(entries, entry{str{constant.StringVal(tv.Value), kv.Key}, kv.Value})
		}
	}
	if arg.Role == calls.WhereColumn {
		// FirstOrCreate compares its attributes one by one, in the order
		// of their columns, and an embedded struct's value as it gets to
		// it.
		slices.SortStableFunc(entries, func(a, b entry) int { return strings.Compare(a.key.value, b.key.value) })
		for _, e := range entries {
			if ch.embedValue(m, e.key.value, e.value) {
				return true
			}
			ch.column(m, arg.Role, e.key)
		}
		return false
	}
	// A write reads every embedded struct's value before it checks a
	// column.
	panics := false
	for _, e := range entries {
		if ch.embedValue(m, e.key.value, e.value) {
			panics = true
		}
	}
	if panics {
		return true
	}
	for _, e := range entries {
		ch.column(m, arg.Role, e.key)
	}

	return false
}

// embedValue reports a value for the embedded struct called column that
// isn't of its type, as the framework's embed.columns panics on. It reports
// whether the value is known not to be.
func (ch *checker) embedValue(m *schema.Model, column string, value ast.Expr) bool {
	if !m.HasEmbed(column) {
		return false
	}
	// embedType walks the fields that the reader found the embed in, and
	// the type checker records every expression's type.
	typ := embedType(m.Type, column, map[types.Type]bool{})
	tv := ch.pass.TypesInfo.Types[value]
	given := "<nil>"
	if !tv.IsNil() {
		t := types.Default(tv.Type)
		// A value of an interface type could hold the embed's type, and
		// an optional value is unwrapped first.
		if t == nil || types.IsInterface(t) || schema.HasTypeParam(t) || isOptional(t) || types.Identical(t, typ) {
			return false
		}
		if p, ok := t.Underlying().(*types.Pointer); ok && types.Identical(p.Elem(), typ) {
			return false
		}
		spelled, ok := plainTypeString(t)
		if !ok {
			return true
		}
		given = spelled
	}
	ch.embedGiven(m, column, value, given)

	return true
}

// embedGiven reports at at that the embedded struct called column was
// given a value whose type reflect spells given, unless reflect's spelling
// of the embed's own type isn't known. The hints follow the framework's words.
func (ch *checker) embedGiven(m *schema.Model, column string, at ast.Node, given string, hints ...string) {
	want, ok := plainTypeString(embedType(m.Type, column, map[types.Type]bool{}))
	if ok && ch.cat&Columns != 0 {
		ch.report(at, hint.Add("%s's %s is a %s, which spans the columns %s_*, but it was given a %s", hints...), m.Name, column, want, column, given)
	}
}

// embedType returns the type of t's db:",embed" field called column, as
// the framework's embedsOf finds it: the first among t's fields and those
// of the structs it embeds, or nil.
func embedType(t types.Type, column string, seen map[types.Type]bool) types.Type {
	st, ok := t.Underlying().(*types.Struct)
	if !ok || seen[t] {
		return nil
	}
	seen[t] = true
	for i := range st.NumFields() {
		f := st.Field(i)
		tag, options, _ := strings.Cut(reflect.StructTag(st.Tag(i)).Get("db"), ",")
		switch {
		case slices.Contains(strings.Split(options, ","), "embed"):
			if cmp.Or(tag, lstr.Snake(f.Name())) == column {
				return f.Type()
			}
		case f.Embedded() && tag == "":
			inner := f.Type()
			if p, ok := inner.Underlying().(*types.Pointer); ok {
				inner = p.Elem()
			}
			if isStruct(inner) && !isTime(inner) {
				if typ := embedType(inner, column, seen); typ != nil {
					return typ
				}
			}
		}
	}

	return nil
}

// isOptional reports whether t has the framework's OptionalValue method,
// as validation.Sometimes does, whose value a write unwraps or drops.
func isOptional(t types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "OptionalValue")
	_, ok := obj.(*types.Func)

	return ok
}

// plainTypeString writes t as reflect's String does, for the types whose
// spelling it knows to match: a basic type by its kind, as in uint8 for
// byte, and a named type that isn't generic, or a pointer to one.
func plainTypeString(t types.Type) (string, bool) {
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		if t.Kind() == types.UnsafePointer || t.Info()&types.IsUntyped != 0 {
			return "", false
		}
		return types.Typ[t.Kind()].Name(), true
	case *types.Named:
		if t.TypeArgs().Len() > 0 {
			return "", false
		}
		return schema.TypeString(t), schema.TypeSpellable(t)
	case *types.Pointer:
		if s, ok := plainTypeString(t.Elem()); ok {
			return "*" + s, true
		}
	}

	return "", false
}

func isTime(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "time" && n.Obj().Name() == "Time"
}

// hasRole reports whether spec has an argument of role.
func hasRole(spec *calls.Spec, role calls.Role) bool {
	return slices.ContainsFunc(spec.Args, func(a calls.Arg) bool { return a.Role == role })
}

// reportRelations reports at at, in the Relations category.
func (ch *checker) reportRelations(at ast.Node, format string, args ...any) {
	ch.fixRelations(at, "", format, args...)
}

// fixRelations is reportFix in the Relations category.
func (ch *checker) fixRelations(at ast.Node, change, format string, args ...any) {
	if ch.cat&Relations != 0 {
		ch.reportFix(at, change, format, args...)
	}
}

// site is the call for the package fix, with m as its model.
func (ch *checker) site(m *schema.Model) fix.Site {
	return fix.Site{Reader: ch.reader, Call: ch.call, Model: m}
}

func listRelations(m *schema.Model) string {
	if len(m.Relations) == 0 {
		return "it has none, so tag a field such as model:\"has_many\""
	}

	return "its relationships are " + strings.Join(m.RelationNames(), ", ")
}

// report reports at at. It writes a type among args as the framework's %s
// and %T of a reflect type do, and reports nothing when that isn't known.
func (ch *checker) report(at ast.Node, format string, args ...any) {
	ch.reportFix(at, "", format, args...)
}

// reportFix is report with a hint of what to change after the framework's
// words, or with none for "".
func (ch *checker) reportFix(at ast.Node, change, format string, args ...any) {
	if words := hint.Add(schema.TypeWords(format, args...), change); words != "" {
		ch.pass.Report(analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words})
	}
}

// reportName reports a name that isn't one of names. When one of names is
// close to it, the message suggests it, and when s is a string literal and
// rename is set, a fix replaces the literal with what rename makes of it.
func (ch *checker) reportName(s str, name string, names []string, rename func(near string) string, format string, args ...any) {
	d := analysis.Diagnostic{Pos: s.expr.Pos(), End: s.expr.End(), Message: fmt.Sprintf(format, args...)}
	if near := suggest.Nearest(name, names); near != "" {
		d.Message = hint.Add(d.Message, suggest.Hint(near))
		if lit, ok := ast.Unparen(s.expr).(*ast.BasicLit); ok && rename != nil {
			replaced := rename(near)
			d.SuggestedFixes = []analysis.SuggestedFix{{
				Message:   fmt.Sprintf("Replace %q with %q", s.value, replaced),
				TextEdits: []analysis.TextEdit{{Pos: lit.Pos(), End: lit.End(), NewText: []byte(fmt.Sprintf("%q", replaced))}},
			}}
		}
	}
	ch.pass.Report(d)
}

func isNil(info *types.Info, e ast.Expr) bool {
	return info.Types[e].IsNil()
}

func isStruct(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)
	return ok
}
