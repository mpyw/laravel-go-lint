// Package check reports the names that calls into go.laravel.com/model
// pass and the framework would panic on.
package check

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/calls"
	"github.com/mpyw/laravel-go-lint/internal/schema"
	"github.com/mpyw/laravel-go-lint/internal/tables"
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
		c, ok := calls.Of(pass.TypesInfo, cur.Node().(*ast.CallExpr))
		if !ok {
			continue
		}
		ch := &checker{pass: pass, reader: reader, cat: cat, call: c}
		ch.run()
	}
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

// writes are the functions that take a model to write, which can't hold a
// join row, with the operation the framework's message names.
var writes = map[string]bool{
	"Create": true, "CreateMany": true, "Delete": true, "Destroy": true,
	"Fresh": true, "InsertMany": true, "Refresh": true, "Relate": true,
	"Replicate": true, "Save": true, "Update": true, "Upsert": true,
	"Associate": true, "Associated": true,
}

func (ch *checker) run() {
	c := ch.call
	if !calls.Usable(c.Model) {
		return
	}
	m := ch.reader.Read(c.Model)
	if m == nil {
		return
	}
	if !c.Method && (c.Spec != nil || readsModel[c.Name]) && ch.modelProblem(m) {
		return
	}
	if !m.Usable() || c.Spec == nil {
		return
	}

	var first *schema.Relation
	firstKnown := false
	for _, arg := range c.Spec.Args {
		if arg.Role != calls.RelationName && arg.Role != calls.RelationPath {
			continue
		}
		for _, s := range ch.strings(arg) {
			r, known := ch.relation(m, s, arg.Role == calls.RelationPath)
			if r == nil {
				continue
			}
			if first == nil {
				first, firstKnown = r, known
			}
			if !ch.kind(m, r, s.value) {
				continue
			}
			if c.Spec.Aggregate != "" && !ch.aggregate(m, r, s.value) {
				continue
			}
			if known {
				ch.related(m, r, s)
				ch.parent(m, r, s.value)
			}
		}
	}

	for _, arg := range c.Spec.Args {
		switch arg.Role {
		case calls.RelationName, calls.RelationPath:
		case calls.CountOperator:
			for _, s := range ch.strings(arg) {
				if !countOperators[s.value] && ch.cat&Relations != 0 {
					ch.report(s.expr, "a count compares with =, <>, <, <=, >, or >=, not %q", s.value)
				}
			}
		case calls.RelatedColumn, calls.AggregateColumn:
			if first == nil || !firstKnown || first.Kind == schema.MorphTo {
				continue
			}
			related := ch.reader.Read(first.Related)
			if related == nil || !related.Usable() {
				continue
			}
			role := calls.WhereColumn
			if arg.Role == calls.AggregateColumn {
				role = calls.Column
			}
			for _, s := range ch.strings(arg) {
				// Without the aggregate's field, the framework panics
				// before it reads the column.
				if arg.Role == calls.AggregateColumn && !first.Has(c.Spec.Aggregate, s.value) {
					continue
				}
				ch.column(related, role, s)
			}
		default:
			for _, s := range ch.strings(arg) {
				ch.column(m, arg.Role, s)
			}
		}
	}
}

// modelProblem reports T, and for a write a T that holds a join row, when
// the framework can't read it as a model. It reports whether it found one.
func (ch *checker) modelProblem(m *schema.Model) bool {
	if ch.cat&Columns == 0 {
		return m.Problem != ""
	}
	c := ch.call
	switch {
	case m.Problem != "":
		ch.report(c.Expr.Fun, "%s", m.Problem)
	case m.JoinRow && (c.Name == "Unique" || c.Name == "Exists"):
		ch.report(c.Expr.Fun, "%s[%s] requires a model type, not a join-row wrapper", c.Name, typeString(m.Type))
	case m.JoinRow && c.Name == "Query":
		ch.report(c.Expr.Fun, "%s holds a %s with its join row, so it's read through the relationship that joins them, with model.Related[%[1]s] or With", typeString(m.Type), m.Name)
	case m.JoinRow && writes[c.Name]:
		ch.report(c.Expr.Fun, "%s takes a model, but %s holds a %s with its join row: pass the %[3]s it embeds, such as &x.%[3]s", c.Name, typeString(m.Type), m.Name)
	default:
		return false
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
	args := ch.call.Expr.Args
	if arg.Index >= len(args) {
		return nil
	}
	var exprs []ast.Expr
	switch arg.Shape {
	case calls.One:
		exprs = args[arg.Index : arg.Index+1]
	case calls.Variadic:
		if ch.call.Expr.Ellipsis.IsValid() {
			return nil
		}
		exprs = args[arg.Index:]
	case calls.List:
		if lit, ok := ast.Unparen(args[arg.Index]).(*ast.CompositeLit); ok {
			exprs = lit.Elts
		}
	case calls.Keys:
		if lit, ok := ast.Unparen(args[arg.Index]).(*ast.CompositeLit); ok {
			for _, e := range lit.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					exprs = append(exprs, kv.Key)
				}
			}
		}
	}
	var out []str
	for _, e := range exprs {
		tv, ok := ch.pass.TypesInfo.Types[e]
		if ok && tv.Value != nil && tv.Value.Kind() == constant.String {
			out = append(out, str{constant.StringVal(tv.Value), e})
		}
	}

	return out
}

