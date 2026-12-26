package validationform_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/validationform"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, validationform.Analyzer,
		"example.com/app/validation/command", "example.com/app/validation/naming", "example.com/app/validation/shared", "example.com/app/validation/sometimes",
		"example.com/app/validation/signature", "example.com/app/validation/signature/given", "example.com/app/validation/signature/order",
		"example.com/app/validation/signature/own", "example.com/app/validation/signature/nested", "example.com/app/validation/signature/request",
		"example.com/app/validation/signature/unsure", "example.com/app/validation/signature/embed")
}
