// Package dbtransaction defines an analyzer that reports the queries that run
// outside the transaction around them, such as one with a handler's request
// inside the callback of db.Transaction. It is github.com/mpyw/txbypass, under
// a name of this repository. A program can't run txbypass.Analyzer beside it in
// one multichecker, which refuses two analyzers with the same facts.
package dbtransaction

import (
	"github.com/mpyw/txbypass"
	"golang.org/x/tools/go/analysis"
)

// bypass is an analyzer of its own, not txbypass.Analyzer, whose flags every
// program that imports it shares. New fails only on settings that it can't
// read, and there are none.
var bypass, _ = txbypass.New(txbypass.Config{})

// Analyzer reports what is used outside the transaction around it.
var Analyzer = &analysis.Analyzer{
	Name:       "dbtransaction",
	Doc:        "report the queries that run outside the transaction around them, such as one given the request instead of the ctx that db.Transaction gives its callback, as txbypass does",
	URL:        "https://mpyw.github.io/laravel-go-lint/latest/database/#dbtransaction",
	Requires:   bypass.Requires,
	FactTypes:  bypass.FactTypes,
	ResultType: bypass.ResultType,
	Run:        bypass.Run,
}
