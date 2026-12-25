// Package hidden reports what a job or a workflow does with the columns of a model that
// JSON leaves out for their tag json:"-", such as a password. A field that holds a model is
// stored whole, as JSON, unless a job's field is tagged queue:"model". So in the worker the
// column has its zero value: code that reads it gets nothing, and model.Save writes that
// over the row's. Nothing fails. Line numbers are those of go.laravel.com v0.5.0.
package hidden

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// restored are the methods that the framework calls on a job or a workflow that it has
// decoded, and called those of a callback. A job has none of the second
// (queue/job.go:336), so one with such a name is its own.
var (
	restored = []string{jobtype.Handle, jobtype.Failed}
	called   = []string{"Then", "Catch", "Finally"}
)

// kept are the functions of model that change no column of the model that they are given.
var kept = []string{"Load", "LoadCount", "LoadExists", "LoadSum", "LoadAvg", "LoadMin", "LoadMax", "Delete"}

const save = "go.laravel.com/model.Save"

// Run reports the first use of such a column in each of these methods, for each field of a
// job, a callback, or a workflow of the package. A type counts as one when the package
// dispatches, starts, or lists it.
func Run(pass *analysis.Pass) {
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	values := slices.Concat(dispatch.Jobs(pass), dispatch.Callbacks(pass), dispatch.Workflows(pass), dispatch.Variables(pass))
	seen := map[*types.TypeName]bool{}
	for _, value := range values {
		t := value.Type
		if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
			t = pointer.Elem()
		}
		named, ok := types.Unalias(t).(*types.Named)
		if !ok || named.Obj().Pkg() != pass.Pkg || seen[named.Obj()] || !jobtype.IsJob(value.Type) && !jobtype.IsWorkflow(value.Type) && !handle.IsCallback(value.Type) {
			continue
		}
		seen[named.Obj()] = true
		// One with a method for JSON may store anything.
		s, ok := named.Underlying().(*types.Struct)
		if !ok || encode.Itself(named) || decode.Itself(named) || encode.Find(named) != nil || decode.Find(named) != nil {
			continue
		}
		names := restored
		if handle.IsCallback(value.Type) && !jobtype.IsJob(value.Type) && !jobtype.IsWorkflow(value.Type) {
			names = called
		}
		_, pointer := types.Unalias(value.Type).(*types.Pointer)
		wrapped := jobtype.Method(value.Type, "Middleware") != nil
		for _, name := range names {
			method := jobtype.Method(value.Type, name)
			if method == nil {
				continue
			}
			// The method of an embedded type names none of the fields of this one.
			decl := optional.Declared(pass, method.Origin())
			if decl == nil {
				continue
			}
			for i := range s.NumFields() {
				model := stored(reader, s, i)
				if model == nil {
					continue
				}
				// A middleware runs first, and may fill the model that a pointer shares.
				if _, shared := s.Field(i).Type().Underlying().(*types.Pointer); !wrapped || !pointer && !shared {
					b := body{pass: pass, decl: decl, owner: named.Origin(), field: s.Field(i), model: model}
					b.report(jobtype.IsWorkflow(value.Type))
				}
			}
		}
	}
}

// stored returns the model that the i-th field of s holds, itself or by a pointer, when it
// is stored whole, or nil.
func stored(reader *schema.Reader, s *types.Struct, i int) *schema.Model {
	f, tag := s.Field(i), reflect.StructTag(s.Tag(i))
	if _, tagged := tag.Lookup("queue"); tagged || !f.Exported() || f.Embedded() || tag.Get("json") == "-" {
		return nil
	}
	t := f.Type()
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if _, ok := t.Underlying().(*types.Struct); !ok || encode.Itself(t) || decode.Itself(t) {
		return nil
	}
	if model := reader.Read(t); model != nil && model.Usable() && !model.JoinRow {
		return model
	}

	return nil
}

// A column is one of a model.
type column struct {
	name string
	// path is the names of the fields that lead to it from the model.
	path string
	// tagged is the field whose tag leaves the column out of JSON, itself or one that holds
	// it, or "".
	tagged string
}

