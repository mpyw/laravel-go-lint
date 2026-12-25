package uploadname

import (
	"testing"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// A test may name a file as it likes.
func TestUpload(t *testing.T) {
	photo := &web.Upload{Name: "a.png"}
	photo.StoreAs(t.Context(), storage.Use("public"), "avatars", photo.Name)
}
