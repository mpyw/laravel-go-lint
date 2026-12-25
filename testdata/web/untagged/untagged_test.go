package untagged

import (
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"
)

// TestInput reads a form with tags, which no analyzer reports.
func TestInput(t *testing.T) {
	var form struct {
		Email string `validate:"required"`
	}
	_ = web.NewRequest(httptest.NewRequest("GET", "/", nil)).ValidateInto(&form)
}
