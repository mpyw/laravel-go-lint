//declscope:core // the tests are one harness, which builder_test.go runs
package builder

import (
	"fmt"
	"go/format"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"

	"github.com/mpyw/laravel-go-lint/internal/auth/enforce"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// harmless are the effects that change nothing that a program can see, by the
// function that has them, with what a person found in its source. Everything else
// that the function does, and what it calls, is still read.
var harmless = map[string]map[string]string{
	"go.laravel.com/model.schemaFor": {
		"calls (*sync.Map).Load":        "it keeps what it read of a type",
		"calls (*sync.Map).LoadOrStore": "it keeps what it read of a type",
	},
	"go.laravel.com/model.readSchema": {
		everything: "it reads a type, and asks an empty model for the name of its table",
	},
	"go.laravel.com/db.Fields": {
		"calls (*sync.Map).Load":        "it keeps what it read of a type",
		"calls (*sync.Map).LoadOrStore": "it keeps what it read of a type",
	},
	"(go.laravel.com/db.Field).Value": {
		everything: "it reads a field, and puts an empty struct where an embedded pointer on the way is nil",
	},
	"(*go.laravel.com/model.relation).rows": {
		everything: "it makes a query, with the scope of the relationship, a method that returns one",
	},
	"(go.laravel.com/model.embed).columns": {
		"calls (reflect.Value).Set": "it fills its copy",
	},
	"go.laravel.com/str.inflect": {
		"calls go.laravel.com/str.pluralizer":                    "it makes the client once",
		"calls (*github.com/gertd/go-pluralize.Client).Plural":   "it reads the client's rules",
		"calls (*github.com/gertd/go-pluralize.Client).Singular": "it reads the client's rules",
	},
	"go.laravel.com/db.connection": {
		"calls (go.laravel.com/db.application).DB": "it gives the application's connection",
	},
	"go.laravel.com/db.Connection": {
		"calls (go.laravel.com/db.application).Connection": "it gives a connection that is configured",
	},
	"(*go.laravel.com/db.Query).jsonContains": {
		"calls encoding/json/v2.Unmarshal": "it fills a variable of its own",
	},
	"go.laravel.com/mail.appendAddresses": {
		"calls (go.laravel.com/mail.Recipient).MailAddress": "it asks a recipient for its address",
	},
	"(*go.laravel.com/mail.Mailer).To": {
		"calls (interface).PreferredLocale": "it asks a recipient for its language",
	},
	"go.laravel.com/model.WithoutRelations": {
		everything: "it empties the fields of a copy, whose embedded pointers unshared copies too",
	},
	"go.laravel.com/model.unshared": {
		everything: "it is given a copy, and points each embedded pointer of it at a copy",
	},
	"go.laravel.com/model.Replicate": {
		"calls (reflect.Value).SetZero": "it empties the fields of a copy, whose embedded pointers unshared copies too",
		"changes what it is given":      "it empties the state of that copy",
	},
	"go.laravel.com/model.morphNameOf": {
		"calls (interface).MorphName": "it asks an empty model for its name",
	},
	"(*go.laravel.com/factory.Factory[M]).For": {
		"calls (go.laravel.com/factory.creator).modelType":    "it asks a factory for its type",
		"calls go.laravel.com/internal/hooks.FactoryRelation": "it looks for a relationship",
	},
	"(*go.laravel.com/factory.Factory[M]).Attach": {
		"calls go.laravel.com/internal/hooks.FactoryRelation": "it looks for a relationship",
	},
	"(*go.laravel.com/factory.Factory[M]).AttachWith": {
		"calls go.laravel.com/internal/hooks.FactoryRelation": "it looks for a relationship",
	},
	"(*go.laravel.com/factory.Factory[M]).has": {
		"calls go.laravel.com/internal/hooks.FactoryRelation": "it looks for a relationship",
		"calls go.laravel.com/model.Relate":                   "it tries the relationship on two new models",
		"calls go.laravel.com/model.AttachWith":               "it tries the relationship on a new model, without a link",
	},
	"(go.laravel.com/pagination.links).with": {
		"changes what it is given": "it changes the map and the slice of a copy, after it clones both",
	},
	"(*go.laravel.com/process.Runner).Env": {
		"changes what it is given": "it changes a copy, whose map and slice are clones",
	},
	"(go.laravel.com/ai.Definition[T]).Header": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(go.laravel.com/ai.Definition[T]).Option": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(go.laravel.com/ai.Pending[T]).Header": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(go.laravel.com/ai.Pending[T]).Option": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(go.laravel.com/ai.Pending[T]).Meta": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingAudio).ProviderOption": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingClassification).ProviderOption": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingEmbedding).ProviderOption": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingEmbeddings).ProviderOption": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingImage).ProviderOption": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingTranscription).ProviderOption": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingClassification).Header": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingEmbedding).Header": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingEmbeddings).Header": {
		"changes what it is given": "it changes a copy, whose maps are clones",
	},
	"(*go.laravel.com/ai.PendingBoolean).IfTrue": {
		"changes what it is given": "it changes a copy, whose questions are a copy",
	},
	"(*go.laravel.com/ai.PendingBoolean).IfFalse": {
		"changes what it is given": "it changes a copy, whose questions are a copy",
	},
	"(*go.laravel.com/ai.PendingEmbedding).Attach": {
		"changes what it is given": "it changes a copy, whose list of inputs is a copy",
	},
	"go.laravel.com/ai.PruneMessages": {
		"changes what it is given": "it changes messages whose parts it copied",
	},
	"(*go.laravel.com/ai.PendingImage).Upload": {
		"calls (*github.com/gabriel-vasile/mimetype.MIME).String": "it reads the type of the upload",
	},
	"go.laravel.com/validation/rule.Message": {
		"calls (interface).UnwrapRules": "it asks a group for its rules",
	},
}

