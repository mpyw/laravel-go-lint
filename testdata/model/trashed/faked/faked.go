// Package faked sets deleted_at, and only a test of the command server imports it. So it
// hides no report of the program.
package faked

import (
	"time"

	"example.com/app/model/trashed/models"
)

// Trashed gives a post that was deleted.
func Trashed() *models.Post {
	now := time.Now()

	return &models.Post{DeletedAt: &now}
}
