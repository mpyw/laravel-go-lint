package dispatch

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTakersAreTheFrameworks holds takers to the framework's source: it has each
// exported function and method of queue, schedule, and laravel with a parameter
// called job or jobs of type any, and no other but (*queue.Queue).Attempt.
func TestTakersAreTheFrameworks(t *testing.T) {
	got := functions([]*packages.Package{framework.Queue(t), framework.Schedule(t), framework.Root(t)}, "job", "jobs")
	want := maps.Clone(takers)
	// Its parameter is the function that makes the job.
	delete(want, listener)
	want[client+"Attempt"] = taker{1, One}
	// Its name doesn't say that it only lists the jobs.
	want["(*go.laravel.com.Registrar).Jobs"] = taker{0, Several}
	if !maps.Equal(got, want) {
		t.Errorf("the framework takes jobs in\n%v\nbut takers holds\n%v", got, want)
	}
}

// TestCallersAreTheFrameworks holds callers to the framework's source in the same
// way: it has each exported function and method of queue with a parameter called
// callback or callbacks of type any.
func TestCallersAreTheFrameworks(t *testing.T) {
	got := functions([]*packages.Package{framework.Queue(t)}, "callback", "callbacks")
	for name, c := range callers {
		if want := (taker{c.first, Several}); got[name] != want {
			t.Errorf("the framework takes the callbacks of %s in %v, not in %v", name, got[name], want)
		}
	}
	if len(got) != len(callers) {
		t.Errorf("the framework takes callbacks in\n%v\nbut callers holds\n%v", got, callers)
	}
}

// TestStartersAreTheFrameworks holds starters to the framework's source in the
// same way: it has each exported function and method of workflow and laravel with
// a parameter called workflow or workflows of type any, and no other but
// (*workflow.Workflows).Save.
func TestStartersAreTheFrameworks(t *testing.T) {
	got := functions([]*packages.Package{framework.Workflow(t), framework.Root(t)}, "workflow", "workflows")
	want := maps.Clone(starters)
	want["(*go.laravel.com/workflow.Workflows).Save"] = taker{1, One}
	want["(*go.laravel.com.Registrar).Workflows"] = taker{0, Several}
	if !maps.Equal(got, want) {
		t.Errorf("the framework takes workflows in\n%v\nbut starters holds\n%v", got, want)
	}
}

// functions gives the exported functions and methods of pkgs that take a value, or
// any number of them, in a parameter with one of names.
func functions(pkgs []*packages.Package, names ...string) map[string]taker {
	got := map[string]taker{}
	for _, pkg := range pkgs {
		for _, f := range pkg.Syntax {
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || !fd.Name.IsExported() {
					continue
				}
				name := pkg.PkgPath + "." + fd.Name.Name
				if fd.Recv != nil {
					receiver := strings.TrimPrefix(types.ExprString(fd.Recv.List[0].Type), "*")
					name = "(*" + pkg.PkgPath + "." + receiver + ")." + fd.Name.Name
				}
				if first, how, ok := parameter(fd.Type.Params.List, names); ok {
					got[name] = taker{first, how}
				}
			}
		}
	}

	return got
}

// parameter gives the place of the parameter with one of names, each parameter of
// which has a name of its own type.
func parameter(params []*ast.Field, names []string) (int, How, bool) {
	place := 0
	for _, field := range params {
		for _, name := range field.Names {
			if slices.Contains(names, name.Name) {
				switch types.ExprString(field.Type) {
				case "any", "Job", "queue.Job":
					return place, One, true
				case "...any":
					return place, Several, true
				}
			}
			place++
		}
	}

	return 0, 0, false
}

// TestAPointerIsTheFixForATypeOfAnotherModule gives Fix a type that the user can't edit,
// whose Failed method has a pointer receiver. No type that the fixtures can import has one.
func TestAPointerIsTheFixForATypeOfAnotherModule(t *testing.T) {
	pkg := types.NewPackage("example.org/jobs", "jobs")
	job := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Job", nil), types.NewStruct(nil, nil), nil)
	receiver := types.NewParam(token.NoPos, pkg, "", types.NewPointer(job))
	job.AddMethod(types.NewFunc(token.NoPos, pkg, "Failed", types.NewSignatureType(receiver, nil, nil, nil, nil, false)))
	pass := &analysis.Pass{Pkg: types.NewPackage("example.com/app", "app")}
	for how, want := range map[How]string{One: "list and dispatch a pointer", Heard: ""} {
		if got := (Value{Type: job, How: how}).Fix(pass, "Failed", "Failed()", "dispatch"); got != want {
			t.Errorf("Fix gives %q for a value that is taken as %d, not %q", got, how, want)
		}
	}
}
