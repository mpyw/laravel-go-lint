// Command server is a program whose packages delete models, and never set deleted_at.
package main

import (
	"context"

	"go.laravel.com/model"

	"example.com/app/model/trashed/lost"
	"example.com/app/model/trashed/models"
)

func main() { // want `^model\.Delete at example\.com/app/model/trashed/handlers/handlers\.go:14, example\.com/app/model/trashed/handlers/handlers\.go:18, example\.com/app/model/trashed/lost/lost\.go:53 removes the rows of models\.Post for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at$` `^model\.Destroy at example\.com/app/model/trashed/handlers/handlers\.go:22 removes the rows of models\.Comment for good` `^the Delete method of model\.Builder at example\.com/app/model/trashed/handlers/handlers\.go:26 removes the rows of models\.Reply for good` `^model\.Delete at example\.com/app/model/trashed/handlers/handlers\.go:55 removes the rows of models\.Reply for good`
	_ = lost.Options()
	_ = moveToTrash
}

// moveToTrash is in the program itself, so it has the report.
func moveToTrash(ctx context.Context, post *models.Post) error {
	return model.Delete(ctx, post) // want `^model\.Delete removes the rows of models\.Post for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at$`
}