// columnsOf returns the columns of the struct t that JSON leaves out, and the others.
func columnsOf(t types.Type) (columns, others []column) {
	fields, _ := schema.ColumnFields(t)
	for _, f := range fields {
		c, at := column{name: f.Column}, t
		for _, i := range f.Index {
			if pointer, ok := at.Underlying().(*types.Pointer); ok {
				at = pointer.Elem()
			}
			s := at.Underlying().(*types.Struct)
			v := s.Field(i)
			c.path = encode.Join(c.path, v.Name())
			if c.tagged == "" && reflect.StructTag(s.Tag(i)).Get("json") == "-" {
				c.tagged = c.path
			}
			at = v.Type()
		}
		if c.tagged != "" {
			columns = append(columns, c)
			continue
		}
		others = append(others, c)
	}

	return columns, others
}

// A body is a method of a job or a workflow, and a field of it that holds a model.
type body struct {
	pass  *analysis.Pass
	decl  *ast.FuncDecl
	owner *types.Named
	field *types.Var
	model *schema.Model
}

// A use is a place that needs a column which JSON leaves out.
type use struct {
	at      analysis.Range
	columns []column
	// saves is whether the place is a call of model.Save.
	saves bool
	// carries is whether the model may hold changes that no row has yet.
	carries bool
}

// report reports the first use of the field.
func (b *body) report(workflow bool) {
	columns, others := columnsOf(b.model.Type)
	u := b.first(columns, others)
	if u == nil {
		return
	}
	name := b.field.Name()
	who, fix := "queue", ""
	if workflow {
		who = "run"
	}
	switch {
	case u.carries || b.paired():
	case workflow:
		fix = "give the workflow the ID of the model instead, and read the model in each step that needs it"
	case !b.loses(columns, others):
		fix = "tag " + name + ` with queue:"model", which reads the row again for the job`
	}
	var names, tags []string
	for _, c := range u.columns {
		names, tags = append(names, c.name), append(tags, c.tagged)
	}
	why := "the " + who + " stores the " + name + " of " + jobtype.Text(b.owner) + " as JSON, which leaves out " + listed(slices.Compact(tags)) + ` for the tag json:"-"`
	what := types.ExprString(u.at.(ast.Expr)) + " never has a value here"
	if u.saves {
		what = "model.Save empties " + listed(names) + " in the row"
	}
	b.pass.ReportRangef(u.at, "%s", jobtype.Because(what+", since "+why, fix))
}

// listed joins names.
func listed(names []string) string {
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}

	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// A reader finds what a method does with the model in a field. It gives up on a model that
// other code may fill, whether that runs before the use or not.
type reader struct {
	info *types.Info
	// parents has the node around each node of the method's body.
	parents map[ast.Node]ast.Node
	// columns are those that JSON leaves out, and stored are the others.
	columns, stored []column
	// filled are the paths in the model that the method sets.
	filled []string
	uses   []use
	// copies are the variables that start as a copy of the model.
	copies []*types.Var
	// changed is whether the method sets a field of the model.
	changed bool
	// whole is whether other code gets a copy of the model, and may read any part of it.
	whole bool
	// related is whether the method reads a field of the model that is no column, such as
	// a relationship.
	related bool
	// unsure is whether other code may fill the model.
	unsure bool
}

// first returns the first use of one of columns, which JSON leaves out, or nil.
func (b *body) first(columns, others []column) *use {
	r, uses := b.read(b.decl, columns, others)
	found := earliest(b.model, uses)
	if found != nil && found.saves && !r.changed {
		// The job may be there to save what its dispatch changed.
		found.carries = true
	}

	return found
}

// earliest returns the first of uses in the source that needs a column, or nil.
func earliest(model *schema.Model, uses []use) (found *use) {
	for _, u := range uses {
		if u.saves && jobtype.Method(types.NewPointer(model.Type), "Updating") != nil {
			// The hook may set the column.
			continue
		}
		if found == nil || u.at.Pos() < found.at.Pos() {
			found = &u
		}
	}

	return found
}

