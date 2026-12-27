package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
)

// fake has the type that the program asks for, and is of a test's application.
var fake = laravel.Options{Services: func(*config.Env, *laravel.App) any { return build(nil, nil) }}

func build(*config.Env, *laravel.App) any { return &services{} }

var _ = fake
