// Package clash reports a route of go.laravel.com/routing that can't stand
// beside one registered before it: http.ServeMux can't tell which of the two
// answers a request, or both have one name. (*routing.Router).Handler returns
// an error for the later one, which stops the application from booting.
package clash

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
)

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
				pass.ReportRangef(r.Path, "%s", bare[i].conflict)
			}
			if bare[i].taken != "" && prefixed[i].taken != "" {
				pass.ReportRangef(r.Named, "%s", bare[i].taken)
			}
		}
	}
}

// A problem is what the framework says of a route, at most one of the two.
type problem struct {
	conflict, taken string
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
		if refused := hosts[r.Domain].add(r, prefix); refused != "" {
			// A mux also refuses a pattern that it can't parse, such as one
			// with a dot segment, in words that start with "parsing".
			if strings.HasPrefix(refused, "pattern ") {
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
	patterns []string
}

// add registers each pattern of a route, up to the first that the mux
// refuses, and returns what it says of that one (routing/table.go:121-149).
func (h *host) add(r *table.Route, prefix string) string {
	// A pattern without a method answers them all.
	methods := r.Methods
	if len(methods) == 0 {
		methods = []string{""}
	}
	paths, _, _ := uri.Paths(r.Domain, uri.Joined(prefix, r.URI))
	for _, path := range paths {
		for _, method := range methods {
			pattern := strings.TrimSpace(method + " " + path)
			if refused := uri.Add(h.mux, pattern); refused != "" {
				return h.settle(path, pattern, refused)
			}
			h.patterns = append(h.patterns, pattern)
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
		uri.Add(mux, earlier)
		if words := uri.Add(mux, pattern); words != "" {
			refused = words

			break
		}
	}

	return refused
}