// read reads what decl, a method of the job, does with the model, and gives the uses of
// columns, or none when it is unsure.
func (b *body) read(decl *ast.FuncDecl, columns, others []column) (reader, []use) {
	r := reader{info: b.pass.TypesInfo, parents: parentsIn(decl.Body), columns: columns, stored: others}
	if len(decl.Recv.List[0].Names) == 0 {
		return r, nil
	}
	receiver := b.pass.TypesInfo.Defs[decl.Recv.List[0].Names[0]].(*types.Var)
	for _, id := range r.named(receiver, decl.Body) {
		r.receiver(id, b.field)
	}
	uses, saved := r.kept(), r.saved()
	for _, v := range r.copies {
		if saved.IsValid() && saved < v.Pos() {
			// It is a copy of the row.
			continue
		}
		c := reader{info: r.info, parents: r.parents, columns: columns, stored: others, filled: slices.Clone(r.filled)}
		for _, id := range c.named(v, decl.Body) {
			c.model(id)
		}
		if !c.unsure {
			uses = append(uses, c.kept()...)
		}
		r.whole, r.related, r.changed = r.whole || c.whole || c.unsure, r.related || c.related, r.changed || c.changed
	}
	if r.unsure {
		return r, nil
	}

	return r, uses
}

// loses reports whether the tag queue:"model" on the field may lose something that a
// method of the job needs. The boot refuses the tag beside an embedded field, the queue
// stores no relationship, and it reads the row from the default database.
func (b *body) loses(columns, others []column) bool {
	for f := range b.owner.Underlying().(*types.Struct).Fields() {
		if f.Embedded() {
			return true
		}
	}
	for _, file := range b.pass.Files {
		for _, d := range file.Decls {
			decl, ok := d.(*ast.FuncDecl)
			if !ok || decl.Recv == nil || decl.Body == nil {
				continue
			}
			declarer, ok := jobtype.Declarer(b.pass.TypesInfo.Defs[decl.Name].(*types.Func)).(*types.Named)
			if !ok || declarer.Obj() != b.owner.Obj() {
				continue
			}
			r, _ := b.read(decl, columns, others)
			if r.related || (r.whole || r.unsure) && len(b.model.Relations) > 0 || b.connects(decl) {
				return true
			}
		}
	}

	return false
}

// connects reports whether decl names db.Connection.
func (b *body) connects(decl *ast.FuncDecl) (found bool) {
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			fn, ok := b.pass.TypesInfo.Uses[id].(*types.Func)
			found = found || ok && fn.FullName() == "go.laravel.com/db.Connection"
		}

		return true
	})

	return found
}

// paired reports whether another field holds a model of the same type. The two may be one
// row at two times, as Before and After, and would both be the row as it is now.
func (b *body) paired() bool {
	model := func(t types.Type) types.Type {
		if holder, ok := t.Underlying().(interface{ Elem() types.Type }); ok {
			return holder.Elem()
		}

		return t
	}
	for f := range b.owner.Underlying().(*types.Struct).Fields() {
		if f != b.field && types.Identical(model(f.Type()), b.model.Type) {
			return true
		}
	}

	return false
}

// parentsIn returns the node around each node of code.
func parentsIn(code ast.Node) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(code, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)

		return true
	})

	return parents
}

// named returns the places in code that name v.
func (r *reader) named(v *types.Var, code ast.Node) []*ast.Ident {
	var ids []*ast.Ident
	ast.Inspect(code, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && r.info.Uses[id] == v {
			ids = append(ids, id)
		}

		return true
	})

	return ids
}

// around returns e with the parentheses and the * around it, and the node around those.
func (r *reader) around(e ast.Expr) (ast.Expr, ast.Node) {
	for {
		switch parent := r.parents[e].(type) {
		case *ast.ParenExpr:
			e = parent
		case *ast.StarExpr:
			e = parent
		default:
			return e, parent
		}
	}
}

