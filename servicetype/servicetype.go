// Package servicetype defines an analyzer that reports the services of an
// application that laravel.ServicesOf asks for as another type than
// laravel.BuildServices keeps, such as a Services where the application holds a
// *Services. ServicesOf panics each time, though the application builds its services.
package servicetype

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/app/services"
)

// Analyzer reports services that laravel.ServicesOf can't find by their type.
var Analyzer = &analysis.Analyzer{
	Name:     "servicetype",
	Doc:      "report services built as a type that laravel.ServicesOf doesn't ask for: laravel.BuildServices(services.New) keeps a *Services, whether New returns a Services or a *Services, so laravel.ServicesOf[Services] panics",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/services/#servicetype",
	Requires: []*analysis.Analyzer{services.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		services.Run(pass)

		return nil, nil
	},
}
