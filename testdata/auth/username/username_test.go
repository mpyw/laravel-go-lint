package username

import "go.laravel.com/auth"

// A test may set a Username that no provider looks up.
var _ = auth.Session[Member]{Username: "handle"}
