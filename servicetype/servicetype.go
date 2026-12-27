// Package servicetype defines an analyzer that reports the services of an
// application that laravel.ServicesOf asks for as another type than the application
// keeps, such as a Services where it holds a *Services. ServicesOf panics each time,
// though the application builds its services.
//
// Services that laravel.BuildServices keeps are reported at its call. Those that another
// function returns are reported in the program, package main.
package servicetype

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/app/services"
)

// Analyzer reports services that laravel.ServicesOf can't find by their type.
var Analyzer = &analysis.Analyzer{
	Name:     "servicetype",
	Doc:      "report services built as a type that laravel.ServicesOf doesn't ask for: laravel.BuildServices(services.New) keeps a *Services, whether New returns a Services or a *Services, so laravel.ServicesOf[Services] panics, as does laravel.ServicesOf[*Services] in a program whose laravel.Options.Services returns a Services",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/services/#servicetype",
	Requires: []*analysis.Analyzer{services.Analyzer, services.PlainAnalyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		services.Run(pass)

		return nil, nil
	},
}
