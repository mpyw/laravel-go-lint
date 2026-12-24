// Package rate has a decimal that ends the program as it starts, so nothing
// imports it.
package rate

import "go.laravel.com/numeric"

// VAT is a decimal with a comma.
var VAT = numeric.MustParse("0,19") // want `"0,19" isn't a decimal number, such as 19\.99`
