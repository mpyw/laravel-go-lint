// Package rules reads the rules that a call gives with a form, and reports
// what validation.For panics on among them: a field pointer that isn't of a
// field that input can name, and a rule.Each on a field that holds no items,
// such as a string. It also reports a database rule, such as rule.Exists, on
// a field that the rule can't compare with a column, such as a list, and an
// upload rule, such as rule.Image, on a list, both of which fail for every
// value, and a rule.Distinct outside rule.Each, which never fails. The last are a
// date rule, such as rule.After, on a field without a date that it can read or
// compare, and a size rule, such as rule.Max, on a field without a size, or on
// two fields that are measured by different things, both of which fail for every
// value too. It reports a rule that reads text, such as rule.Email, or a list,
// such as rule.Contains, on a field that holds neither, a comparison of a field
// with itself, and a rule.Password that no password passes. Line numbers are those of go.laravel.com v0.7.0.
//
//declscope:core
package rules

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/argument"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

const (
	request   = "(*go.laravel.com/web.Request)."
	rulePath  = "go.laravel.com/validation/rule"
	modelPath = "go.laravel.com/model"
)

// targets are the exported functions that hand the rules they are given to
// forTarget (validation/for.go:52), and the place of the form in the
// arguments. The rules of each field follow it. TestTargetsAreTheFrameworks
// reads the framework's source for them.
var targets = map[string]int{
	"go.laravel.com/validation.For":      0,
	"go.laravel.com/validation.Validate": 1,
	request + "ValidateInto":             0,
	request + "ValidateIntoBag":          1,
	request + "QueryInto":                0,
}

// comparisons are the functions of package rule that take a pointer to
// another field, which validation.For looks up as it does the field's own
// (validation/for.go:105). TestComparisonsAreTheFrameworks reads the
// framework's source for them.
//
//declscope:shared // date.go asks whether a rule compares its field with another
var comparisons = map[string]bool{
	"After":         true,
	"AfterOrEqual":  true,
	"Before":        true,
	"BeforeOrEqual": true,
	"DateEquals":    true,
	"Different":     true,
	"GT":            true,
	"GTE":           true,
	"LT":            true,
	"LTE":           true,
	"Same":          true,
}

// fileRules are the functions and variables of package rule that check an
// upload. TestFileRulesAreTheFrameworks reads the framework's source for them.
var fileRules = map[string]bool{
	"Extensions": true,
	"File":       true,
	"Image":      true,
	"Mimes":      true,
}

// copies are the methods that return a copy of what they are called on, with
// the same field pointer and rules, or for a database rule the same table and
// column. None changes the value that a database rule compares, so a chain of
// them is read as the call that it starts with. TestCopiesAreTheFrameworks
// reads the framework's source for them.
var copies = map[string]bool{
	"(" + rulePath + ".Check).Message":             true,
	"(" + rulePath + ".EachRule).Invalid":          true,
	"(" + rulePath + ".EachRule).Label":            true,
	"(" + rulePath + ".ExistsRule).Message":        true,
	"(" + rulePath + ".ExistsRule).Where":          true,
	"(" + rulePath + ".ExistsRule).WhereGroup":     true,
	"(" + rulePath + ".FieldRules).Invalid":        true,
	"(" + rulePath + ".FieldRules).Label":          true,
	"(" + rulePath + ".PasswordRule).Letters":      true,
	"(" + rulePath + ".PasswordRule).Max":          true,
	"(" + rulePath + ".PasswordRule).Message":      true,
	"(" + rulePath + ".PasswordRule).Min":          true,
	"(" + rulePath + ".PasswordRule).MixedCase":    true,
	"(" + rulePath + ".PasswordRule).Numbers":      true,
	"(" + rulePath + ".PasswordRule).Symbols":      true,
	"(" + rulePath + ".UniqueRule).Ignore":         true,
	"(" + rulePath + ".UniqueRule).IgnoreCase":     true,
	"(" + rulePath + ".UniqueRule).Message":        true,
	"(" + rulePath + ".UniqueRule).Where":          true,
	"(" + rulePath + ".UniqueRule).WhereGroup":     true,
	"(" + modelPath + ".ExistsRule[T]).Message":    true,
	"(" + modelPath + ".ExistsRule[T]).Where":      true,
	"(" + modelPath + ".ExistsRule[T]).WhereGroup": true,
	"(" + modelPath + ".UniqueRule[T]).Ignore":     true,
	"(" + modelPath + ".UniqueRule[T]).IgnoreCase": true,
	"(" + modelPath + ".UniqueRule[T]).Message":    true,
	"(" + modelPath + ".UniqueRule[T]).Where":      true,
	"(" + modelPath + ".UniqueRule[T]).WhereGroup": true,
}

