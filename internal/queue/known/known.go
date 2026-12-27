// Package known reports a job or a workflow that is given to the framework as a
// pointer and listed as a value, or the other way round. The application knows the
// types in its lists, each as it is written, so it returns an error for the other form
// (definitionOf, queue/queue.go:685, and workflow/workflow.go:274). Line numbers are
// those of go.laravel.com v0.6.0.
//
// No other list can have the missing form, since both have one name, and the boot
// refuses two types of one name (queue/queue.go:163, workflow/workflow.go:156).
//
// The list and the dispatch are mostly in two packages, neither of which imports the
// other. The package of laravel.Options imports both. So what a package gives and
// lists is a fact, which the packages that import it read, and a dispatch of another
// package is reported at the list.
package known

import (
	"fmt"
	"go/types"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/boot"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// A Fact holds what a package and all those it imports list and give. A driver gives
// a package only the facts of its direct imports, so each fact has the rest too.
type Fact struct{ Packages []Package }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Package is what one package says of the jobs and the workflows of an application.
type Package struct {
	Path            string
	Jobs, Workflows Side
	// Held has the jobtype.Name of each type in a list outside a test, of either, also in
	// a variable that the package gives no application.
	Held []string
}

// A Side is what a package says of one of the two.
type Side struct {
	// Listed has the jobtype.Name of each type that it lists.
	Listed []string
	// Given are the values that it dispatches or starts outside a test.
	Given []Given
}

// A Given is a value of a type that can run as a value and as a pointer.
type Given struct {
	// Type is its jobtype.Name, and Other that of the other form.
	Type, Other string
	// Words are those of the framework when the application doesn't know Type, and Hint
	// is the hint after them: to add Type to a list that has Other stops the boot. What
	// ends the hint are the places in another package, if any.
	Words, Hint string
	// Place is its package, file, and line, on any machine.
	Place string
	at    analysis.Range
	// refused is whether the framework refuses the value for a method that only its
	// pointer has, which package optional reports, or package callback.
	refused bool
}

// Reports are the reports on the jobs and on the workflows of a package.
type Reports struct {
	Jobs, Workflows Report
	// pointers has the names of the types of which the known lists have only the pointer.
	pointers map[string]bool
}

// A Report holds the diagnostics of one of the two.
type Report struct{ Diagnostics []analysis.Diagnostic }

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelqueued",
	Doc:        "find the jobs and workflows that packages list, and those that they dispatch or start",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, boot.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Forms returns values, each with whether the lists that the package knows have only the
// pointer to its type.
func Forms(pass *analysis.Pass, values []dispatch.Value) []dispatch.Value {
	pointers := pass.ResultOf[Analyzer].(Reports).pointers
	for i, value := range values {
		values[i].OnlyPointer = pointers[jobtype.Name(value.Type)]
	}

	return values
}

// Jobs reports each dispatched job that the application knows only in its other form.
// It returns values without the jobs that it reports.
func Jobs(pass *analysis.Pass, values []dispatch.Value) []dispatch.Value {
	return report(pass, values, pass.ResultOf[Analyzer].(Reports).Jobs)
}

// Workflows does the same for workflows.
func Workflows(pass *analysis.Pass, values []dispatch.Value) []dispatch.Value {
	return report(pass, values, pass.ResultOf[Analyzer].(Reports).Workflows)
}

// Apart returns values without those that Jobs reports, whose error the framework gives
// first.
func Apart(pass *analysis.Pass, values []dispatch.Value) []dispatch.Value {
	return slices.DeleteFunc(values, pass.ResultOf[Analyzer].(Reports).Jobs.has)
}

// has reports whether r has a diagnostic at value.
func (r Report) has(value dispatch.Value) bool {
	return slices.ContainsFunc(r.Diagnostics, func(d analysis.Diagnostic) bool { return d.Pos == value.At.Pos() })
}

func report(pass *analysis.Pass, values []dispatch.Value, found Report) []dispatch.Value {
	for _, d := range found.Diagnostics {
		pass.Report(d)
	}

	return slices.DeleteFunc(slices.Clone(values), found.has)
}

// A kind is what an application has a list of: jobs or workflows.
type kind struct {
	// list is the field of laravel.Options.
	list string
	// workflows is false for the jobs.
	workflows bool
	// words are the framework's, with %s for the type twice.
	words string
	// do is what the program does with a value.
	do string
	// values gives those that a package lists and gives.
	values func(pass *analysis.Pass) []dispatch.Value
	// runs reports whether a value of type t can run where it is given.
	runs func(t types.Type, how dispatch.How) bool
	// side gives the part of a package.
	side func(p *Package) *Side
}

var (
	jobs = kind{
		list:  "Jobs",
		words: "%s isn't a job the application knows: add %s{} to laravel.Options.Jobs",
		do:    "dispatch",
		values: func(pass *analysis.Pass) []dispatch.Value {
			return slices.Concat(dispatch.Jobs(pass), dispatch.Callbacks(pass))
		},
		runs: func(t types.Type, how dispatch.How) bool {
			return jobtype.IsJob(t) || how == dispatch.Called && handle.IsCallback(t)
		},
		side: func(p *Package) *Side { return &p.Jobs },
	}
	workflows = kind{
		list:      "Workflows",
		workflows: true,
		words:     "%s isn't a workflow the application knows: add %s{} to laravel.Options.Workflows",
		do:        "start",
		values:    dispatch.Workflows,
		runs:      func(t types.Type, _ dispatch.How) bool { return jobtype.IsWorkflow(t) },
		side:      func(p *Package) *Side { return &p.Workflows },
	}
)

const laravel = "go.laravel.com"

// check compares what a package lists with what it and its imports give, and exports
// the Fact.
func check(pass *analysis.Pass) (reports Reports) {
	packages := map[string]Package{}
	for _, f := range program.Facts(pass) {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	var imported []Package
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		imported = append(imported, packages[path])
	}
	own := Package{Path: pass.Pkg.Path()}
	for v, fact := range pass.ResultOf[boot.Analyzer].(boot.Lists) {
		if v.Pkg() == pass.Pkg && !dispatch.InTest(pass, v.Pos()) {
			own.Held = append(own.Held, fact.Listed...)
		}
	}
	if usesFramework(pass.Pkg) {
		given, started := jobs.values(pass), workflows.values(pass)
		for _, value := range slices.Concat(given, started) {
			if (value.How == dispatch.Listed || value.How == dispatch.Heard) && !dispatch.InTest(pass, value.At.Pos()) {
				own.Held = append(own.Held, jobtype.Name(value.Type))
			}
		}
		reports.pointers = pointers(append(slices.Clone(imported), own))
		reports.Jobs = jobs.compare(pass, given, &own, imported, reports.pointers)
		reports.Workflows = workflows.compare(pass, started, &own, imported, reports.pointers)
	}
	slices.Sort(own.Held)
	own.Held = slices.Compact(own.Held)
	if len(own.Jobs.Listed)+len(own.Jobs.Given)+len(own.Workflows.Listed)+len(own.Workflows.Given)+len(own.Held) > 0 {
		imported = append(imported, own)
	}
	if len(imported) > 0 {
		pass.ExportPackageFact(&Fact{imported})
	}

	return reports
}

// pointers gives the name of each type of which the lists of packages have the pointer, and
// not the type itself.
func pointers(packages []Package) map[string]bool {
	held := map[string]bool{}
	for _, p := range packages {
		for _, name := range p.Held {
			held[name] = true
		}
	}
	only := map[string]bool{}
	for name := range held {
		if value, ok := strings.CutPrefix(name, "*"); ok && !held[value] {
			only[value] = true
		}
	}

	return only
}

// usesFramework reports whether p imports a package of the framework. One that doesn't
// has nothing to read, which saves the time to look.
func usesFramework(p *types.Package) bool {
	return slices.ContainsFunc(p.Imports(), func(p *types.Package) bool {
		return p.Path() == laravel || strings.HasPrefix(p.Path(), laravel+"/")
	})
}

// compare reads what a package lists and gives into own, and reports each value that
// it gives, or that one of imported does, in the form that isn't in its lists. What a
// test lists or gives has no report. There is none either when a package is known to
// list that form, since the value may be for another application. A value with a report at
// its dispatch that says to dispatch a pointer has no second one at the list, so it is no
// part of own.
func (k kind) compare(pass *analysis.Pass, values []dispatch.Value, own *Package, imported []Package, pointers map[string]bool) (found Report) {
	side := k.side(own)
	at := map[string]analysis.Range{}
	list := func(name string, place analysis.Range) {
		side.Listed = append(side.Listed, name)
		if _, ok := at[name]; !ok && !dispatch.InTest(pass, place.Pos()) {
			at[name] = place
		}
	}
	for _, value := range values {
		switch value.How {
		case dispatch.Listed:
			list(jobtype.Name(value.Type), value.At)
		case dispatch.Heard:
			side.Listed = append(side.Listed, jobtype.Name(value.Type))
		default:
			if given, ok := k.given(pass, value); ok && !dispatch.InTest(pass, value.At.Pos()) {
				side.Given = append(side.Given, given)
			}
		}
	}
	lists := pass.ResultOf[boot.Analyzer].(boot.Lists)
	for _, l := range dispatch.Lists(pass, k.list) {
		if fact := lists[l.Var]; fact != nil {
			for _, name := range fact.Listed {
				list(name, l.At)
			}
		}
	}

	known := map[string]bool{}
	for _, p := range append(slices.Clone(imported), *own) {
		for _, name := range k.side(&p).Listed {
			known[name] = true
		}
	}
	unknown := func(given Given) analysis.Range {
		if known[given.Type] {
			return nil
		}

		return at[given.Other]
	}
	add := func(at analysis.Range, words string) {
		found.Diagnostics = append(found.Diagnostics, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words})
	}
	for _, given := range side.Given {
		if unknown(given) != nil {
			add(given.at, hint.Add(given.Words, given.Hint))
		}
	}
	side.Given = slices.DeleteFunc(side.Given, func(given Given) bool {
		return given.refused && pointers[given.Type] && unknown(given) == nil
	})
	places := map[string][]string{}
	var below []Given
	for _, p := range imported {
		for _, given := range k.side(&p).Given {
			if unknown(given) == nil {
				continue
			}
			if places[given.Type] == nil {
				below = append(below, given)
			}
			places[given.Type] = append(places[given.Type], given.Place)
		}
	}
	for _, given := range below {
		add(at[given.Other], hint.Add(given.Words, given.Hint+" at "+listOf(slices.Compact(places[given.Type]))))
	}

	return found
}