// derived is what the framework's source says of its functions that return a value of
// the type that they are given, or make one of such a type.
type derived struct {
	builders map[string]Builder
	// others are those that do something else too, or may do, with what it is.
	others map[string]string
	// unused are the entries of harmless that nothing needs.
	unused []string
}

// derive reads the functions of every package but those that no program calls, and
// those of the packages whose checks are planned together.
func derive(prog *ssa.Program, pkgs []*packages.Package, harmless map[string]map[string]string) derived {
	read := newEffects(prog, harmless)
	copies, makers := candidates(pkgs)
	fns := map[string]*ssa.Function{}
	for fn := range maps.Keys(copies) {
		fns[fn.FullName()] = prog.FuncValue(fn)
	}
	for fn := range maps.Keys(makers) {
		fns[fn.FullName()] = prog.FuncValue(fn)
	}
	var roots []*ssa.Function
	for _, name := range slices.Sorted(maps.Keys(fns)) {
		roots = append(roots, fns[name])
	}
	read.run(roots)

	out := derived{builders: map[string]Builder{}, others: map[string]string{}}
	refuses := &panics{}
	for fn, word := range copies {
		b := Builder{Returns: word, Answers: alwaysAnswers(fn, fns[fn.FullName()]), Refuses: refuses.may(fns[fn.FullName()])}
		out.add(read.get(fns[fn.FullName()]), fn, b)
	}
	for fn, word := range makers {
		e := read.get(fns[fn.FullName()])
		if word == "error" && (len(e.does)+len(e.changes) > 0 || !alwaysAnswers(fn, fns[fn.FullName()])) {
			// Most functions that return an error do something that may fail, or check it.
			continue
		}
		b := Builder{Returns: word, Makes: true, Answers: alwaysAnswers(fn, fns[fn.FullName()]), Refuses: refuses.may(fns[fn.FullName()])}
		out.add(e, fn, b)
	}
	for name, effects := range harmless {
		for what := range effects {
			if !read.used[name+" "+what] {
				out.unused = append(out.unused, name+" "+what)
			}
		}
	}
	slices.Sort(out.unused)

	return out
}

func (d derived) add(e *effect, fn *types.Func, b Builder) {
	does := slices.Sorted(maps.Keys(e.does))
	places := map[int]bool{}
	for m := range e.changes {
		places[m.place] = true
	}
	receiver := 0
	if fn.Signature().Recv() != nil {
		receiver = 1
	}
	for _, place := range slices.Sorted(maps.Keys(places)) {
		if place < receiver {
			does = append(does, "changes its receiver")
		} else {
			does = append(does, fmt.Sprintf("changes argument %d", place-receiver))
		}
	}
	if len(does) > 0 {
		d.others[fn.FullName()] = strings.Join(does, ", ")

		return
	}
	for _, place := range slices.Sorted(maps.Keys(e.calls)) {
		b.Calls = append(b.Calls, place-receiver)
	}
	d.builders[fn.FullName()] = b
}

// answerTypes are what a function returns that does something only when the function
// around the call returns it too.
var answerTypes = []string{"error", "*go.laravel.com/web.Response"}

// alwaysAnswers says whether a function always makes one. One that may give nil is a check,
// such as broadcast.ValidateSocket, after which the code has to go on.
func alwaysAnswers(fn *types.Func, body *ssa.Function) bool {
	if fn.Signature().Recv() != nil || !slices.Contains(answerTypes, types.TypeString(fn.Signature().Results().At(0).Type(), nil)) {
		return false
	}
	for _, b := range body.Blocks {
		if ret, ok := b.Instrs[len(b.Instrs)-1].(*ssa.Return); ok {
			if c, ok := ret.Results[0].(*ssa.Const); ok && c.IsNil() {
				return false
			}
		}
	}

	return true
}

