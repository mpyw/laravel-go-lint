package unrun

import (
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"
)

// TestInput reads a form without its rules, which no analyzer reports.
func TestInput(t *testing.T) {
	_, _ = web.NewRequest(httptest.NewRequest("GET", "/", nil)).Bind[storePost]()
}
