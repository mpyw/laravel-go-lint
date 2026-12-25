package unasked

import (
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/web"
)

// TestInput reads a form as any user, which no analyzer reports.
func TestInput(t *testing.T) {
	request := httptest.NewRequest("POST", "/", strings.NewReader(`{"title": "a"}`))
	request.Header.Set("Content-Type", "application/json")
	form, err := web.NewRequest(request).Bind[UpdatePost]()
	if err != nil || form.Title != "a" {
		t.Errorf("the form is %v, %v", form, err)
	}
}