func (r *reader) isPointer(e ast.Expr) bool {
	_, ok := r.info.TypeOf(e).Underlying().(*types.Pointer)

	return ok
}

// receiver reads id, which names the receiver of the method.
func (r *reader) receiver(id *ast.Ident, field *types.Var) {
	e, parent := r.around(id)
	// A copy of the job has the same pointer.
	_, pointed := field.Type().Underlying().(*types.Pointer)
	if selector, ok := parent.(*ast.SelectorExpr); ok {
		selection := r.info.Selections[selector]
		if selection.Kind() == types.FieldVal {
			if selection.Obj() == field {
				r.model(selector)
			}
			return
		}
		r.whole = true
		r.unsure = r.unsure || pointed || shares(selection.Obj())
		return
	}
	r.whole = true
	r.unsure = r.unsure || pointed || r.isPointer(e) || set(e, parent)
}

// shares reports whether method has a pointer receiver, and may set what it is called on.
func shares(method types.Object) bool {
	_, ok := types.Unalias(method.(*types.Func).Signature().Recv().Type()).(*types.Pointer)

	return ok
}

// set reports whether parent sets e, or takes its address.
func set(e ast.Expr, parent ast.Node) bool {
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		return slices.Contains(parent.Lhs, e)
	case *ast.IncDecStmt:
		return true
	case *ast.UnaryExpr:
		return parent.Op == token.AND
	case *ast.RangeStmt:
		return parent.Key == e || parent.Value == e
	}

	return false
}

// model reads e, which is the model, or a pointer to it.
func (r *reader) model(e ast.Expr) {
	e, parent := r.around(e)
	pointer := r.isPointer(e)
	switch parent := parent.(type) {
	case *ast.SelectorExpr:
		selection := r.info.Selections[parent]
		if selection.Kind() == types.FieldVal {
			r.member(parent, pathOf(selection))
			return
		}
		r.unsure = r.unsure || shares(selection.Obj())
		r.whole = true
	case *ast.UnaryExpr:
		pointer, outer := r.around(parent)
		if call, ok := outer.(*ast.CallExpr); ok && parent.Op == token.AND {
			r.given(pointer, call)
			return
		}
		r.unsure = true
	case *ast.CallExpr:
		if pointer {
			r.given(e, parent)
			return
		}
		r.whole = true
	case *ast.BinaryExpr:
		// It is compared with another.
	default:
		if v := r.copied(e, parent); v != nil && !pointer {
			r.copies = append(r.copies, v)
			return
		}
		r.unsure = r.unsure || pointer || set(e, parent)
		r.whole = true
	}
}

// copied returns the variable that parent declares with the value e, or nil.
func (r *reader) copied(e ast.Expr, parent ast.Node) *types.Var {
	var names []ast.Expr
	var values []ast.Expr
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		if parent.Tok == token.DEFINE {
			names, values = parent.Lhs, parent.Rhs
		}
	case *ast.ValueSpec:
		for _, name := range parent.Names {
			names = append(names, name)
		}
		values = parent.Values
	}
	i := slices.Index(values, e)
	if i < 0 {
		return nil
	}
	// A variable that is there already is assigned.
	v, _ := r.info.Defs[names[i].(*ast.Ident)].(*types.Var)

	return v
}

// given reads pointer, an argument of call.
func (r *reader) given(pointer ast.Expr, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(r.info, call)
	args := entry.Args(r.info, call)
	if fn == nil || len(args) < 2 || args[1] != pointer {
		r.unsure = true
		return
	}
	name := fn.Origin().FullName()
	if name == save {
		r.uses = append(r.uses, use{at: call, saves: true})
		return
	}
	function, ok := strings.CutPrefix(name, "go.laravel.com/model.")
	r.unsure = r.unsure || !ok || !slices.Contains(kept, function)
}