// Run reports each field pointer and each rule.Each, written in a call that
// takes a form's rules, that the framework is known to refuse, each database,
// upload, date, size, text, or list rule there that is known to fail for every value,
// each comparison of a field with itself, and each rule.Distinct there that is
// known never to fail.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		target := fn.Origin().FullName()
		at, ok := targets[target]
		args := entry.Args(pass.TypesInfo, call)
		if !ok || at >= len(args) {
			return
		}
		// A query string has no uploads, and validation.Validate gives a rule
		// the *web.Upload of the form, which isn't a validation.File.
		c := check{pass: pass, uploads: target != request+"QueryInto" && target != "go.laravel.com/validation.Validate"}
		if !c.readTarget(args[at]) {
			return
		}
		for _, arg := range args[at+1:] {
			if name, field := c.built(arg); name == "Field" {
				c.rules(field.Args[1:], c.pointer(field.Args[0], c.standAlone(field.Args[1:])))
			}
		}
	})
}

// A check is of the rules given with one form.
//
//declscope:shared // every file of a kind of rule has a method of it
type check struct {
	pass *analysis.Pass
	form form.Target
	// uploads is whether the call may give the rules a request's uploads.
	//
	//declscope:private
	uploads bool
}

// readTarget reads the pointer to the form. It reports false when the form's
// type isn't known, or isn't a struct.
func (c *check) readTarget(e ast.Expr) bool {
	pointer, ok := c.pass.TypesInfo.TypeOf(e).Underlying().(*types.Pointer)
	if !ok {
		return false
	}
	x := addressed(e)
	if x != nil {
		e = x
	}
	root, index := c.place(e)
	if len(index) > 0 {
		// The form is a part of the variable.
		root = nil
	}
	c.form = form.Target{Var: root, Value: root != nil && x != nil, Type: pointer.Elem()}
	_, isStruct := c.form.Type.Underlying().(*types.Struct)

	return isStruct
}

// place reads a chain of fields, such as f.Address.City: the variable that it
// starts from, and the way to the last field, through the embedded structs
// that the source leaves out. The variable is nil for any other expression,
// and for none.
func (c *check) place(e ast.Expr) (*types.Var, []int) {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := c.pass.TypesInfo.Uses[e].(*types.Var)
		return v, nil
	case *ast.SelectorExpr:
		if sel := c.pass.TypesInfo.Selections[e]; sel != nil {
			root, index := c.place(e.X)
			return root, slices.Concat(index, sel.Index())
		}
	}

	return nil, nil
}

// pointer checks a field pointer, and returns the field when the framework is
// known to take the pointer, and nil otherwise. movable is whether the rules of the
// field can go to a Rules method of another struct.
func (c *check) pointer(e ast.Expr, movable bool) *form.Field {
	root, index := c.place(addressed(e))
	if root == nil {
		return nil
	}
	field, refusal, pointed := c.form.Lookup(c.pass.TypesSizes, root, index)
	if refusal != "" {
		if pointed != nil && movable {
			refusal = hint.Add(refusal, rulesHint(c.pass, pointed))
		}
		c.pass.ReportRangef(e, "%s", refusal)
	}

	return field
}

// rules mirrors addFieldRules (validation/for.go:84), of the rules that the
// source gives to field, which is nil when it isn't known. The framework
// panics at the first mistake. Each of the others is one that it panics on
// once that is fixed.
func (c *check) rules(list []ast.Expr, field *form.Field) {
	beside := c.dateText(list)
	for _, e := range list {
		switch name, call := c.built(e); name {
		case "When":
			// The rules are dropped when the condition is false.
			if cond := c.pass.TypesInfo.Types[call.Args[0]].Value; cond == nil || constant.BoolVal(cond) {
				c.rules(call.Args[1:], field)
			}
		case "Message":
			// Message keeps the rule, and wraps those inside an Each or a When.
			c.rules(call.Args[:1], field)
		case "Each":
			// Whether the framework gets to the rules inside depends on the field.
			if field == nil {
				continue
			}
			item, refused := form.Item(field.Type)
			if !refused {
				c.rules(call.Args, &form.Field{Path: field.Path + ".*", Type: item, Var: field.Var})
				continue
			}
			if words := schema.TypeWords("rule.Each on %s.%s requires a slice, array, or map field, not %s", c.form.Type, field.Path, field.Type); words != "" {
				c.pass.ReportRangef(call, "%s", hint.Add(words, keysHint(field.Type)))
			}
		case "Exists", "Unique":
			c.database("rule."+name, call, field)
		case "model.Exists", "model.Unique":
			c.database(name, call, field)
		case "Password":
			if words := argument.PasswordBounds(c.pass.TypesInfo, e); words != "" {
				c.pass.ReportRangef(e, "%s", words)
			}
			c.password(e, field)
		case "Distinct":
			c.distinct(e, field)
		default:
			var other, limit *form.Field
			if comparisons[name] {
				other = c.pointer(call.Args[0], false)
				if c.itself(name, e, field, other) {
					continue
				}
				limit = c.dateLimit(call.Args[0], other)
			}
			c.date(name, e, field, limit, beside)
			c.text(name, e, field)
			c.collection(name, e, field)
			if fileRules[name] {
				c.upload(name, e, field)
			}
			c.size(name, e, field, other)
		}
	}
}

