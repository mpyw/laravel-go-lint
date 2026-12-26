// Package overwritten reports the defaults of a new table's columns that model.Create
// writes over, such as
//
//	table.Boolean("active").Default(true) // the migration
//	type User struct{ Active bool }       // the model
//	model.Create(ctx, &User{Name: name})  // active is false
//
// Create writes every column, zero values included. It leaves out a zero field only for the
// tag db:",default" (model/write.go:260-265). Line numbers are those of go.laravel.com
// v0.5.0.
//
// The migration, the model, and the call may be in three packages, so what each has is a
// fact, and the report is in the program, package main, which has all of them below it.
//
// A zero value may be meant, so only a default of schema.Create counts: one that Alter adds
// may be there for the rows that the table already has. A column that anything else may
// change is left alone.
package overwritten

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
)

const words = "model.Create%[1]s writes %[2]s to %[3]s.%[4]s, not the column's default %[5]s, since its literal leaves out %[6]s"

// A Fact is what a package, and all those that it imports, say of new tables, of the columns
// that may change, and of the literals that are given to model.Create. A driver gives a
// package only the facts of its direct imports, so each has the rest too.
type Fact struct {
	// Created holds the place of each schema.Create, with its table.
	Created []Table
	// Defaults are the constant defaults of the columns of new tables.
	Defaults []Default
	// Doubts are the columns that may change: "table.column", "table." for a whole table,
	// ".column" for a column of any table, and "." for every one.
	Doubts []string
	// Texts are the texts that may be SQL which changes a column.
	Texts []string
	// Sites are the calls of model.Create that leave out fields.
	Sites []Site
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Table is a call of schema.Create.
type Table struct{ Name, Place string }

// A Default is the constant default of a column. Text is how Go writes it, and Zero whether it
// is the zero value of its Kind.
type Default struct {
	Table, Column, Text string
	Kind                types.BasicInfo
	Zero                bool
}

// A Site is a call of model.Create whose literal leaves out fields.
type Site struct {
	// Package is the path of the package that has the call, and Place its package, file,
	// and line, on any machine.
	Package, Place string
	Table          string
	Omitted        []Omitted
	at             analysis.Range
}

// An Omitted is a field that the literal leaves out.
type Omitted struct {
	Column, Field string
	// Kind is the kind of the field, and Zero how Go writes its zero value.
	Kind types.BasicInfo
	Zero string
	// Tag is the db tag that the field needs.
	Tag string
}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laraveloverwritten",
	Doc:        "find the defaults of new tables, and the calls of model.Create that write zero values over them",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each default that a call of model.Create writes over.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports Reports) {
	if program.Framework(pass.Pkg) {
		return nil
	}
	below := &Fact{}
	for _, f := range program.Facts(pass) {
		below.add(f.Fact.(*Fact))
	}
	own := read(pass)
	all := &Fact{}
	all.add(below)
	all.add(own)
	main := program.Main(pass.Pkg)
	if main == nil {
		if len(all.Created)+len(all.Defaults)+len(all.Doubts)+len(all.Texts)+len(all.Sites) > 0 {
			pass.ExportPackageFact(all)
		}

		return nil
	}
	seen := map[string]bool{}
	report := func(at analysis.Range, place string, site Site) {
		for _, omitted := range site.Omitted {
			written, ok := all.overwritten(site.Table, omitted)
			if !ok {
				continue
			}
			message := fmt.Sprintf(words, place, omitted.Zero, site.Table, omitted.Column, written, omitted.Field)
			if omitted.Tag != "" {
				message += fmt.Sprintf(": tag %s %s, and make it a pointer if Create must still write %s", omitted.Field, omitted.Tag, omitted.Zero)
			}
			if !seen[message] {
				seen[message] = true
				reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: message})
			}
		}
	}
	for _, site := range own.Sites {
		report(site.at, "", site)
	}
	for _, site := range below.Sites {
		if hint.Ours(pass, types.NewPackage(site.Package, "")) {
			report(main, " at "+site.Place, site)
		}
	}

	return reports
}