// listOf writes places in a sentence, the first three of them and how many more.
func listOf(places []string) string {
	if more := len(places) - 3; more > 0 {
		places = append(slices.Clone(places[:3]), fmt.Sprintf("%d more", more))
	}
	last := len(places) - 1
	if last == 0 {
		return places[0]
	}

	return strings.Join(places[:last], ", ") + " and " + places[last]
}

// given reads a value that a package gives, or returns false for one that can't run, or for
// a pointer whose value stops the boot in a list, for a method that only the pointer has.
// Another package has a report on either, and the second one says to list the pointer.
func (k kind) given(pass *analysis.Pass, value dispatch.Value) (Given, bool) {
	t := value.Type
	name := jobtype.Name(t)
	other, address := "*"+name, "&"
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t, other, address = pointer.Elem(), strings.TrimPrefix(name, "*"), ""
	}
	if !k.runs(t, value.How) || address == "" && boot.OnPointer(t, k.workflows) {
		return Given{}, false
	}
	do := k.do
	if value.How == dispatch.Called {
		do = "give"
	}
	place := pass.Fset.Position(value.At.Pos())
	refused := boot.OnPointer(value.Type, k.workflows)
	if value.How == dispatch.Called {
		refused = jobtype.PointerSignature(value.Type, value.Taker[strings.LastIndex(value.Taker, ".")+1:]) != ""
	}

	return Given{
		Type:  name,
		Other: other,
		Words: schema.TypeWords(k.words, value.Type, value.Type),
		Hint:  schema.TypeWords("the list has "+address+"%s{}: don't add this, and "+do+" that", t),
		Place: fmt.Sprintf("%s/%s:%d", pass.Pkg.Path(), filepath.Base(place.Filename), place.Line),
		at:    value.At,

		refused: refused,
	}, true
}
