package dispatch

import (
	"go/ast"
	"go/types"
	"maps"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTakersAreTheFrameworks holds takers to the framework's source: it has each
// exported function and method of queue, schedule, and laravel with a parameter
// called job or jobs of type any, and no other but (*queue.Queue).Attempt.
func TestTakersAreTheFrameworks(t *testing.T) {
	got := map[string]taker{}
	for _, pkg := range []*packages.Package{framework.Queue(t), framework.Schedule(t), framework.Root(t)} {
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
				if first, how, ok := jobsParameter(fd.Type.Params.List); ok {
					got[name] = taker{first, how}
				}
			}
		}
	}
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

// jobsParameter gives the place of the parameter that takes jobs, each parameter
// of which has a name of its own type.
func jobsParameter(params []*ast.Field) (int, How, bool) {
	place := 0
	for _, field := range params {
		for _, name := range field.Names {
			if name.Name == "job" || name.Name == "jobs" {
				switch types.ExprString(field.Type) {
				case "any":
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
