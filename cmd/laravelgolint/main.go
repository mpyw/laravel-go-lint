// Command laravelgolint reports, before a program runs, the mistakes that
// Laravel for Go (go.laravel.com) panics on at run time. Today it checks
// go.laravel.com/model: the relationship and column names that calls pass,
// and the model and db struct tags that declare them. It checks the cron
// fields, times, and options of go.laravel.com/schedule tasks, which stop the
// application from booting.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/mpyw/laravel-go-lint/analyzers"
)

func main() {
	multichecker.Main(analyzers.All...)
}
