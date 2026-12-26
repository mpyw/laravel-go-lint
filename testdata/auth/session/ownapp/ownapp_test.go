package main

import (
	"testing"

	"go.laravel.com"
)

// TestNew starts another application, which is no part of the program.
func TestNew(*testing.T) { _, _ = laravel.New(laravel.Options{}) }
