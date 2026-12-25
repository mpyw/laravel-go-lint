// Package client is no code of a web application: its StatusCode is its own.
package client

// Refused is the answer of another server.
type Refused struct{}

func (Refused) Error() string { return "refused" }

// StatusCode returns 200.
func (Refused) StatusCode() int { return 200 }
