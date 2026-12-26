package uploadname

import (
	"testing"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// A test may name a file as it likes, also in a handler of its own.
func TestUpload(t *testing.T) {
	_ = handle
}

func handle(r *web.Request) error {
	form, err := r.Bind[avatar]()
	if err != nil {
		return err
	}
	_, err = form.Photo.StoreAs(r, storage.Use("public"), "avatars", form.Photo.Name)

	return err
}