// add adds what b holds, once each.
func (f *Fact) add(b *Fact) {
	f.Created = merged(f.Created, b.Created, func(x, y Table) int { return cmp.Or(cmp.Compare(x.Name, y.Name), cmp.Compare(x.Place, y.Place)) })
	f.Defaults = merged(f.Defaults, b.Defaults, func(x, y Default) int {
		return cmp.Or(cmp.Compare(x.Table, y.Table), cmp.Compare(x.Column, y.Column), cmp.Compare(x.Text, y.Text))
	})
	f.Doubts = merged(f.Doubts, b.Doubts, cmp.Compare[string])
	f.Texts = merged(f.Texts, b.Texts, cmp.Compare[string])
	f.Sites = merged(f.Sites, b.Sites, func(x, y Site) int { return cmp.Or(cmp.Compare(x.Place, y.Place), cmp.Compare(x.Table, y.Table)) })
}

// merged gives the elements of a and b in order, each once.
func merged[T any](a, b []T, order func(T, T) int) []T {
	all := slices.Concat(a, b)
	slices.SortStableFunc(all, order)

	return slices.CompactFunc(all, func(x, y T) bool { return order(x, y) == 0 })
}

// overwritten gives the default that the zero value of a left out field is written over. It
// is false unless the column is certain to keep a default that isn't that value.
func (f *Fact) overwritten(table string, omitted Omitted) (string, bool) {
	column := omitted.Column
	if len(slices.DeleteFunc(slices.Clone(f.Created), func(t Table) bool { return t.Name != table })) != 1 ||
		slices.ContainsFunc(f.Doubts, func(d string) bool {
			return d == table+"."+column || d == table+"." || d == "."+column || d == "."
		}) {
		return "", false
	}
	word := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(column) + `\b`)
	if slices.ContainsFunc(f.Texts, word.MatchString) {
		return "", false
	}
	found := slices.DeleteFunc(slices.Clone(f.Defaults), func(d Default) bool { return d.Table != table || d.Column != column })
	// A bool column may have a number for its default.
	if len(found) != 1 || found[0].Zero || found[0].Kind != omitted.Kind && (found[0].Kind != types.IsInteger || omitted.Kind != types.IsBoolean) {
		return "", false
	}

	return found[0].Text, true
}

// changing matches a text that may be SQL which changes a column, or sets it on each row.
var changing = regexp.MustCompile(`(?i)\b(alter\s+table|create\s+trigger)\b`)

// read gives what a package says itself. It reads no test.
func read(pass *analysis.Pass) *Fact {
	fact := &Fact{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	// defined holds the closures of schema.Create and schema.Alter, which come before what
	// is inside them.
	defined := map[*ast.FuncLit]definition{}
	nodes := []ast.Node{(*ast.BasicLit)(nil), (*ast.CallExpr)(nil)}
	in.WithStack(nodes, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || dispatch.InTest(pass, n.Pos()) {
			return false
		}
		if literal, ok := n.(*ast.BasicLit); ok {
			if value := pass.TypesInfo.Types[literal].Value; value != nil && value.Kind() == constant.String && changing.MatchString(constant.StringVal(value)) {
				fact.Texts = append(fact.Texts, constant.StringVal(value))
			}

			return true
		}
		expr := n.(*ast.CallExpr)
		if site, ok := created(pass, reader, expr, stack); ok {
			fact.Sites = append(fact.Sites, site)

			return true
		}
		switch c := call.Of(pass.TypesInfo, expr); c.Owner {
		case call.Schema, call.SchemaBuilder:
			fact.builder(pass, c, expr, defined)
		case call.Blueprint, call.Column:
			fact.column(pass.TypesInfo, c, stack, defined)
		}

		return true
	})

	return fact
}

// A definition is a closure that describes a table.
type definition struct {
	table string
	// creating is set for that of schema.Create.
	creating bool
}

