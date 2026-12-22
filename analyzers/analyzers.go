// Package analyzers lists every analyzer of laravel-go-lint, for the
// command and the golangci-lint plugin.
package analyzers

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/builderresult"
	"github.com/mpyw/laravel-go-lint/dbquery"
	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/modelrelation"
	"github.com/mpyw/laravel-go-lint/modeltag"
	"github.com/mpyw/laravel-go-lint/routetable"
	"github.com/mpyw/laravel-go-lint/schedule"
	"github.com/mpyw/laravel-go-lint/validation"
)

// All is every analyzer, grouped by area. The order is stable: add a new
// area's analyzers after the last area's.
var All = []*analysis.Analyzer{
	modelrelation.Analyzer,
	modelcolumn.Analyzer,
	modeltag.Analyzer,
	schedule.Analyzer,
	validation.Analyzer,
	dbquery.Analyzer,
	routetable.Analyzer,
	builderresult.Analyzer,
}
