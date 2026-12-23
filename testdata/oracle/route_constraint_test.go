package oracle_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/routing"

	"example.com/app/route/constraint"
	"example.com/app/route/table"
)

// constraintRouters are routers that a function may be given: one that adds
// nothing, one whose prefix has a parameter, and one whose domain has.
var constraintRouters = map[string]func() *routing.Router{
	"a new router":      routing.New,
	"one with a prefix": func() *routing.Router { return routing.New().Prefix("/area/{zone}") },
	"one with a domain": func() *routing.Router { return routing.New().Domain("{tenant}.test") },
}

// TestHandlerRejectsExactlyTheConstraintsReported compiles the routes of each
// case of package constraint. Those that a function registers on the router it
// is given are compiled on each router of constraintRouters, and must fail
// with the wants on all of them.
//
// constraint.Unsure and constraint.Later aren't here: the analyzer is silent
// on the first, and the framework says something else first of the second.
func TestHandlerRejectsExactlyTheConstraintsReported(t *testing.T) {
	for name, cases := range map[string][]table.Case{
		"route/constraint.Names": constraint.Names,
		"route/constraint.Fine":  constraint.Fine,
	} {
		for _, c := range cases {
			constraintCase(t, name, c, func(t *testing.T, wants []*regexp.Regexp) {
				for on, router := range constraintRouters {
					given := router()
					c(given)
					if errs := constraintErrors(given); !match(wants, errs) {
						t.Errorf("on %s, the framework rejects routes with\n%s\nbut the wants are\n%v", on, strings.Join(errs, "\n"), wants)
					}
				}
			})
		}
	}
	for _, c := range constraint.Whole {
		constraintCase(t, "route/constraint.Whole", c, func(t *testing.T, wants []*regexp.Regexp) {
			if errs := constraintErrors(c()); !match(wants, errs) {
				t.Errorf("the framework rejects routes with\n%s\nbut the wants are\n%v", strings.Join(errs, "\n"), wants)
			}
		})
	}
}

// TestSomeRoutersTakeTheConstraintsLeftAlone shows why the analyzer is silent
// on constraint.Depends: the framework takes each on one router, and rejects
// it on another.
func TestSomeRoutersTakeTheConstraintsLeftAlone(t *testing.T) {
	for _, c := range constraint.Depends {
		constraintCase(t, "route/constraint.Depends", c, func(t *testing.T, wants []*regexp.Regexp) {
			taken := 0
			for _, router := range constraintRouters {
				given := router()
				c(given)
				if len(constraintErrors(given)) == 0 {
					taken++
				}
			}
			if len(wants) != 0 || taken == 0 || taken == len(constraintRouters) {
				t.Errorf("%d of %d routers take the constraint, which has %d wants", taken, len(constraintRouters), len(wants))
			}
		})
	}
}

// TestMatchesPanicsExactlyOnThePatternsReported runs each case of
// constraint.Patterns, and holds its panic, or none, to its want.
func TestMatchesPanicsExactlyOnThePatternsReported(t *testing.T) {
	for _, c := range constraint.Patterns {
		constraintCase(t, "route/constraint.Patterns", c, func(t *testing.T, wants []*regexp.Regexp) {
			var panics []string
			func() {
				defer func() {
					if value := recover(); value != nil {
						panics = append(panics, fmt.Sprint(value))
					}
				}()
				c()
			}()
			if !match(wants, panics) {
				t.Errorf("the framework panics with %q, but the wants are %v", panics, wants)
			}
		})
	}
}

// constraintCase runs a test of one case with the wants on its lines.
func constraintCase(t *testing.T, name string, c any, test func(*testing.T, []*regexp.Regexp)) {
	t.Helper()
	file, start, end := linesOf(t, c)
	t.Run(fmt.Sprintf("%s:%d", name, start), func(t *testing.T) {
		var wants []*regexp.Regexp
		for line := start; line <= end; line++ {
			wants = append(wants, wantsAt(t, file, line)...)
		}
		test(t, wants)
	})
}

// constraintErrors are the errors that Handler gives the routes of router,
// without the place and the route that start each line, and without those that
// the analyzer doesn't report yet.
func constraintErrors(router *routing.Router) []string {
	_, err := router.Handler()
	if err == nil {
		return nil
	}
	var errs []string
	for _, line := range strings.Split(err.Error(), "\n")[1:] {
		_, rest, _ := strings.Cut(line, ": ")
		_, message, _ := strings.Cut(rest, ": ")
		if !slices.ContainsFunc(otherRouteErrors, func(s string) bool { return strings.HasPrefix(message, s) }) {
			errs = append(errs, message)
		}
	}

	return errs
}
