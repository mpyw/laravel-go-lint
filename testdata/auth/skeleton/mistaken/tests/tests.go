// Package tests builds the application for its tests.
package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"example.com/app/auth/skeleton/mistaken/bootstrap"
)

// New is the application of main.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return laraveltest.New(t, bootstrap.Options(), append([]laraveltest.Option{laraveltest.RefreshDatabase}, with...)...)
}
