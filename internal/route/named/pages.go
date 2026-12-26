//declscope:namespace page

package named

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
)

// pagesUnfilled is the framework's words (internal/authguard/pages.go:33), without its
// package's prefix.
const pagesUnfilled = "the route named %s is %s, so %s can't fill its {%s} parameter: give it a path such as %s"

// pagesLinked are the named routes that package auth's emails link to
// (internal/authguard/pages.go:13-19), which TestThePagesAreTheFrameworks holds to its
// source.
var pagesLinked = map[string]struct {
	links, example string
	params         []string
}{
	"password.reset":      {"password reset links", "/reset-password/{token}", []string{"token"}},
	"verification.verify": {"verification links", "/verify-email/{id}/{hash}", []string{"id", "hash"}},
}

// A Page is the domain and the path of a route that auth's emails link to, as the function
// that registers it has them, and the place of its name.
type Page struct {
	Domain, URI, Place string
}

// pagesOf returns the Page of a route, or nil for one that no email links to.
//
//declscope:shared // named.go reads the routes of a package with it
func pagesOf(pass *analysis.Pass, r *table.Route) *Page {
	if _, ok := pagesLinked[r.Name]; !ok {
		return nil
	}

	return &Page{r.Domain, r.URI, program.Place(pass, r.Named.Pos())}
}

// A pagesHandover is an expression that gives the function named function an application's
// router, whose routes have prefix before their paths.
//
//declscope:shared // named.go reads the handovers of a package
type pagesHandover struct {
	at               ast.Expr
	function, prefix string
}

// pagesPrefixes are the prefixes that a laravel.Routes literal puts before the paths of the
// routes of each of its functions (router.go:23-50). The API routes have APIPrefix before
// them, which is left out when the literal has one that isn't a constant, or the package sets
// it elsewhere.
//
//declscope:shared // named.go reads the handovers with it
func pagesPrefixes(pass *analysis.Pass, literal *ast.CompositeLit) map[string]string {
	info := pass.TypesInfo
	prefixes := map[string]string{"Web": "", "Bare": ""}
	fields := info.TypeOf(literal).Underlying().(*types.Struct)
	api, known := "", true
	for i, e := range literal.Elts {
		name := ""
		if pair, ok := e.(*ast.KeyValueExpr); ok {
			name, e = pair.Key.(*ast.Ident).Name, pair.Value
		} else {
			name = fields.Field(i).Name()
		}
		if name == "APIPrefix" {
			api, known = registration.Text(info, e)
		}
	}
	if known && !registration.SetsPrefix(pass) {
		prefixes["API"] = "/" + strings.Trim(cmp.Or(api, "/api"), "/")
	}

	return prefixes
}

// pagesLacking returns the reports on the routes of the functions that handovers give an
// application's router. A route of the package own is reported at its name, and
// another where the function is given.
//
//declscope:shared // named.go compares the routes and the handovers with it
func pagesLacking(fact *Fact, own string, handovers []pagesHandover) (reports Reports) {
	type reported struct {
		at      token.Pos
		message string
	}
	seen := map[reported]bool{}
	for _, h := range handovers {
		for _, p := range fact.Packages {
			for _, r := range p.Routes {
				if r.Page == nil || r.Test || r.Function != h.function {
					continue
				}
				page := pagesLinked[r.Name]
				path := uri.Joined(h.prefix, r.Page.URI)
				_, params, ok := uri.Paths(r.Page.Domain, path)
				if !ok {
					continue
				}
				for _, param := range page.params {
					if slices.Contains(params, param) {
						continue
					}
					var at analysis.Range = h.at
					place := "the route is at " + r.Page.Place
					// Where one process runs all packages, a route of another has its expression too.
					if p.Path == own {
						at, place = r.at, ""
					}
					message := hint.Add(fmt.Sprintf(pagesUnfilled, r.Name, path, page.links, param, page.example), place)
					if key := (reported{at.Pos(), message}); !seen[key] {
						seen[key] = true
						reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: message})
					}
				}
			}
		}
	}
	return reports
}