// relation finds the relationship that s names, or the last one of the
// path it names. It returns nil when the framework would panic, which it
// reports, or when a model along the path can't be read. known reports
// whether the relationship's own model can be read too.
func (ch *checker) relation(m *schema.Model, s str, dotted bool) (r *schema.Relation, known bool) {
	segments := []string{s.value}
	if dotted {
		segments = strings.Split(s.value, ".")
	}
	cur := m
	for i, segment := range segments {
		r = cur.Relation(segment)
		if r == nil {
			if ch.cat&Relations != 0 {
				fix := func(near string) string {
					fixed := append([]string{}, segments...)
					fixed[i] = near
					return strings.Join(fixed, ".")
				}
				ch.reportName(s, segment, cur.RelationNames(), fix, "%s has no relationship %q: %s", cur.Name, segment, listRelations(cur))
			}
			return nil, false
		}
		last := i == len(segments)-1
		if r.Kind == schema.MorphTo {
			if !last {
				if ch.cat&Relations != 0 {
					ch.report(s.expr, "%s's %s is a morph_to relationship, so %q can't load past it: load each model's relationships with WithQuery(%q, func(q *model.Builder[M]) *model.Builder[M] { return q.With(...) })", cur.Name, segment, s.value, strings.Join(segments[:i+1], "."))
				}
				return nil, false
			}
			return r, true
		}
		next := ch.reader.Read(r.Related)
		if next == nil || !next.Usable() {
			if last {
				return r, false
			}
			return nil, false
		}
		cur = next
	}

	return r, true
}

// kind reports a relationship whose kind the call can't take, and reports
// whether the kind is one it takes.
func (ch *checker) kind(m *schema.Model, r *schema.Relation, name string) bool {
	c := ch.call
	var problem string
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
			// Only OrderByCount and OrderByCountDesc get here.
			problem = fmt.Sprintf("%s's %s is a morph_to relationship, which refers to one model, so it has no count to order by", m.Name, name)
		}
	case calls.JoinTable:
		if r.Kind.Joined() {
			return true
		}
		problem = fmt.Sprintf("%s writes a join table, but %s's %s is a %s relationship, not belongs_to_many, morph_to_many, or morphed_by_many", c.Name, m.Name, name, r.Kind)
	case calls.Parent:
		if r.Kind == schema.BelongsTo || r.Kind == schema.MorphTo {
			return true
		}
		if c.Method {
			problem = fmt.Sprintf("%s keeps models by a belongs_to or morph_to relationship, but %s's %s is %s: query the related models with model.Related", c.Name, m.Name, name, r.Kind)
		} else {
			problem = fmt.Sprintf("%s reads a foreign key of the %s, but %s's %s is a %s relationship, not belongs_to or morph_to", c.Name, m.Name, m.Name, name, r.Kind)
		}
	case calls.Child:
		switch {
		case r.Kind == schema.MorphTo && c.Name != "Relate":
			problem = fmt.Sprintf("%s creates a model whose row refers to the %s, but %s's %s is the %s's own type and key columns: create the parent with model.Create, then set it with model.Associate", c.Name, m.Name, m.Name, name, m.Name)
		case r.Kind == schema.BelongsTo && c.Name != "Relate":
			related := ch.reader.Read(r.Related)
			if ch.wrongModel(r) || related == nil {
				// The framework checks R first and panics on it, or the
				// related model's name isn't known.
				return true
			}
			problem = fmt.Sprintf("%s creates a model whose row refers to the %s, but %s's %s is the %s's foreign key: create the %s with model.Create, then set the key", c.Name, m.Name, m.Name, name, m.Name, related.Name)
		case r.Kind == schema.BelongsTo || r.Kind == schema.MorphTo:
			problem = fmt.Sprintf("Relate sets a foreign key that refers to the %s, but %s's %s is the %s's own foreign key: use Associate", m.Name, m.Name, name, m.Name)
		default:
			return true
		}
	default:
		return true
	}
	if ch.cat&Relations != 0 {
		ch.report(ch.call.Expr, "%s", problem)
	}

	return false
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

