package blueprint

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// foreignKey is the receiver of db.ForeignKey's methods.
const foreignKey = "(*go.laravel.com/db.ForeignKey)"

// sources gives the body of each function that db declares on one line, by the
// function's full name.
func sources(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for fn, fd := range framework.Declared(framework.Builders(t)[:1]) {
		var b bytes.Buffer
		if err := format.Node(&b, token.NewFileSet(), fd.Body); err != nil {
			t.Fatal(err)
		}
		out[fn.FullName()] = strings.Join(strings.Fields(b.String()), " ")
	}

	return out
}

// TestCallsAreTheFrameworks holds the words of the reports, and what decides
// them, to the framework's source.
func TestCallsAreTheFrameworks(t *testing.T) {
	got := sources(t)
	for name, want := range map[string]string{
		call.Blueprint + ".Enum": `{ if len(values) == 0 { b.fail(fmt.Errorf("db: ` + enumFormat + `", name)) } ` +
			`c := b.column(enumColumn, name) c.values = values return c }`,
		call.Blueprint + ".index": `{ if len(columns) == 0 { b.fail(fmt.Errorf("db: ` + indexFormat + `", b.table)) } ` +
			`index := &Index{kind: kind, columns: columns, name: indexName(b.table, kind.String(), columns)} ` +
			`b.add(&schemaCommand{kind: addIndex, index: index}) return index }`,
		call.Blueprint + ".Foreign": `{ fk := &ForeignKey{columns: columns, name: indexName(b.table, "foreign", columns)} ` +
			`b.add(&schemaCommand{kind: addForeign, foreign: fk}) return fk }`,
		"go.laravel.com/db.indexName": `{ name := strings.ToLower(table + "_" + strings.Join(columns, "_") + "_" + kind) ` +
			`return strings.NewReplacer("-", "_", ".", "_").Replace(name) }`,
		call.Blueprint + ".fail": `{ if b.err == nil { b.err = err } }`,
		call.Column + ".Fixed": `{ if c.kind != binaryColumn { c.blueprint.fail(fmt.Errorf("db: ` + fixedFormat + `", c.name)) } ` +
			`c.fixed = true return c }`,
		call.Column + ".Change": `{ if c.blueprint.creating { c.blueprint.fail(fmt.Errorf("db: ` + changeFormat + `", c.name)) } ` +
			`c.change = true for _, command := range c.blueprint.commands { if command.column == c { command.kind = changeColumn } } return c }`,
		call.SchemaBuilder + ".blueprint": `{ if s.db.err != nil { return nil, s.db.err } ` +
			`b := &Blueprint{table: table, dialect: s.db.dialect, creating: creating, timePrecision: s.db.digits} ` +
			`define(b) return b, b.finish() }`,
		call.Column + ".After": `{ c.after = column return c }`,
		call.Column + ".First": `{ c.first = true return c }`,
		foreignKey + ".Name":   `{ f.name = name return f }`,
	} {
		if got[name] != want {
			t.Errorf("%s is\n%s\nnot\n%s", name, got[name], want)
		}
	}
	for name, start := range map[string]string{
		call.SchemaBuilder + ".Create": `{ b, err := s.blueprint(table, true, define) if err != nil { return err } `,
		call.SchemaBuilder + ".Alter":  `{ b, err := s.blueprint(table, false, define) if err != nil { return err } `,
		call.Blueprint + ".After":      `{ start := len(b.commands) add(b) `,
	} {
		if !strings.HasPrefix(got[name], start) {
			t.Errorf("%s is\n%s\nand doesn't start with\n%s", name, got[name], start)
		}
	}
	end := `for _, command := range b.commands { if command.kind == addForeign && command.foreign.on == "" { ` +
		`b.fail(fmt.Errorf("db: ` + foreignFormat + `", command.foreign.name)) } } return b.err }`
	if finish := got[call.Blueprint+".finish"]; !strings.HasSuffix(finish, end) {
		t.Errorf("finish is\n%s\nand doesn't end with\n%s", finish, end)
	}
}

