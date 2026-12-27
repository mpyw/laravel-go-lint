// Package site gives an application the list of the package jobs. It has no report on what
// the package onlypointer dispatches, which has one of its own.
package site

import (
	"go.laravel.com"

	_ "example.com/app/queue/onlypointer" // It dispatches the jobs.
	"example.com/app/queue/onlypointer/jobs"
)

// Options are those of the application.
func Options() laravel.Options { return laravel.Options{Jobs: jobs.All} }