// wrongModel reports whether R isn't the model of r, for ExactModel.
func (ch *checker) wrongModel(r *schema.Relation) bool {
	c := ch.call
	if c.Spec.Related != calls.ExactModel || !calls.Usable(c.Related) {
		return false
	}
	model := ch.reader.ModelOf(r.Related)

	return model != nil && !types.Identical(c.Related, model)
}

// related reports an R that the relationship doesn't read.
func (ch *checker) related(m *schema.Model, r *schema.Relation, s str) {
	c := ch.call
	if ch.cat&Relations == 0 || c.Spec.Related == calls.NoRelated || !calls.Usable(c.Related) {
		return
	}
	if c.Spec.Related == calls.ExactModel {
		if ch.wrongModel(r) {
			ch.report(c.Expr, "%s's %s are %s models, but %s was given a %s", m.Name, s.value, typeString(ch.reader.ModelOf(r.Related)), c.Name, typeString(c.Related))
		}
		return
	}
	if r.Kind == schema.MorphTo {
		iface, _ := r.Related.Underlying().(*types.Interface)
		if _, isStruct := c.Related.Underlying().(*types.Struct); !isStruct || iface == nil || !types.Implements(types.NewPointer(c.Related), iface) {
			ch.report(c.Expr, "the %s relationship holds a %s, but %s was given a function of a *model.Builder[%s], and *%[4]s doesn't implement %[2]s", r.Name, typeString(r.Related), said(c.Name), typeString(c.Related))
		}
		return
	}
	got := ch.reader.Read(c.Related)
	want := ch.reader.ModelOf(r.Related)
	method := said(c.Name)
	if got == nil || want == nil || got.Problem != "" {
		return
	}
	if !types.Identical(got.Model, want) {
		ch.report(c.Expr, "%s's %s are %s models, but %s was given a function of a *model.Builder[%s]", m.Name, s.value, typeString(r.Related), method, typeString(c.Related))
		return
	}
	if got.JoinRow && !r.Kind.Joined() {
		ch.report(c.Expr, "%s holds a join row, but %s's %s is a %s relationship, which has none", typeString(c.Related), m.Name, s.value, r.Kind)
	}
}

// parent reports a parent argument that the relationship doesn't refer to.
func (ch *checker) parent(m *schema.Model, r *schema.Relation, name string) {
	c := ch.call
	if ch.cat&Relations == 0 || c.Spec.Parent == 0 || c.Spec.Parent >= len(c.Expr.Args) {
		return
	}
	arg := c.Expr.Args[c.Spec.Parent]
	t := ch.pass.TypesInfo.TypeOf(arg)
	if t == nil || types.IsInterface(t) && !isNil(ch.pass.TypesInfo, arg) || schema.HasTypeParam(t) {
		return
	}
	p, pointer := t.Underlying().(*types.Pointer)
	if c.Method {
		if !pointer || isNil(ch.pass.TypesInfo, arg) || !isStruct(p.Elem()) {
			ch.report(arg, "%s takes a pointer to the model that %s's %s refers to, not %s", c.Name, m.Name, name, typeString(t))
			return
		}
		switch r.Kind {
		case schema.BelongsTo:
			if !types.Identical(p.Elem(), r.Related) {
				ch.report(arg, "%s's %s refers to a %s, not a %s", m.Name, name, typeString(r.Related), typeString(p.Elem()))
			}
		case schema.MorphTo:
			if iface, ok := r.Related.Underlying().(*types.Interface); ok && !types.Implements(t, iface) {
				ch.report(arg, "%s's %s refers to a %s, which %s doesn't implement", m.Name, name, typeString(r.Related), typeString(t))
			}
		}
		return
	}
	if isNil(ch.pass.TypesInfo, arg) {
		return
	}
	value := t
	if pointer {
		value = p.Elem()
	}
	if r.Kind == schema.MorphTo {
		iface, ok := r.Related.Underlying().(*types.Interface)
		if ok && (!isStruct(value) || !types.Implements(types.NewPointer(value), iface)) {
			ch.report(arg, "%s's %s holds a %s, but Associate was given a %s, which doesn't implement it", m.Name, r.Name, typeString(r.Related), typeString(t))
		}
		return
	}
	if r.Kind != schema.BelongsTo {
		return
	}
	if model := ch.reader.ModelOf(r.Related); model != nil && !types.Identical(value, model) {
		ch.report(arg, "%s's %s is a %s, but Associate was given a %s", m.Name, name, typeString(model), typeString(t))
	}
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
			ch.embedOperator(m, v)
			return
		}
		before, _, _ := strings.Cut(v, "->")
		table, column, qualified := strings.Cut(strings.TrimSpace(before), ".")
		switch {
		case !qualified:
			name = table
		case m.Table != "" && table == m.Table:
			name = column
		default:
			// The framework leaves another table's column alone, and
			// the model's table isn't known.
			return
		}
	case calls.WriteColumn:
		if m.HasEmbed(v) {
			return
		}
		name, _, _ = strings.Cut(v, "->")
	case calls.CreateColumn:
		if m.HasEmbed(v) {
			return
		}
	case calls.Field:
	default:
		return
	}
	if m.HasColumn(name) {
		return
	}
	var fix func(string) string
	if s.value == name {
		fix = func(near string) string { return near }
	}
	ch.reportName(s, name, m.Columns, fix, "%s has no column %q: its columns are %s", m.Name, name, strings.Join(m.Columns, ", "))
}