// builder reads a call of the schema builder.
func (f *Fact) builder(pass *analysis.Pass, c call.Call, expr *ast.CallExpr, defined map[*ast.FuncLit]definition) {
	// The function of schema takes the context first, as the method does.
	table := func(at int) string {
		if at >= len(c.Args) {
			return ""
		}
		name, _ := call.Text(pass.TypesInfo, c.Args[at])

		return name
	}
	switch c.Name {
	case "Create", "Alter":
		if len(c.Args) != 3 {
			return
		}
		name := table(1)
		if c.Name == "Create" && name != "" {
			f.Created = append(f.Created, Table{Name: name, Place: program.Place(pass, expr.Pos())})
		}
		// A table that isn't known has no defaults, and its columns may be any table's.
		if closure, ok := ast.Unparen(c.Args[2]).(*ast.FuncLit); ok && name != "" {
			defined[closure] = definition{table: name, creating: c.Name == "Create"}
		}
	case "Rename":
		for _, at := range []int{1, 2} {
			f.Doubts = append(f.Doubts, table(at)+".")
		}
	case "Drop", "DropIfExists":
		f.Doubts = append(f.Doubts, table(1)+".")
	}
}

// column reads a call of a blueprint or of a column.
func (f *Fact) column(info *types.Info, c call.Call, stack []ast.Node, defined map[*ast.FuncLit]definition) {
	var (
		in    definition
		outer *ast.FuncLit
	)
	for _, n := range stack {
		if closure, ok := n.(*ast.FuncLit); ok {
			if d, ok := defined[closure]; ok {
				in, outer = d, closure
			}
		}
	}
	doubt := func(column string) { f.Doubts = append(f.Doubts, in.table+"."+column) }
	if c.Owner == call.Column {
		switch c.Name {
		case "Change":
			_, name, _ := call.ColumnOf(info, c.Receiver)
			doubt(name)
		case "Default":
			_, name, ok := call.ColumnOf(info, c.Receiver)
			switch {
			case !ok:
				// Any column of the table may get this default.
				doubt("")
			case in.creating && direct(stack, outer):
				f.byDefault(info, in.table, name, c.Args[0])
			default:
				doubt(name)
			}
		}

		return
	}
	switch {
	case c.Name == "DropColumn" || c.Name == "RenameColumn":
		for _, arg := range c.Args {
			name, _ := call.Text(info, arg)
			doubt(name)
		}
	case c.Name == "DropMorphs" || c.Name == "DropConstrainedForeignID":
		doubt("")
	case !in.creating && c.Adds() && len(c.Args) > 0:
		name, _ := call.Text(info, c.Args[0])
		doubt(name)
	}
}

// direct reports whether the call at the end of stack is in a statement of the closure itself,
// which runs each time.
func direct(stack []ast.Node, closure *ast.FuncLit) bool {
	for _, n := range slices.Backward(stack) {
		if statement, ok := n.(*ast.ExprStmt); ok {
			return slices.Contains(closure.Body.List, ast.Stmt(statement))
		}
	}

	return false
}

// byDefault records the default that value gives a column.
func (f *Fact) byDefault(info *types.Info, table, column string, value ast.Expr) {
	d := Default{Table: table, Column: column}
	switch v := info.Types[value].Value; {
	case v == nil:
		f.Doubts = append(f.Doubts, table+"."+column)

		return
	case v.Kind() == constant.Bool:
		d.Kind, d.Text, d.Zero = types.IsBoolean, v.String(), !constant.BoolVal(v)
	case v.Kind() == constant.String:
		d.Kind, d.Text, d.Zero = types.IsString, fmt.Sprintf("%q", constant.StringVal(v)), constant.StringVal(v) == ""
	default:
		d.Kind, d.Text, d.Zero = types.IsInteger, v.String(), constant.Sign(v) == 0
	}
	f.Defaults = append(f.Defaults, d)
}

