// Command command holds a form of package main. Reflection prints main for its
// import path. The oracle can't import it. TestTypeStringOfACommandIsReflects
// holds the text to reflection's.
package main

import (
	"net/http/httptest"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type address struct {
	City string `json:"city"`
}

type form struct {
	Homes []validation.Sometimes[address] `json:"homes"` // want `validation\.Sometimes\[main\.address\] can only be used as a direct struct field(?<hint> \(declare Homes as validation\.Sometimes\[\[\]main\.address\]\))$`
}

func main() {
	_, _ = web.NewRequest(httptest.NewRequest("GET", "/", nil)).Bind[form]()
}