// said returns the name of the function whose check the framework's
// message names, which is another for the functions that call it.
func said(name string) string {
	switch name {
	case "OrWhereHas":
		return "WhereHas"
	case "OrWhereDoesntHave":
		return "WhereDoesntHave"
	case "LoadQuery", "LoadManyQuery":
		return "WithQuery"
	}

	return name
}

// countOperators are the operators that compare a number of related
// models.
var countOperators = map[string]bool{"=": true, "<>": true, "!=": true, "<": true, "<=": true, ">": true, ">=": true}

// embedOperator reports a Where on an embedded struct's columns whose
// operator isn't =, which can't compare several columns at once.
func (ch *checker) embedOperator(m *schema.Model, embed string) {
	c := ch.call
	if c.Spec.Operator == 0 || c.Spec.Operator >= len(c.Expr.Args) {
		return
	}
	ss := ch.strings(calls.Arg{Index: c.Spec.Operator, Role: calls.Column, Shape: calls.One})
	if len(ss) == 0 || ss[0].value == "=" {
		return
	}
	ch.report(ss[0].expr, "%s's %s spans several columns, so a condition on it compares with =, not %s: compare one of its columns, such as %s", m.Name, embed, ss[0].value, m.EmbedFirst(embed))
}

func listRelations(m *schema.Model) string {
	if len(m.Relations) == 0 {
		return "it has none, so tag a field such as model:\"has_many\""
	}

	return "its relationships are " + strings.Join(m.RelationNames(), ", ")
}

func (ch *checker) report(at ast.Node, format string, args ...any) {
	ch.pass.Report(analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: fmt.Sprintf(format, args...)})
}

// reportName reports a name that isn't one of names. When one of names is
// close to it, the message suggests it, and when s is a string literal and
// fix is set, a fix replaces the literal with what fix makes of it.
func (ch *checker) reportName(s str, name string, names []string, fix func(near string) string, format string, args ...any) {
	d := analysis.Diagnostic{Pos: s.expr.Pos(), End: s.expr.End(), Message: fmt.Sprintf(format, args...)}
	if near := nearest(name, names); near != "" {
		d.Message += fmt.Sprintf(" (did you mean %q?)", near)
		if lit, ok := ast.Unparen(s.expr).(*ast.BasicLit); ok && fix != nil {
			replaced := fix(near)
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

// typeString writes t as the framework's %s and %T of a reflect type do.
// The framework's %T of a nil interface is <nil>.
func typeString(t types.Type) string {
	if b, ok := t.(*types.Basic); ok && b.Kind() == types.UntypedNil {
		return "<nil>"
	}

	return schema.TypeString(t)
}

// nearest returns the one name in names closest to name by edit distance,
// when it is close enough to be a typo of it, or "".
func nearest(name string, names []string) string {
	best, bestDistance, tie := "", 0, false
	for _, n := range names {
		d := distance(name, n)
		switch {
		case best == "" || d < bestDistance:
			best, bestDistance, tie = n, d, false
		case d == bestDistance:
			tie = true
		}
	}
	if best == "" || tie || bestDistance > max(1, len([]rune(name))/3) {
		return ""
	}

	return best
}

// distance is the optimal string alignment distance between a and b, by
// rune: the edits to turn one into the other, each an insertion, a
// deletion, a substitution, or a swap of two neighbors, as in nmae.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	d := make([][]int, len(ra)+1)
	for i := range d {
		d[i] = make([]int, len(rb)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}

	return d[len(ra)][len(rb)]
}
