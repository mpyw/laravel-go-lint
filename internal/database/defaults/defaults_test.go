package defaults

import (
	"bytes"
	"go/format"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestCheckIsTheFrameworks holds the types of a default, the words of the
// reports, and that nothing else decides them to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	var b bytes.Buffer
	for fn, fd := range framework.Declared(framework.Builders(t)[:1]) {
		if fn.FullName() == call.Column+".Default" {
			if err := format.Node(&b, token.NewFileSet(), fd.Body); err != nil {
				t.Fatal(err)
			}
		}
	}
	var taken []string
	for _, kind := range kinds {
		taken = append(taken, strings.TrimPrefix(types.Typ[kind].Name(), "untyped "))
	}
	got := strings.Join(strings.Fields(b.String()), " ")
	want := `{ switch v := value.(type) { case Expr: if len(v.Args) > 0 { ` +
		`c.blueprint.fail(fmt.Errorf("db: ` + argsFormat + `", c.name)) } ` +
		`case ` + strings.Join(taken, ", ") + `: default: ` +
		`c.blueprint.fail(fmt.Errorf("db: ` + strings.Replace(typeFormat, "is a %s", "is a %T", 1) + `", c.name, value)) } ` +
		`c.defaultValue = value return c }`
	if got != want {
		t.Errorf("Default is\n%s\nnot\n%s", got, want)
	}
}

// TestRawKeepsItsArguments holds what bound says of db.Raw to the framework's
// source: it keeps the arguments as they are unless one is an Expr.
func TestRawKeepsItsArguments(t *testing.T) {
	db := framework.Builders(t)[:1]
	got := map[string]string{}
	for fn, fd := range framework.Declared(db) {
		if fn.Signature().Recv() != nil {
			continue
		}
		var b bytes.Buffer
		if err := format.Node(&b, db[0].Fset, fd.Body); err != nil {
			t.Fatal(err)
		}
		got[fn.Name()] = b.String()
	}
	for name, start := range map[string]string{
		"Raw": "{\n\treturn expanded(sql, args)\n}",
		"expanded": `{
	sql, args, err := expand(sql, args)

	return Expr{SQL: sql, Args: args, err: err}
}`,
		"expand": `{
	if !hasExpr(args) {
		return sql, args, nil
	}
`,
		"hasExpr": `{
	for _, arg := range args {
		if _, ok := arg.(Expr); ok {
			return true
		}
	}

	return false
}`,
	} {
		if !strings.HasPrefix(got[name], start) {
			t.Errorf("%s is\n%s\nand doesn't start with\n%s", name, got[name], start)
		}
	}
}