// TestFailuresAreKnown holds the functions of db that make a blueprint fail to
// those that dbmigrate reports, and those that fail in other words on some
// databases, so that one that an upgrade adds fails the test.
func TestFailuresAreKnown(t *testing.T) {
	var got []string
	for name, body := range sources(t) {
		if strings.Contains(body, ".fail(") && (strings.HasPrefix(name, call.Blueprint) || strings.HasPrefix(name, call.Column)) {
			got = append(got, name)
		}
	}
	slices.Sort(got)
	want := []string{
		call.Blueprint + ".Enum", call.Blueprint + ".FullText", call.Blueprint + ".Set", call.Blueprint + ".SpatialIndex",
		call.Blueprint + ".Vector", call.Blueprint + ".VectorIndex", call.Blueprint + ".finish", call.Blueprint + ".index",
		call.Column + ".Change", call.Column + ".Default", call.Column + ".Fixed",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the functions that make a blueprint fail are\n%v\nnot\n%v", got, want)
	}
}

// TestIndexesAreTheFrameworks holds indexes to the framework's source: the
// methods that do nothing but hand their columns to index.
func TestIndexesAreTheFrameworks(t *testing.T) {
	for name, body := range sources(t) {
		method, ok := strings.CutPrefix(name, call.Blueprint+".")
		if !ok || !ast.IsExported(method) {
			continue
		}
		hands := strings.HasPrefix(body, "{ return b.index(") && strings.HasSuffix(body, "Index, columns) }")
		if hands != indexes[method] {
			t.Errorf("%s hands its columns to index: %t, but indexes says %t", method, hands, indexes[method])
		}
	}
}

// TestBinaryIsTheFrameworks holds the one method that adds a column for Fixed
// to the framework's source.
func TestBinaryIsTheFrameworks(t *testing.T) {
	for name, body := range sources(t) {
		if adds := strings.Contains(body, "column(binaryColumn"); adds != (name == call.Blueprint+".Binary") {
			t.Errorf("%s adds a Binary column: %t", name, adds)
		}
	}
}

// TestForeignKeysAreTheFrameworks holds how unreferenced reads a chain to the
// framework's source: each exported method of db.ForeignKey returns its own
// key, and References is the only function that sets its table.
func TestForeignKeysAreTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[:1]
	info := db[0].TypesInfo
	var set []string
	methods := 0
	for fn, fd := range framework.Declared(db) {
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for _, left := range assign.Lhs {
				sel, ok := left.(*ast.SelectorExpr)
				if ok && sel.Sel.Name == "on" && strings.HasSuffix(info.TypeOf(sel.X).String(), "db.ForeignKey") {
					set = append(set, fn.FullName())
				}
			}

			return true
		})
		if !strings.HasPrefix(fn.FullName(), foreignKey+".") {
			continue
		}
		methods++
		own := info.Defs[fd.Recv.List[0].Names[0]]
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if r, ok := n.(*ast.ReturnStmt); ok && !returns(info, r.Results[0], own) {
				t.Errorf("%s returns %s, not its own key", fn.Name(), types.ExprString(r.Results[0]))
			}

			return true
		})
	}
	if methods == 0 {
		t.Error("db.ForeignKey has no methods")
	}
	if want := []string{foreignKey + ".References"}; !slices.Equal(set, want) {
		t.Errorf("a foreign key's table is set by %v, not %v", set, want)
	}
}

// returns reports whether e is own, or a call of another method of own.
func returns(info *types.Info, e ast.Expr, own types.Object) bool {
	if c, ok := e.(*ast.CallExpr); ok {
		callee := typeutil.StaticCallee(info, c)
		if callee == nil || !strings.HasPrefix(callee.FullName(), foreignKey+".") {
			return false
		}
		e = c.Fun.(*ast.SelectorExpr).X
	}
	id, ok := e.(*ast.Ident)

	return ok && info.Uses[id] == own
}
