// Package servicetype defines an analyzer that reports the services of an
// application whose type isn't the one that laravel.ServicesOf asks for: they are
// a pointer where it wants a value, or the other way round. ServicesOf panics
// each time, though the application registers its services.
package servicetype

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/services"
)

// Analyzer reports services that laravel.ServicesOf can't find by their type.
var Analyzer = &analysis.Analyzer{
	Name:      "servicetype",
	Doc:       "report services registered as a type that laravel.ServicesOf doesn't ask for, as laravel.BuildServices(services.New) does when New returns a *Services: the application then holds a **Services, and laravel.ServicesOf[*Services] panics",
	URL:       "https://mpyw.github.io/laravel-go-lint/app/#servicetype",
	Requires:  []*analysis.Analyzer{inspect.Analyzer},
	FactTypes: []analysis.Fact{new(services.Fact)},
	Run: func(pass *analysis.Pass) (any, error) {
		services.Run(pass)

		return nil, nil
	},
}
