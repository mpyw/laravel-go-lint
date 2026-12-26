package oracle_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/routing"

	"example.com/app/route/conflict"
	"example.com/app/route/inplace"
	"example.com/app/route/table"
)

// TestHandlerRejectsExactlyTheRoutesReported runs each case of packages table,
// conflict, and inplace against the framework. A case registers several routes, and
// each may have an error, so the cases aren't an area, whose cases fail once.
//
// The analyzer can't see what the router that a function is given adds, so
// each case runs on a router that adds nothing and on one that adds a domain,
// a prefix, and a prefix of names. The routes that Handler rejects on both,
// for a conflict or for a name, must be those with a want, in its words.
//
// table.Unsure isn't here: the analyzer is silent on it.
func TestHandlerRejectsExactlyTheRoutesReported(t *testing.T) {
	for name, cases := range map[string][]table.Case{
		"route/table.Names":      table.Names,
		"route/table.Methods":    table.Methods,
		"route/table.Routers":    table.Routers,
		"route/table.Fine":       table.Fine,
		"route/table.Rejected":   table.Rejected,
		"route/conflict.Paths":   conflict.Paths,
		"route/conflict.Methods": conflict.Methods,
		"route/conflict.Hosts":   conflict.Hosts,
		"route/conflict.Names":   conflict.Names,
		"route/conflict.Depends": conflict.Depends,
		"route/conflict.Varying": conflict.Varying,
		"route/inplace.Fine":     inplace.Fine,
	} {
		for _, c := range cases {
			file, start, end := linesOf(t, c)
			t.Run(fmt.Sprintf("%s:%d", name, start), func(t *testing.T) {
				var wants []*regexp.Regexp
				for line := start; line <= end; line++ {
					wants = append(wants, wantsAt(t, file, line)...)
				}
				varying := name == "route/conflict.Varying"
				errs := tableErrors(c, varying)
				if name == "route/table.Rejected" && len(errs) != 0 {
					t.Errorf("the framework keeps the name of a route it rejects: %q", errs)
				}
				for i := 0; varying && i < 1000 && !match(wants, errs); i++ {
					errs = tableErrors(c, varying)
				}
				if !match(wants, errs) {
					t.Errorf("the framework rejects routes with\n%s\nbut the wants are\n%v", strings.Join(errs, "\n"), wants)
				}
			})
		}
	}
}

// linesOf returns the file of a case, which is a function, and its first and
// last line.
func linesOf(t *testing.T, c any) (file string, start, end int) {
	t.Helper()
	fn := runtime.FuncForPC(reflect.ValueOf(c).Pointer())
	file, start = fn.FileLine(fn.Entry())
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			if fset.Position(n.Pos()).Line == start {
				end = fset.Position(n.End()).Line
			}
		}

		return end == 0
	})

	return file, start, end
}

// match reports whether each error is the words of one want, and each want
// those of one error.
func match(wants []*regexp.Regexp, errs []string) bool {
	left := slices.Clone(wants)
	for _, e := range errs {
		i := slices.Index(left, matching(left, e))
		if i < 0 {
			return false
		}
		left = slices.Delete(left, i, i+1)
	}

	return len(left) == 0
}

// tableErrors are the errors of a conflict or a name that Handler gives the
// routes that c registers, whatever its router adds to them. The words are
// those of a router that adds nothing. A difference in more than what the
// other router adds joins them, so no want matches it, unless the case is one
// whose words vary: the two may then name different routes.
func tableErrors(c table.Case, varying bool) []string {
	bare := clashes(routing.New(), c)
	scoped := clashes(routing.New().Domain("tenant.test").Prefix("/area/zone").Name("area."), c)
	var errs []string
	for _, at := range slices.Sorted(maps.Keys(bare)) {
		got, under := bare[at], scoped[at]
		if under == "" || strings.HasPrefix(got, "pattern ") != strings.HasPrefix(under, "pattern ") {
			continue
		}
		if under != got && !varying {
			got += ", but on a router that adds something " + under
		}
		errs = append(errs, got)
	}

	return errs
}

// clashes are the errors of a conflict or a name that Handler gives the
// routes that c registers on router, by the route's place and itself, without
// what the scoped router of tableErrors adds (routing/table.go:29, :37).
func clashes(router *routing.Router, c table.Case) map[string]string {
	c(router)
	found := map[string]string{}
	_, err := router.Handler()
	if err == nil {
		return found
	}
	for _, line := range strings.Split(err.Error(), "\n")[1:] {
		place, rest, _ := strings.Cut(line, ": ")
		_, message, _ := strings.Cut(rest, ": ")
		root := "/"
		switch {
		case strings.HasPrefix(message, "pattern "):
			root = "/{$}"
		case !strings.HasPrefix(message, "the name "):
			continue
		}
		// A case may add the same once more.
		for range 2 {
			message = strings.NewReplacer("tenant.test", "", "/area/zone/", "/", "/area/zone", root, `"area.`, `"`).Replace(message)
		}
		found[place] = message
	}

	return found
}
