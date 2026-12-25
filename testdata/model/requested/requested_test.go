package requested

import (
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/web"
)

// A test may send an ID on purpose.
func chosen(r *web.Request, t *testing.T) {
	post, err := r.Bind[Post]()
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(r, &post); err != nil {
		t.Fatal(err)
	}
}

var _ = chosen
