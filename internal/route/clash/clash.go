// Package clash reports a route of go.laravel.com/routing that can't stand
// beside one registered before it: http.ServeMux can't tell which of the two
// answers a request, or both have one name. (*routing.Router).Handler returns
// an error for the later one, which stops the application from booting.
//
// It also reports a second fallback for the same paths, which never answers.
package clash

import (
	"fmt"
	"go/ast"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
)

// Unanswered reports each fallback that answers nothing, since the router has
// one for the same paths before it. The application boots. A test may ask for that.
func Unanswered(pass *analysis.Pass, calls []*ast.CallExpr) {
	for _, call := range calls {
		if strings.HasSuffix(pass.Fset.Position(call.Pos()).Filename, "_test.go") {
			continue
		}
		pass.ReportRangef(call, "this fallback never answers, since the router has one for the same paths before it: keep one of the two")
	}
}

// Run reports each clash in tables that the router has with a prefix before
// the paths that the function shows, and without one. The two differ in how
// "/" is registered: as /{$} alone, which /{path...} covers, and as /api
// under a prefix, which /api/{path...} doesn't.
//
// The words are those of a router without a prefix.
func Run(pass *analysis.Pass, tables []*table.Table) {
	for _, t := range tables {
		bare, prefixed := compile(t.Routes, ""), compile(t.Routes, "/prefix")
		for i, r := range t.Routes {
			if bare[i].conflict != "" && prefixed[i].conflict != "" {
				pass.ReportRangef(r.Path, "%s", hint.Add(bare[i].conflict, bare[i].fix))
			}
			if bare[i].taken != "" && prefixed[i].taken != "" {
				pass.ReportRangef(r.Named, "%s", hint.Add(bare[i].taken, started(pass, r)))
			}
		}
	}
}

// started is the hint for a name that the call shows only the end of, since the router
// has the start.
func started(pass *analysis.Pass, r *table.Route) string {
	own, _ := registration.Text(pass.TypesInfo, r.Named)
	start := strings.TrimSuffix(r.Name, own)
	if start == "" {
		return ""
	}

	return fmt.Sprintf("the router starts each name with %q", start)
}

// A problem is what the framework says of a route, at most one of the two, and the hint
// for a conflict.
type problem struct {
	conflict, taken, fix string
}

// compile does what the framework's Handler does with the routes of a table
// (routing/table.go:27-42), with a prefix before each path, and returns the
// problem of each. A route that a mux refuses doesn't hold its name.
func compile(routes []*table.Route, prefix string) []problem {
	problems := make([]problem, len(routes))
	hosts := map[string]*host{}
	names := map[string]*table.Route{}
	for i, r := range routes {
		if hosts[r.Domain] == nil {
			hosts[r.Domain] = &host{mux: http.NewServeMux()}
		}
		if refused, fix := hosts[r.Domain].add(r, prefix); refused != "" {
			// A mux also refuses a pattern that it can't parse, such as one
			// with a dot segment, in words that start with "parsing".
			if strings.HasPrefix(refused, "pattern ") {
				problems[i].fix = fix
				problems[i].conflict = refused
			}

			continue
		}
		if r.Name == "" {
			continue
		}
		if other := names[r.Name]; other != nil {
			problems[i].taken = fmt.Sprintf("the name %q already belongs to %s", r.Name, other)

			continue
		}
		names[r.Name] = r
	}

	return problems
}

// A host is the mux of one domain, with the patterns it holds.
type host struct {
	mux      *http.ServeMux
	patterns []pattern
}

// A pattern is what a mux holds for a route.
type pattern struct {
	text string
	of   *table.Route
	// without is the path that is left when the request leaves out an optional
	// parameter, and "" for the path that has them all.
	without string
}

// add registers each pattern of a route, up to the first that the mux
// refuses, and returns what it says of that one (routing/table.go:121-149), with a hint.
func (h *host) add(r *table.Route, prefix string) (refused, fix string) {
	// A pattern without a method answers them all.
	methods := r.Methods
	if len(methods) == 0 {
		methods = []string{""}
	}
	paths, _, _ := uri.Paths(r.Domain, uri.Joined(prefix, r.URI))
	for i, path := range paths {
		without := ""
		if i > 0 {
			without = strings.TrimSuffix(path, "{$}")
		}
		for _, method := range methods {
			added := pattern{strings.TrimSpace(method + " " + path), r, without}
			if refused := uri.Add(h.mux, added.text); refused != "" {
				refused = h.settle(path, added.text, refused)

				return refused, h.unseen(added, refused)
			}
			h.patterns = append(h.patterns, added)
		}
	}

	return "", ""
}

// unseen is the hint for a conflict in which one of the two routes answers more than its
// call shows: the path without an optional parameter, or every method. The words then
// name a path that isn't in the code, or say that one route has fewer methods. It is ""
// for any other conflict.
func (h *host) unseen(added pattern, refused string) string {
	for _, earlier := range h.patterns {
		if !strings.Contains(refused, " conflicts with pattern \""+earlier.text+"\": ") {
			continue
		}
		same := strings.Contains(refused, " matches the same requests as ")
		methods := strings.Contains(refused, " methods than ")
		for i, p := range []pattern{added, earlier} {
			switch {
			// Two routes of other methods answer other requests without the ?.
			case same && p.without != "" && slices.Equal(added.of.Methods, earlier.of.Methods):
				fix := fmt.Sprintf("%s answers %s too: write it without a ?", p.of.URI, p.without)
				// The other route answers more than this one when it has a ? itself.
				if other := []pattern{earlier, added}[i]; !strings.Contains(other.of.URI, "?}") {
					fix += ", or delete the other route"
				}

				return fix
			case methods && p.of.Redirect:
				return fmt.Sprintf("the redirect at %s answers every method, not only GET", p.of.URI)
			}
		}
	}

	return ""
}

// settle returns the same words in every run. A mux compares a pattern of
// wildcards alone with the others in the order of a map, after those that end
// in {name...}, so what it says may name any that conflicts. It is settled on
// the first.
func (h *host) settle(path, pattern, refused string) string {
	text := slices.ContainsFunc(strings.Split(path[1:], "/"), func(segment string) bool { return segment[0] != '{' || segment == "{$}" })
	if text || strings.Contains(refused, `...}": `) {
		return refused
	}
	for _, earlier := range h.patterns {
		mux := http.NewServeMux()
		uri.Add(mux, earlier.text)
		if words := uri.Add(mux, pattern); words != "" {
			refused = words

			break
		}
	}

	return refused
}
