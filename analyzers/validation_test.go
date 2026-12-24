package analyzers_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/validationform"
	"github.com/mpyw/laravel-go-lint/validationrule"
)

// TestValidationAnalyzersReportOnlyTheWants runs the two analyzers as one
// over the fixtures of both. Each analyzer's own test runs only the fixtures
// that hold its wants, but both read some calls there, such as a
// validation.Validate of a form with a misplaced Sometimes and with rules. So
// this fails when one reports something in the other's fixtures.
func TestValidationAnalyzersReportOnlyTheWants(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	both := &analysis.Analyzer{
		Name:     "validation",
		Doc:      "run validationform and validationrule",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			for _, a := range []*analysis.Analyzer{validationform.Analyzer, validationrule.Analyzer} {
				if _, err := a.Run(pass); err != nil {
					return nil, err
				}
			}

			return nil, nil
		},
	}
	analysistest.Run(t, dir, both, "example.com/app/validation/command", "example.com/app/validation/database", "example.com/app/validation/dated", "example.com/app/validation/delimiter", "example.com/app/validation/distinct", "example.com/app/validation/each", "example.com/app/validation/layout", "example.com/app/validation/moment", "example.com/app/validation/naming", "example.com/app/validation/pointer", "example.com/app/validation/regex", "example.com/app/validation/shared", "example.com/app/validation/size", "example.com/app/validation/sometimes", "example.com/app/validation/upload")
}
