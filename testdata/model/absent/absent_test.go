package absent

import (
	"net/http/httptest"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// TestZero writes a zero value on purpose, which no analyzer reports.
func TestZero(t *testing.T) {
	r := web.NewRequest(httptest.NewRequest("GET", "/", nil))
	form, err := r.Validate[Changes]()
	if err != nil {
		t.Fatal(err)
	}
	_ = model.Update(r, &Post{}, db.Values{"title": form.Title.Value})
}
