package main

import (
	"testing"

	"go.laravel.com"

	"example.com/app/app/loosened/removes"
)

func TestOptions(t *testing.T) {
	t.Log(options.Env)
	removes.Change(&laravel.Middleware{})
}
