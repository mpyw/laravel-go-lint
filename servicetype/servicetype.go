// Package servicetype defines an analyzer that reports the services of an
// application that laravel.BuildServices keeps as another type than the one that
// laravel.ServicesOf asks for, since its function returns a pointer. ServicesOf
// panics each time, though the application builds its services.
package servicetype

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/app/services"
)

// Analyzer reports services that laravel.ServicesOf can't find by their type.
var Analyzer = &analysis.Analyzer{
	Name:     "servicetype",
	Doc:      "report services built as a type that laravel.ServicesOf doesn't ask for, as laravel.BuildServices(services.New) does when New returns a *Services: the application then holds a **Services, and laravel.ServicesOf[*Services] panics",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/services/#servicetype",
	Requires: []*analysis.Analyzer{services.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		services.Run(pass)

		return nil, nil
	},
}