// created gives the fields that the literal of a call of model.Create leaves out. It is
// false unless the literal, with keys, is all that the model holds there.
func created(pass *analysis.Pass, reader *schema.Reader, expr *ast.CallExpr, stack []ast.Node) (Site, bool) {
	info := pass.TypesInfo
	fn := typeutil.StaticCallee(info, expr)
	if fn == nil || fn.Origin().FullName() != "go.laravel.com/model.Create" || len(expr.Args) != 2 {
		return Site{}, false
	}
	literal, held := given(info, expr, stack)
	if literal == nil || len(literal.Elts) == 0 {
		return Site{}, false
	}
	named, ok := types.Unalias(info.TypeOf(literal)).(*types.Named)
	if !ok {
		return Site{}, false
	}
	model := reader.Read(named)
	if model == nil || !model.Usable() || model.Table() == "" {
		return Site{}, false
	}
	if hook, _, _ := types.LookupFieldOrMethod(named, true, pass.Pkg, "Creating"); hook != nil {
		return Site{}, false
	}
	keys := map[string]bool{}
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return Site{}, false
		}
		keys[pair.Key.(*ast.Ident).Name] = true
	}
	// A model has columns, so it is a struct.
	fields := named.Underlying().(*types.Struct)
	columns, _ := schema.ColumnFields(named)
	site := Site{Package: pass.Pkg.Path(), Place: program.Place(pass, expr.Pos()), Table: model.Table(), at: expr}
	for _, c := range columns {
		if len(c.Index) != 1 || keys[c.Field.Name()] || c.Column == "id" || c.Column == "created_at" || c.Column == "updated_at" || held.setsLater(c) {
			continue
		}
		omitted, ok := omission(pass, c, fields.Tag(c.Index[0]))
		if !ok {
			continue
		}
		omitted.Field = named.Obj().Name() + "." + c.Field.Name()
		if !hint.Editable(pass, named) {
			omitted.Tag = ""
		}
		site.Omitted = append(site.Omitted, omitted)
	}

	return site, len(site.Omitted) > 0
}

// omission describes the field of a column that a literal leaves out. It is false for a field
// that Create leaves out itself, and for one whose zero value may be a value of its own.
func omission(pass *analysis.Pass, c schema.ColumnField, tag string) (Omitted, bool) {
	db := reflect.StructTag(tag).Get("db")
	if slices.Contains(strings.Split(db, ",")[1:], "default") {
		return Omitted{}, false
	}
	t := types.Unalias(c.Field.Type())
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return Omitted{}, false
	}
	// A type with a Value method may write anything for its zero value.
	if value, _, _ := types.LookupFieldOrMethod(t, true, c.Field.Pkg(), "Value"); value != nil {
		return Omitted{}, false
	}
	omitted := Omitted{Column: c.Column, Tag: "`db:\"" + db + ",default\"`"}
	switch info := basic.Info(); {
	case info&types.IsBoolean != 0:
		omitted.Kind, omitted.Zero = types.IsBoolean, "false"
	case info&types.IsString != 0:
		omitted.Kind, omitted.Zero = types.IsString, `""`
	case info&(types.IsInteger|types.IsFloat) != 0:
		omitted.Kind, omitted.Zero = types.IsInteger, "0"
	default:
		return Omitted{}, false
	}
	if named, ok := t.(*types.Named); ok && meansZero(named) {
		return Omitted{}, false
	}

	return omitted, true
}

// meansZero reports whether the package of a type gives its zero value a name, as in
// const Member Role = 0, which leaving the field out may mean.
func meansZero(named *types.Named) bool {
	pkg := named.Obj().Pkg()
	if pkg == nil {
		return false
	}

	return slices.ContainsFunc(pkg.Scope().Names(), func(name string) bool {
		c, ok := pkg.Scope().Lookup(name).(*types.Const)
		if !ok || !types.Identical(c.Type(), named) {
			return false
		}
		switch v := c.Val(); v.Kind() {
		case constant.String:
			return constant.StringVal(v) == ""
		case constant.Bool:
			return !constant.BoolVal(v)
		default:
			return constant.Sign(v) == 0
		}
	})
}

