package exposed

import (
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
)

// A test may show what a response holds.
func TestShown(t *testing.T) {
	user, err := model.Find[models.User](t.Context(), 1)
	t.Log(web.JSON(user), err)
}
