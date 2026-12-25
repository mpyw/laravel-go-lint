// Package other holds a variable of another package.
package other

import "go.laravel.com/validation"

// Last is the title that was sent last.
var Last validation.Sometimes[string]