// A holder is the variable that holds the model of a literal, with the function around the
// call, or nothing for a literal in the call itself.
type holder struct {
	info     *types.Info
	variable types.Object
	body     *ast.BlockStmt
	after    token.Pos
}

// setsLater reports whether the function may set the column once the row is created: it
// assigns the field, or names the column.
func (h holder) setsLater(c schema.ColumnField) (sets bool) {
	if h.body == nil {
		return false
	}
	ast.Inspect(h.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok && lhs.Pos() > h.after && h.info.Uses[sel.Sel] == c.Field && h.names(sel.X) {
					sets = true
				}
			}
		case *ast.BasicLit:
			value := h.info.Types[n].Value
			sets = sets || n.Pos() > h.after && value != nil && value.Kind() == constant.String && constant.StringVal(value) == c.Column
		}

		return !sets
	})

	return sets
}

func (h holder) names(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && h.variable != nil && h.info.Uses[id] == h.variable
}

// given gives the literal that holds all that the model of a call of model.Create has: one in
// the call itself, or that of a variable which nothing uses before the call.
func given(info *types.Info, expr *ast.CallExpr, stack []ast.Node) (*ast.CompositeLit, holder) {
	var body *ast.BlockStmt
	// The outermost function has every use of its variables.
	for _, n := range slices.Backward(stack) {
		switch f := n.(type) {
		case *ast.FuncDecl:
			body = f.Body
		case *ast.FuncLit:
			body = f.Body
		}
	}
	h := holder{info: info, body: body, after: expr.End()}
	e := ast.Unparen(expr.Args[1])
	if address, ok := e.(*ast.UnaryExpr); ok && address.Op == token.AND {
		e = ast.Unparen(address.X)
	}
	if literal, ok := e.(*ast.CompositeLit); ok {
		return literal, h
	}
	id, ok := e.(*ast.Ident)
	if !ok || body == nil {
		return nil, h
	}
	v, ok := info.Uses[id].(*types.Var)
	if !ok || v.Kind() != types.LocalVar {
		return nil, h
	}
	h.variable = v
	// The statement that declares the variable is in a block around the call, with no loop
	// or closure between them, which could run the call again with another value.
	var declared ast.Expr
	var end token.Pos
	for i, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			return nil, h
		case *ast.BlockStmt:
			for _, s := range n.List {
				if s.Pos() >= stack[i+1].Pos() {
					break
				}
				if value := declares(info, s, v); value != nil {
					declared, end = value, s.End()
				}
			}
		}
		if declared != nil {
			break
		}
	}
	if declared == nil {
		return nil, h
	}
	for used, object := range info.Uses {
		if object == v && used != id && used.Pos() >= end && used.Pos() < expr.Pos() {
			return nil, h
		}
	}
	if address, ok := ast.Unparen(declared).(*ast.UnaryExpr); ok && address.Op == token.AND {
		declared = address.X
	}
	literal, _ := ast.Unparen(declared).(*ast.CompositeLit)

	return literal, h
}

// declares gives the value that s declares v with, or nil.
func declares(info *types.Info, s ast.Stmt, v *types.Var) ast.Expr {
	switch s := s.(type) {
	case *ast.AssignStmt:
		if s.Tok == token.DEFINE && len(s.Lhs) == len(s.Rhs) {
			for i, lhs := range s.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && info.Defs[id] == v {
					return s.Rhs[i]
				}
			}
		}
	case *ast.DeclStmt:
		for _, spec := range s.Decl.(*ast.GenDecl).Specs {
			if value, ok := spec.(*ast.ValueSpec); ok && len(value.Names) == len(value.Values) {
				for i, name := range value.Names {
					if info.Defs[name] == v {
						return value.Values[i]
					}
				}
			}
		}
	}

	return nil
}
