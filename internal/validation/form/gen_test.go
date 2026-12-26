//go:build leanmodel || schemaoracle

// The generator serves the tests of form.go alone, so it joins its
// namespace.
//
//declscope:namespace form

package form

import (
	"fmt"
	"go/types"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// The generator of forms that TestWalkAgreesWithLean,
// TestAuthorizeWalkAgreesWithLean, TestAuthorizeOnNilAgreesWithLean,
// TestBindWalkAgreesWithLean, and TestWalkAgreesWithTheFramework share. It writes
// a small package of struct types that hold one another, with a Sometimes in the
// wrong place now and then. Each test takes genPackages of them for each seed.

const (
	genPackages = 6
	genForms    = 10
	genGenerics = 2
	genGuarded  = 3
	genBounds   = 4
	genNils     = 3
)

// genDecls declares what the generated types use, besides one another.
const genDecls = `
type key string

type Tree []Tree

type Box[T any] struct {
	One   T
	Items []T
}

type Placed[T any] struct {
	Value validation.Sometimes[T]
}

type (
	Guard   struct{}
	Desk    struct{}
	Ignored struct{}
	guard   struct{}
	Wrapped struct{ Guard }
	wrapped struct{ *Desk }
	Plain   struct{}

	Filled struct{ *Desk }
	Copied struct{ *Desk }
	Bossed struct{ Ruled }

	Policy    interface{ Authorize(*web.Request) error }
	BadPolicy interface{ Authorize() error }
	policy    interface{ Authorize(*web.Request) error }

	Tokens []int
	tokens []int

	Hook   func()
	Parser func()
	Code   string
	Stamp  struct {
		Then Hook
		Name string "transform:\"trim\""
	}
)

// The types with a Rules method that a form embeds or holds.
type (
	hidden struct{ H int }
	deeper struct{ hidden }
	Shown  struct{ S int }
	labels []int
	Labels []string
	ruler  interface{ Rules() validation.Rules }
	Right  interface{ Rules() validation.Rules }
	Lists  interface{ Rules() []validation.Rule }
	Takes  interface{ Rules(int) validation.Rules }
	Asking interface {
		Rules(*web.Request) (validation.Rules, error)
	}
	Texted struct{ Value string }
	Zipped struct{ Shown }
	named  struct{ Rules int }
)

func (*hidden) Rules() validation.Rules { return validation.Rules{} }
func (*Shown) Rules() validation.Rules  { return validation.Rules{} }
func (labels) Rules() validation.Rules  { return validation.Rules{} }
func (Labels) Rules() validation.Rules  { return validation.Rules{} }
func (*Texted) Rules() validation.Rules { return validation.Rules{} }

func (*Texted) UnmarshalText([]byte) error { return nil }
func (*Zipped) UnmarshalText([]byte) error { return nil }

func (Guard) Authorize(*web.Request) error  { return nil }
func (*Desk) Authorize(*web.Request) error  { return nil }
func (Ignored) Authorize() error            { return nil }
func (guard) Authorize(*web.Request) error  { return nil }
func (Tokens) Authorize(*web.Request) error { return nil }
func (tokens) Authorize(*web.Request) error { return nil }

func (*Filled) Authorize(*web.Request) error { return nil }
func (Copied) Authorize(*web.Request) error  { return nil }

func (*Parser) UnmarshalText([]byte) error { return nil }
func (*Code) UnmarshalText([]byte) error   { return nil }
func (*Stamp) UnmarshalText([]byte) error  { return nil }
`

// genAuthorizers are the types with an Authorize method that a form embeds.
var genAuthorizers = []string{
	"Guard", "*Desk", "Ignored", "guard", "Wrapped", "wrapped", "Policy", "BadPolicy", "policy", "Tokens", "tokens",
}

// genRuled are the types with a Rules method, or a field of that name, that a
// form embeds.
var genRuled = []string{
	"hidden", "*hidden", "deeper", "Shown", "*Shown", "labels", "Labels", "ruler", "Right", "Lists", "Takes", "Asking", "named",
}

// genUnbound are the types that input can't bind to.
var genUnbound = []string{
	"func()", "Hook", "chan int", "complex64", "complex128", "uintptr", "unsafe.Pointer", "Policy", "interface{ Close() error }",
}

// genBound are types that it can, or that no walk goes into.
var genBound = []string{
	"string", "key", "int", "bool", "any", "[]byte", "time.Time", "Parser", "Code", "Stamp", "map[int]func()", "Box[string]",
	"*web.Upload", "[]*web.Upload", "web.Upload", "**web.Upload",
}

// A gen writes types to src. The struct types are named F0, F1, and so on,
// or f3 when unexported.
type gen struct {
	r      random.Rand
	src    strings.Builder
	names  []string
	shapes map[string]int
}

// genTyp writes a type. A type that a struct holds by value must be declared
// before it, at a place before limit. open is a type parameter that the
// type may use, or "".
func (g *gen) genTyp(limit int, byValue bool, depth int, open string) string {
	if depth > 0 && g.r.OneIn(25) {
		g.shapes["misplaced"]++
		return "validation.Sometimes[" + g.genTyp(limit, byValue, depth+1, open) + "]"
	}
	if open != "" && g.r.OneIn(5) {
		return open
	}
	inner := func(byValue bool) string {
		if depth > 3 {
			return "int"
		}
		return g.genTyp(limit, byValue, depth+1, open)
	}
	switch 15 - g.r.IntN(16) {
	case 0, 1:
		return "*" + inner(false)
	case 2, 3:
		return "[]" + inner(false)
	case 4:
		return "[2]" + inner(byValue)
	case 5:
		return "map[string]" + inner(false)
	case 6:
		return "map[key]" + inner(false)
	case 7:
		return "map[int]" + inner(false)
	case 8, 9:
		if limit > 0 {
			return g.names[g.r.IntN(limit)]
		}
	case 10:
		if !byValue {
			return g.names[g.r.IntN(len(g.names))]
		}
	case 11:
		return "Box[" + inner(byValue) + "]"
	case 12:
		return "Placed[" + inner(byValue) + "]"
	}

	if g.r.OneIn(80) {
		// Input can't be bound to it.
		return "func()"
	}

	return []string{"string", "int", "any", "time.Time", "[]byte"}[g.r.IntN(5)]
}

// genFields writes the fields of the struct type at place i.
func (g *gen) genFields(i int, open string) {
	used := map[string]bool{}
	embed := func(names ...string) {
		for _, name := range names {
			used[name] = true
			g.src.WriteString("\t" + name + "\n")
		}
	}
	switch {
	case i == 0:
		g.src.WriteString("\tE int\n")
	case i < 3:
		embed("F0")
	case g.r.OneIn(8):
		// The struct holds F0 twice at one depth, so E has two claims.
		g.shapes["embedded twice"]++
		embed("F1", "F2")
	}
	if g.r.OneIn(8) {
		g.shapes["embedded hidden"]++
		typ := genRuled[g.r.IntN(len(genRuled))]
		tag := ""
		if g.r.OneIn(3) {
			tag = []string{" `json:\"-\"`", " `json:\"ruled\"`"}[g.r.IntN(2)]
		}
		used[strings.TrimPrefix(typ, "*")] = true
		g.src.WriteString("\t" + typ + tag + "\n")
	}
	if g.r.OneIn(12) {
		g.shapes["text field"]++
		used["Text"] = true
		fmt.Fprintf(&g.src, "\tText %s\n", []string{"Texted", "*Texted", "[]Zipped", "validation.Sometimes[Texted]"}[g.r.IntN(4)])
	}
	for range 1 + g.r.IntN(5) {
		var name, typ string
		switch k := 11 - g.r.IntN(12); {
		case k < 2 && i > 0:
			typ = g.names[g.r.IntN(i)]
			name = typ
		case k == 2 && open == "":
			typ = g.names[g.r.IntN(len(g.names))]
			name, typ = typ, "*"+typ
		case k == 3 && g.r.OneIn(4):
			name, typ = "Sometimes", "validation.Sometimes[string]"
			g.shapes["embedded Sometimes"]++
		case k == 4 && g.r.OneIn(3):
			name, typ = "Ruled", "Ruled"
			g.shapes["embedded Ruled"]++
		default:
			name = []string{"A", "B", "C", "D", "a"}[g.r.IntN(5)]
			typ = g.genTyp(i, true, 0, open)
			if g.r.OneIn(4) {
				typ = "validation.Sometimes[" + g.genTyp(i, true, 1, open) + "]"
			}
			typ = name + " " + typ
		}
		if used[name] {
			continue
		}
		used[name] = true
		tag := ""
		switch 23 - g.r.IntN(24) {
		case 0:
			tag = " `json:\"-\"`"
		case 1, 2, 3:
			tag = fmt.Sprintf(" `json:%q`", []string{"A", "B", "x", "y,omitzero"}[g.r.IntN(4)])
		case 4:
			tag = " `json:\",omitzero\"`"
		case 5:
			if g.r.OneIn(3) {
				tag = fmt.Sprintf(" `json:%q`", []string{"a.b", "*"}[g.r.IntN(2)])
			}
		case 6:
			if g.r.OneIn(3) {
				tag = fmt.Sprintf(" `transform:%q`", []string{"lowercase", "title"}[g.r.IntN(2)])
			}
		}
		fmt.Fprintf(&g.src, "\t%s%s\n", typ, tag)
	}
}

// genMethods gives the struct type name the methods that the walks ask for,
// now and then.
func (g *gen) genMethods(name string) {
	switch 29 - g.r.IntN(30) {
	case 0, 1, 2:
		fmt.Fprintf(&g.src, "func (*%s) Rules() validation.Rules { return validation.Rules{} }\n\n", name)
	case 3:
		g.shapes["refused Rules"]++
		fmt.Fprintf(&g.src, "func (%s) Rules() []validation.Rule { return nil }\n\n", name)
	case 4:
		g.shapes["refused Rules"]++
		fmt.Fprintf(&g.src, "func (*%s) %s\n\n", name, []string{
			"Rules() (validation.Rules, error) { return validation.Rules{}, nil }",
			"Rules(...*web.Request) validation.Rules { return validation.Rules{} }",
			"Rules(*web.Request) validation.Rules { return validation.Rules{} }",
			"Rules() {}",
		}[g.r.IntN(4)])
	case 5:
		g.shapes["Rules of a request"]++
		fmt.Fprintf(&g.src, "func (*%s) Rules(*web.Request) (validation.Rules, error) { return validation.Rules{}, nil }\n\n", name)
	}
	if g.r.OneIn(20) {
		fmt.Fprintf(&g.src, "func (*%s) Authorize(*web.Request) error { return nil }\n\n", name)
	}
	if g.r.OneIn(12) {
		fmt.Fprintf(&g.src, "func (*%s) UnmarshalText([]byte) error { return nil }\n\n", name)
	}
}

// genGuard writes the form name, which may have an Authorize method, embed types
// with one, and hold one of them, or one of the earlier forms.
func (g *gen) genGuard(name string, earlier []string) {
	fmt.Fprintf(&g.src, "type %s struct {\n", name)
	for i, at := range g.r.Perm(len(genAuthorizers))[:g.r.IntN(3)] {
		tag := ""
		switch 7 - g.r.IntN(8) {
		case 0:
			tag = " `json:\"-\"`"
		case 1:
			tag = fmt.Sprintf(" `json:\"n%d\"`", i)
		}
		fmt.Fprintf(&g.src, "\t%s%s\n", genAuthorizers[at], tag)
	}
	if g.r.OneIn(3) {
		held := append([]string{"Guard", "[]*Desk", "map[string]Wrapped", "validation.Sometimes[Guard]", "[2]Ignored"}, earlier...)
		fmt.Fprintf(&g.src, "\tHeld %s\n", held[g.r.IntN(len(held))])
	}
	g.src.WriteString("}\n\n")
	switch 4 - g.r.IntN(5) {
	case 0:
		fmt.Fprintf(&g.src, "func (*%s) Authorize(*web.Request) error { return nil }\n\n", name)
	case 1:
		fmt.Fprintf(&g.src, "func (%s) %s\n\n", name, []string{
			"Authorize() error { return nil }",
			"Authorize(*web.Request) bool { return true }",
			"Authorize(...*web.Request) error { return nil }",
		}[g.r.IntN(3)])
	}
}

// genBinds writes the form name, whose fields may have a type that input can't
// bind to, or a transform tag. It may embed or hold one of the earlier forms.
// The first one has neither, and embeds a pointer that is nil.
func (g *gen) genBinds(name string, i int, earlier []string) {
	fmt.Fprintf(&g.src, "type %s struct {\n", name)
	if i == 0 {
		g.src.WriteString("\t*Desk\n}\n\n")
		return
	}
	if len(earlier) > 0 && g.r.OneIn(4) {
		inner := earlier[g.r.IntN(len(earlier))]
		g.src.WriteString([]string{"\t" + inner, "\t*" + inner, "\tHeld []" + inner}[g.r.IntN(3)] + "\n")
	}
	wraps := []string{"%s", "%s", "*%s", "**%s", "[]%s", "[2]%s", "map[string]%s", "map[key][]%s", "map[int]%s", "validation.Sometimes[%s]", "validation.Sometimes[[]*%s]"}
	for k := range 1 + g.r.IntN(3) {
		typ := genBound[g.r.IntN(len(genBound))]
		if g.r.OneIn(3) {
			typ = genUnbound[g.r.IntN(len(genUnbound))]
		}
		tag := ""
		switch 8 - g.r.IntN(9) {
		case 0:
			tag = " `json:\"-\" transform:\"trim\"`"
		case 1:
			tag = fmt.Sprintf(" `json:\"%s%d\"`", name, k)
		case 2:
			tag = " `transform:\"trim\"`"
		case 3, 4:
			tag = " `transform:\"lowercase\"`"
		case 5:
			// Text, in most places that it can be in.
			typ, tag = []string{"string", "key"}[g.r.IntN(2)], " `transform:\"uppercase\"`"
		}
		fmt.Fprintf(&g.src, "\t%sField%d %s%s\n", name, k, fmt.Sprintf(wraps[g.r.IntN(len(wraps))], typ), tag)
	}
	g.src.WriteString("}\n\n")
}

// genNil writes the form name, which may have an Authorize method of either
// receiver, and embeds types that the framework runs one of, by value and by
// pointers, which are nil. One of these may be one of the earlier forms.
func (g *gen) genNil(name string, earlier []string) {
	fmt.Fprintf(&g.src, "type %s struct {\n", name)
	types := append([]string{"Policy", "Guard", "Desk", "Wrapped", "Plain", "Filled", "Copied"}, earlier...)
	for _, at := range g.r.Perm(len(types))[:1+g.r.IntN(3)] {
		typ := types[at]
		if typ != "Policy" && g.r.OneIn(4) {
			typ = "*" + typ
		}
		tag := ""
		if g.r.OneIn(5) {
			tag = " `json:\"-\"`"
		}
		fmt.Fprintf(&g.src, "\t%s%s\n", typ, tag)
	}
	g.src.WriteString("}\n\n")
	if g.r.OneIn(3) {
		receiver := []string{"", "*"}[g.r.IntN(2)] + name
		fmt.Fprintf(&g.src, "func (%s) Authorize(*web.Request) error { return nil }\n\n", receiver)
	}
}

// A genForm is a form's type, and the type that gives it to the framework,
// which for a generic one is an instance.
type genForm struct {
	name, instance string
	// loops is whether checkSchema never ends on it.
	loops bool
}

// A genPackage is the source of a package of forms.
type genPackage struct {
	src   string
	forms []genForm
}

// GoString is all that a failure needs.
func (p genPackage) GoString() string { return p.src }

// genFormsOf writes a package of forms, and counts its rare shapes.
func genFormsOf(r random.Rand, shapes map[string]int) genPackage {
	g := &gen{r: r, shapes: shapes}
	for i := range genForms {
		name := fmt.Sprintf("F%d", i)
		if i%5 == 4 {
			name = fmt.Sprintf("f%d", i)
		}
		g.names = append(g.names, name)
	}
	g.src.WriteString("package forms\n\nimport (\n\t\"time\"\n\t\"unsafe\"\n\n\t\"go.laravel.com/validation\"\n\t\"go.laravel.com/web\"\n)\n\nvar (\n\t_ time.Time\n\t_ *web.Request\n\t_ unsafe.Pointer\n)\n" + genDecls)
	g.src.WriteString("\n// Ruled isn't a struct.\ntype Ruled []int\n\nfunc (Ruled) Rules() validation.Rules { return validation.Rules{} }\n\n")
	var forms []genForm
	for i, name := range g.names {
		fmt.Fprintf(&g.src, "type %s struct {\n", name)
		g.genFields(i, "")
		g.src.WriteString("}\n\n")
		g.genMethods(name)
		forms = append(forms, genForm{name, name, false})
	}
	for i := range genGenerics {
		name := fmt.Sprintf("G%d", i)
		fmt.Fprintf(&g.src, "type %s[T any] struct {\n", name)
		g.genFields(genForms, "T")
		g.src.WriteString("}\n\n")
		arg := []string{"int", "validation.Sometimes[bool]", g.names[g.r.IntN(genForms)]}[g.r.IntN(3)]
		forms = append(forms, genForm{name, name + "[" + arg + "]", false})
	}
	g.src.WriteString("type T0 struct {\n\tTree Tree\n")
	g.genFields(genForms, "")
	g.src.WriteString("}\n\n")
	forms = append(forms, genForm{"T0", "T0", true})
	// A name with path syntax is rare in the fields above, and another problem
	// often comes first.
	dotted := []string{"\tDotted string `json:\"dotted.name\"`\n", ""}
	first := g.r.IntN(2)
	g.src.WriteString("type D0 struct {\n" + dotted[first])
	g.genFields(genForms, "")
	g.src.WriteString(dotted[1-first] + "}\n\n")
	forms = append(forms, genForm{"D0", "D0", false})
	// So is each way to have an Authorize method.
	var guarded []string
	for i := range genGuarded {
		name := fmt.Sprintf("A%d", i)
		g.genGuard(name, guarded)
		guarded = append(guarded, name)
		forms = append(forms, genForm{name, name, false})
	}
	// And each type that input can't bind to.
	var bound []string
	for i := range genBounds {
		name := fmt.Sprintf("B%d", i)
		g.genBinds(name, i, bound)
		bound = append(bound, name)
		forms = append(forms, genForm{name, name, false})
	}
	// And each way to an Authorize method that runs on nil. Filled and Copied each
	// have a method that runs before it. Bossed embeds a type whose Rules method the
	// framework can't call.
	for _, name := range []string{"Filled", "Copied", "Bossed"} {
		forms = append(forms, genForm{name, name, false})
	}
	var nils []string
	for i := range genNils {
		name := fmt.Sprintf("N%d", i)
		g.genNil(name, nils)
		nils = append(nils, name)
		forms = append(forms, genForm{name, name, false})
	}

	return genPackage{g.src.String(), forms}
}

// genImports loads what the forms import.
func genImports(t *testing.T) generated.Imports {
	t.Helper()

	return generated.Load(t, "time", "go.laravel.com/validation", "go.laravel.com/web")
}

// types gives the type of each form.
func (p genPackage) types(t rapid.TB, imports generated.Imports) []types.Type {
	t.Helper()
	scope := imports.Check(t, "example.com/app/forms", p.src).Types.Scope()
	out := make([]types.Type, len(p.forms))
	for i, f := range p.forms {
		out[i] = scope.Lookup(f.name).Type()
	}

	return out
}

// genFloor fails the test when a kind of outcome or of field came up less
// than once for each seed on average, since the test would then compare less
// than it claims.
func genFloor(t *testing.T, seeds int, counts map[string]int, kinds ...string) {
	t.Helper()
	t.Logf("generated: %v", counts)
	for _, k := range kinds {
		if counts[k] < seeds {
			t.Errorf("the generator gave only %d of %q: %v", counts[k], k, counts)
		}
	}
}