// database reports the database rule that call builds when the framework never
// compares the value of field with a column (validation/rule/database.go:206,
// model/rule.go:279). It isn't checked for a value that is missing or null, and
// fails for any other, an empty list too.
func (c *check) database(name string, call *ast.CallExpr, field *form.Field) {
	if field == nil {
		return
	}
	if ok, known := form.Compares(field.Type); ok || !known {
		return
	}
	fix := ""
	if holdsValues(field.Type) {
		fix = eachFix
		if name == "model.Unique" && len(call.Args) == 0 {
			// The rule takes the column from the last part of the element's
			// path, which is its index or key (model/rule.go:327).
			fix += ", and name the column"
		}
	}
	format := "%s on %s.%s fails for every value" + because("it can't compare %s with a column", fix)
	if !inEach(field) && form.HasComparedField(field.Type) {
		format = "%s on %s.%s fails for every value, since it can't compare a struct with a column: " +
			"give the rule to a field of %s"
	}
	if words := schema.TypeWords(format, name, c.form.Type, field.Path, field.Type); words != "" {
		c.pass.ReportRangef(call, "%s", words)
	}
}

// distinct reports e, a rule.Distinct, when no rule.Each is around it. The rule
// fails when the pattern of its field names another field with the same value
// (validation/field.go:700), and only the * of a rule.Each names more than one
// (validation/paths.go:223). For takes no field of a form whose text isn't known.
func (c *check) distinct(e ast.Expr, field *form.Field) {
	if field == nil || inEach(field) {
		return
	}
	format := "rule.Distinct on %s.%s never fails, since it compares values only inside rule.Each"
	if holdsValues(field.Type) {
		format += ": " + eachFix
	}
	c.pass.ReportRangef(e, format, schema.TypeString(c.form.Type), field.Path)
}

// upload reports e, the rule of that name, which fails for any value but one
// upload (validation/rule/file.go:55), when field never has one. It isn't
// checked for a value that is missing or null.
func (c *check) upload(name string, e ast.Expr, field *form.Field) {
	if field == nil || !form.NeverUpload(field.Type) {
		return
	}
	fix := ""
	if c.uploads && !inEach(field) && form.HoldsUploads(field.Type) {
		fix = eachFix
	}
	if c.uploads && !inEach(field) && form.ListsUploads(field.Type) && c.declares(field) {
		fix = "declare the field as []*web.Upload, and put the rule in rule.Each"
		if array, ok := field.Type.Underlying().(*types.Array); ok {
			// The array has room for no more, and a request may give it fewer.
			fix += fmt.Sprintf(", beside a rule.Max(%d)", array.Len())
		}
	}
	format := "rule.%s on %s.%s fails for every value" + because("it checks one upload, not %s", fix)
	if words := schema.TypeWords(format, name, c.form.Type, field.Path, field.Type); words != "" {
		c.pass.ReportRangef(e, "%s", words)
	}
}

// eachFix is the fix of a report on a rule that each element of the field can have.
//
//declscope:shared // date.go and text.go give it for their rules
const eachFix = "put it in rule.Each"

// because ends a report with its reason, a format, and with what to change, plain text, when
// that is certain.
//
//declscope:shared // date.go, password.go, size.go, and text.go end a report with it
func because(reason, fix string) string {
	if fix == "" {
		return ", since " + reason
	}

	return ", since " + reason + ": " + strings.ReplaceAll(fix, "%", "%%")
}