// member reads selector, which is the field of the model at path.
func (r *reader) member(selector *ast.SelectorExpr, path string) {
	i := slices.IndexFunc(r.columns, func(c column) bool { return c.path == path })
	within := i >= 0 || slices.ContainsFunc(r.columns, func(c column) bool { return strings.HasPrefix(c.path, path+".") })
	r.changed = r.changed || r.fills(selector)
	if !within {
		r.related = r.related || !slices.ContainsFunc(r.stored, func(c column) bool { return c.path == path || strings.HasPrefix(c.path, path+".") })
		return
	}
	if r.fills(selector) {
		r.filled = append(r.filled, path)
		return
	}
	if i >= 0 {
		r.uses = append(r.uses, use{at: selector, columns: r.columns[i : i+1]})
		return
	}
	// A struct in the model holds several columns.
	_, parent := r.around(selector)
	if inner, ok := parent.(*ast.SelectorExpr); ok && r.info.Selections[inner].Kind() == types.FieldVal {
		r.member(inner, encode.Join(path, pathOf(r.info.Selections[inner])))
	}
}

// fills reports whether the code around e may set it, or a part of it.
func (r *reader) fills(e ast.Expr) bool {
	for {
		inner, parent := r.around(e)
		switch parent := parent.(type) {
		case *ast.SelectorExpr:
			if selection := r.info.Selections[parent]; selection.Kind() != types.FieldVal {
				return !r.isPointer(inner) && shares(selection.Obj())
			}
			e = parent
		case *ast.IndexExpr:
			if parent.X != inner {
				return false
			}
			e = parent
		default:
			return set(inner, parent)
		}
	}
}

// kept returns the uses of the columns that the method doesn't fill.
func (r *reader) kept() []use {
	filled := func(c column) bool {
		return slices.ContainsFunc(r.filled, func(path string) bool {
			return c.path == path || strings.HasPrefix(c.path, path+".")
		})
	}
	saved := r.saved()
	var kept []use
	for _, u := range r.uses {
		if saved.IsValid() && saved < u.at.Pos() {
			// The save has read the row back into the model (update, model/write.go:876).
			continue
		}
		from := u.columns
		if u.saves {
			from = emptied(r.columns)
		}
		if u.columns = slices.DeleteFunc(slices.Clone(from), filled); len(u.columns) > 0 {
			kept = append(kept, u)
		}
	}

	return kept
}

// saved returns the place of the first call that saves the model, or token.NoPos.
func (r *reader) saved() token.Pos {
	at := token.NoPos
	for _, u := range r.uses {
		if u.saves && (at == token.NoPos || u.at.Pos() < at) {
			at = u.at.Pos()
		}
	}

	return at
}

// emptied returns those of columns that model.Save writes the zero value of over another. It
// stamps updated_at, leaves created_at, and fails without the ID (model/write.go:278). A
// deleted_at is empty in most rows.
func emptied(columns []column) []column {
	last := func(c column) string { return c.path[strings.LastIndex(c.path, ".")+1:] }
	if slices.ContainsFunc(columns, func(c column) bool { return last(c) == "ID" }) {
		return nil
	}

	return slices.DeleteFunc(slices.Clone(columns), func(c column) bool {
		return slices.Contains([]string{"CreatedAt", "UpdatedAt", "DeletedAt"}, last(c))
	})
}

// pathOf is the names of the fields that selection goes through.
func pathOf(selection *types.Selection) string {
	path, t := "", selection.Recv()
	for _, i := range selection.Index() {
		if pointer, ok := t.Underlying().(*types.Pointer); ok {
			t = pointer.Elem()
		}
		f := t.Underlying().(*types.Struct).Field(i)
		path, t = encode.Join(path, f.Name()), f.Type()
	}

	return path
}

const cache = "go.laravel.com/cache"

// cachedReads are the functions whose first result may be a value that the cache holds,
// each with the name that a report gives it. Get reads JSON each time, and Remember and
// Flexible give the function's value, whole, only on the call that runs it
// (cache/cache.go:171, :382, :405).
var cachedReads = map[string]string{}

