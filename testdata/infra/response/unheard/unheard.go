// Command unheard is an application that leaves its HTTP client as it is, above a package that
// drops responses.
package main

import (
	"go.laravel.com"

	"example.com/app/infra/response/sent"
)

func main() { // want `^a status such as 500 from the Post at example\.com/app/infra/response/sent/sent\.go:19 goes unnoticed, since the response is dropped and the error is nil for any status: call httpclient\.EnsureSuccessful\(\)\.Post instead$` `^a status such as 500 from the Post at example\.com/app/infra/response/sent/sent\.go:25 goes unnoticed, since the response is dropped and the error is nil for any status: call EnsureSuccessful\(\) before Post$` `^a status such as 500 from the Put at example\.com/app/infra/response/sent/sent\.go:33 goes unnoticed, since the response is dropped and the error is nil for any status: call EnsureSuccessful\(\) before Put$`
	_ = laravel.Options{Config: nil}
	_ = sent.Cases
}