// candidates are the exported functions whose one result has the type of the receiver,
// or without one, of the first parameter, or is a context like it, and those without a
// receiver that make an error, or a value of a type that has such a method, each with the word for
// what it returns. Those that authresult reads, such as web.Abort, are its own.
func candidates(pkgs []*packages.Package) (copies, makers map[*types.Func]string) {
	copies, makers = map[*types.Func]string{}, map[*types.Func]string{}
	kinds := map[*types.TypeName]bool{}
	var functions []*types.Func
	for fn := range framework.Declared(pkgs) {
		sig := fn.Signature()
		if !fn.Exported() || outside(fn.Pkg().Path()) || enforce.Reads(fn.FullName()) || sig.Results().Len() != 1 {
			continue
		}
		result := sig.Results().At(0).Type()
		from := sig.Recv()
		if from == nil {
			functions = append(functions, fn)
			if sig.Params().Len() > 0 {
				from = sig.Params().At(0)
			}
		} else if owner := named(from.Type()); owner == nil || !owner.Exported() {
			continue
		}
		context := sig.Params().Len() > 0 && isContext(sig.Params().At(0).Type()) && isContext(result)
		if from == nil || !context && !types.Identical(result, from.Type()) {
			continue
		}
		copies[fn] = word(result)
		if sig.Recv() != nil && named(result) != nil {
			kinds[named(result)] = true
		}
	}
	for _, fn := range functions {
		result := fn.Signature().Results().At(0).Type()
		if copies[fn] == "" && (kinds[named(result)] || types.TypeString(result, nil) == "error") {
			makers[fn] = word(result)
		}
	}

	return copies, makers
}

// outside says whether no check here is about a package.
func outside(path string) bool {
	parts := strings.Split(strings.TrimPrefix(path, "go.laravel.com/"), "/")

	return slices.Contains(parts, "internal") || parts[0] == "aitest"
}

func isContext(t types.Type) bool { return types.TypeString(t, nil) == "context.Context" }

// named is the name of a type, or of what it points to.
func named(t types.Type) *types.TypeName {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if n, ok := types.Unalias(t).(*types.Named); ok {
		return n.Origin().Obj()
	}

	return nil
}

// words are those for the types whose name doesn't end in one.
var words = map[string]string{
	"[]Message":          "message list",
	"Decisions":          "decision list",
	"PendingEmbeddings":  "embedding list",
	"Check":              "rule",
	"DB":                 "database",
	"Env":                "environment",
	"FieldRules":         "rule",
	"Pending":            "prompt",
	"PendingBoolean":     "question",
	"PendingChoice":      "question",
	"PendingScore":       "question",
	"PendingSliceChoice": "question",
	"PendingStart":       "workflow start",
	"T":                  "value",
}

// word is what a report calls a value of a type: the last word of its name.
func word(t types.Type) string {
	name := types.TypeString(t, func(*types.Package) string { return "" })
	if n := named(t); n != nil {
		name = n.Name()
	}
	if w := words[name]; w != "" {
		return w
	}
	if _, ok := t.Underlying().(*types.Signature); ok && named(t) == nil {
		return "function"
	}
	last := strings.LastIndexFunc(name, func(r rune) bool { return 'A' <= r && r <= 'Z' })

	return strings.ToLower(name[max(last, 0):])
}

const header = `// Code generated by go test ./internal/route/builder -args -update. DO NOT EDIT.

package builder

// Builders are the exported functions and methods of go.laravel.com that return a
// changed copy of what they are given, or make a value of a type that has such
// methods, and do nothing else, by types.Func.FullName.
var Builders = map[string]Builder{
`

// table writes the builders as table.go.
func (d derived) table() []byte {
	var b strings.Builder
	b.WriteString(header)
	for _, name := range slices.Sorted(maps.Keys(d.builders)) {
		builder := d.builders[name]
		fmt.Fprintf(&b, "%q: {Returns: %q", name, builder.Returns)
		if builder.Makes {
			b.WriteString(", Makes: true")
		}
		if builder.Answers {
			b.WriteString(", Answers: true")
		}
		if builder.Refuses {
			b.WriteString(", Refuses: true")
		}
		if len(builder.Calls) > 0 {
			fmt.Fprintf(&b, ", Calls: %#v", builder.Calls)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	src, err := format.Source([]byte(b.String()))
	if err != nil {
		panic(err)
	}

	return src
}

// rest writes the others as others.golden.
func (d derived) rest() []byte {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(d.others)) {
		b.WriteString(name + ": " + d.others[name] + "\n")
	}

	return []byte(b.String())
}