// article is t after "a" or "an", as an argument of schema.TypeWords. It is t itself when
// the text of t isn't known, for which there is no report.
//
//declscope:shared // date.go, password.go, and size.go name types with it
func article(t types.Type) any {
	if name := schema.TypeWords("%s", t); name != "" {
		return typename.WithArticle(name)
	}

	return t
}

// declares reports whether the user can change the type that field, or the one that it is
// an item of, is declared with. That of a generic form may be a type parameter.
//
//declscope:shared // date.go, password.go, and size.go ask it before they give a fix
func (c *check) declares(field *form.Field) bool {
	return hint.Ours(c.pass, field.Var.Pkg()) && types.Identical(field.Var.Type(), field.Var.Origin().Type())
}

// standAlone reports whether the rules mean the same in another function: none names what
// a function declares, such as the form.
func (c *check) standAlone(rules []ast.Expr) bool {
	alone := true
	for _, e := range rules {
		ast.Inspect(e, func(n ast.Node) bool {
			id, _ := n.(*ast.Ident)
			obj := c.pass.TypesInfo.Uses[id]
			// A field and a method have no scope, and a package's name has its file's.
			if _, imported := obj.(*types.PkgName); obj != nil && !imported && obj.Pkg() != nil && obj.Parent() != nil && obj.Parent() != obj.Pkg().Scope() {
				alone = false
			}

			return alone
		})
	}

	return alone
}

// rulesHint says how to define rules on t, the struct that a field of the form points to,
// or is empty when the user can't, or when t has rules already.
func rulesHint(pass *analysis.Pass, t types.Type) string {
	if !form.TakesRules(t) {
		return ""
	}
	if st, ok := types.Unalias(t).(*types.Struct); ok && hint.Ours(pass, st.Field(0).Pkg()) {
		return "declare that struct as a type, with a Rules method that gives these rules"
	}
	if hint.Editable(pass, t) {
		return schema.TypeWords("give %s a Rules method with these rules", t)
	}

	return ""
}

// keysHint says which maps rule.Each takes, when t, which it refuses, is another map.
func keysHint(t types.Type) string {
	keyed := form.StringKeyed(t)
	if keyed == nil {
		return ""
	}

	return "rule.Each takes only a map with string keys, such as " + types.TypeString(keyed, (*types.Package).Name)
}

// inEach reports whether field is the items of another, which a rule.Each
// gives its rules to. A part of the path that is a * is one that the rule.Each
// added, since For refuses a field with that name or with a dot in its name
// (validation/for.go:215). It takes a name such as a*b.
//
//declscope:shared // password.go asks it before it gives a fix
func inEach(field *form.Field) bool { return slices.Contains(strings.Split(field.Path, "."), "*") }

// holdsValues reports whether rule.Each takes a field of type t, and gives its
// rules values that a database rule and rule.Distinct are known to compare.
func holdsValues(t types.Type) bool {
	item, _ := form.Item(t)
	ok, _ := form.Compares(item)

	return ok && !isByte(item)
}

// isByte reports whether t is a byte, whose list is one value to its user, such
// as a hash or a json.RawMessage. A rule on each byte is no fix for that.
//
//declscope:shared // text.go gives no fix for a list of bytes either
func isByte(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Kind() == types.Uint8
}

// built returns the name and the call of the function of package rule or
// model that builds e, with the package's name for model's, the name alone of a
// rule that is a variable of package rule, such as rule.Distinct, or "" when
// another expression gives e.
//
//declscope:shared // date.go reads the argument of a rule with it
func (c *check) built(e ast.Expr) (string, *ast.CallExpr) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return c.ready(ast.Unparen(e)), nil
	}
	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn == nil {
		return "", nil
	}
	full := fn.Origin().FullName()
	if copies[full] {
		return c.built(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	}
	if name, ok := strings.CutPrefix(full, rulePath+"."); ok {
		return name, call
	}
	if name, ok := strings.CutPrefix(full, modelPath+"."); ok {
		return "model." + name, call
	}

	return "", nil
}

// ready returns the name of the variable of package rule that e is, or "" for
// another expression.
func (c *check) ready(e ast.Expr) string {
	if sel, ok := e.(*ast.SelectorExpr); ok {
		e = sel.Sel
	}
	id, _ := e.(*ast.Ident)
	v, ok := c.pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || v.Pkg().Path() != rulePath {
		return ""
	}

	return v.Name()
}

// addressed returns x when e is &x, and nil otherwise.
func addressed(e ast.Expr) ast.Expr {
	if u, ok := ast.Unparen(e).(*ast.UnaryExpr); ok && u.Op == token.AND {
		return u.X
	}

	return nil
}
