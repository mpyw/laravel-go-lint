// Package started has a function called main, which isn't a program's.
package started

import (
	"context"

	"go.laravel.com/config"
)

// Main is main, for the oracle.
var Main = main

func main() {
	_ = config.From(context.Background()) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)$`
}
