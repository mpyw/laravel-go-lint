package onlypointer

import "go.laravel.com"

var (
	_       = laravel.Options{Jobs: []any{&Tested{}}}
	forTest = []any{&Tested{}}
	_       = forTest
)