func init() {
	for _, name := range []string{"Get", "Pull", "Remember", "Flexible"} {
		cachedReads[cache+"."+name] = "cache." + name
		cachedReads["(*"+cache+".Cache)."+name] = "cache." + name
	}
}

// Cached reports the first use of such a column of a model that a variable gets from the
// cache: a read of it, or model.Save, which empties it in the row.
func Cached(pass *analysis.Pass) {
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push {
			cachedModel(pass, reader, n.(*ast.AssignStmt), stack)
		}

		return true
	})
}

// cachedModel reports the variable that assign declares for a model of the cache.
func cachedModel(pass *analysis.Pass, reader *schema.Reader, assign *ast.AssignStmt, stack []ast.Node) {
	call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok || assign.Tok != token.DEFINE {
		return
	}
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil {
		return
	}
	from := cachedReads[fn.Origin().FullName()]
	// A value that lasts no time isn't stored (cache/cache.go:230-232). The duration is
	// before the function.
	if from == "" || (from == "cache.Remember" || from == "cache.Flexible") && len(call.Args) > 3 && lasts(pass.TypesInfo, call.Args[len(call.Args)-2]) {
		return
	}
	// A variable that is there already isn't declared by it.
	v, ok := pass.TypesInfo.Defs[assign.Lhs[0].(*ast.Ident)].(*types.Var)
	if !ok {
		return
	}
	model := cachedType(reader, v.Type())
	if model == nil {
		return
	}
	columns, others := columnsOf(model.Type)
	if columns == nil {
		return
	}
	// The statement is in the body of a function.
	var body *ast.BlockStmt
	for _, n := range slices.Backward(stack) {
		switch f := n.(type) {
		case *ast.FuncDecl:
			body = f.Body
		case *ast.FuncLit:
			body = f.Body
		default:
			continue
		}

		break
	}
	u := cachedUse(pass, body, v, model, columns, others)
	if u == nil {
		return
	}
	var names, tags []string
	for _, c := range u.columns {
		names, tags = append(names, c.name), append(tags, c.tagged)
	}
	what := types.ExprString(u.at.(ast.Expr)) + " is empty when the model comes from the cache"
	if u.saves {
		what = "model.Save empties " + listed(names) + " in the row of a model that comes from the cache"
	}
	pass.ReportRangef(u.at, `%s, since %s reads it from JSON, which leaves out %s for the tag json:"-": cache its ID, and find the model by it`, what, from, listed(slices.Compact(tags)))
}

// lasts reports whether d is a constant that isn't positive.
func lasts(info *types.Info, d ast.Expr) bool {
	value := info.Types[d].Value

	return value != nil && constant.Sign(value) <= 0
}

// cachedType is the model of t, itself or a pointer's, when JSON may hold it, or nil.
func cachedType(reader *schema.Reader, t types.Type) *schema.Model {
	s := types.NewStruct([]*types.Var{types.NewField(token.NoPos, nil, "Model", t, false)}, nil)

	return stored(reader, s, 0)
}

// cachedUse is the first use of one of columns through v, or nil.
func cachedUse(pass *analysis.Pass, body *ast.BlockStmt, v *types.Var, model *schema.Model, columns, others []column) *use {
	r := reader{info: pass.TypesInfo, parents: parentsIn(body), columns: columns, stored: others}
	for _, id := range r.named(v, body) {
		r.model(id)
	}
	uses, saved := r.kept(), r.saved()
	for _, copied := range r.copies {
		if saved.IsValid() && saved < copied.Pos() {
			// It is a copy of the row.
			continue
		}
		c := reader{info: r.info, parents: r.parents, columns: columns, stored: others, filled: slices.Clone(r.filled)}
		for _, id := range c.named(copied, body) {
			c.model(id)
		}
		if !c.unsure {
			uses = append(uses, c.kept()...)
		}
	}
	if r.unsure {
		return nil
	}

	return earliest(model, uses)
}
