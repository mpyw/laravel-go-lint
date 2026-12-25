// Package status gives error responses a status that the framework doesn't
// keep. The oracle sends each handler of Handlers a request, and reads the
// status of the answer.
package status

import (
	"errors"
	"net/http"

	"go.laravel.com/web"
)

const moved = http.StatusMovedPermanently

func aborted(*web.Request) *web.Response {
	return web.Abort(http.StatusFound) // want `web.Abort answers with a 500, not a 302, since the framework keeps a status from 400 to 599 alone: use web.Redirect`
}

func formatted(*web.Request) *web.Response {
	return web.Abortf(200, "Done %d times.", 1) // want `web.Abortf answers with a 500, not a 200, since the framework keeps a status from 400 to 599 alone: use a response that is no error, such as web.Text with WithStatus\(200\)`
}

func returned(*web.Request) *web.Response {
	return web.Fail(web.Errorf(moved, "Moved.")) // want `the error of web.Errorf answers with a 500, not a 301, since the framework keeps a status from 400 to 599 alone$`
}

func beyond(*web.Request) *web.Response {
	return web.Abort(600) // want `web.Abort answers with a 500, not a 600, since the framework keeps a status from 400 to 599 alone: give it such a status`
}

func permanent(*web.Request) *web.Response {
	return web.Abort(moved) // want `web.Abort answers with a 500, not a 301, since the framework keeps a status from 400 to 599 alone: use web.Redirect with WithStatus\(301\)`
}

func unmodified(*web.Request) *web.Response {
	return web.Abort(http.StatusNotModified) // want `web.Abort answers with a 500, not a 304, since the framework keeps a status from 400 to 599 alone$`
}

// Three are written as the reports say.
func found(*web.Request) *web.Response { return web.Redirect("/") }

func foundForGood(*web.Request) *web.Response { return web.Redirect("/").WithStatus(301) }

func done(*web.Request) *web.Response { return web.Text("Done 1 times.").WithStatus(200) }

// Beyond has a status that no response has.
type Beyond struct{}

func (Beyond) Error() string { return "beyond" }

// StatusCode returns 600.
func (Beyond) StatusCode() int {
	return 600 // want `this error answers with a 500, not a 600, since the framework keeps a status from 400 to 599 alone: return such a status`
}

func failed(*web.Request) *web.Response { return web.Fail(Beyond{}) }

// Redirected is an error whose status the framework doesn't keep.
type Redirected struct{}

func (Redirected) Error() string { return "redirected" }

// StatusCode returns 302.
func (Redirected) StatusCode() int {
	return http.StatusFound // want `this error answers with a 500, not a 302, since the framework keeps a status from 400 to 599 alone$`
}

func redirected(*web.Request) *web.Response { return web.Fail(Redirected{}) }

// Accepted has its methods on a pointer.
type Accepted struct{ Name string }

func (e *Accepted) Error() string { return e.Name }

// StatusCode returns 202.
func (e *Accepted) StatusCode() int {
	return 202 // want `this error answers with a 500, not a 202, since the framework keeps a status from 400 to 599 alone$`
}

func accepted(*web.Request) *web.Response { return web.Fail(&Accepted{"queued"}) }

// The statuses from 400 to 599 are kept.
func missing(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) }

func lowest(*web.Request) *web.Response { return web.Abort(400) }

func highest(*web.Request) *web.Response { return web.Abort(599) }

// Unstated returns 0 to say that it has no status.
type Unstated struct{}

func (Unstated) Error() string { return "unstated" }

// StatusCode returns 0.
func (Unstated) StatusCode() int { return 0 }

func unstated(*web.Request) *web.Response { return web.Fail(Unstated{}) }

// Teapot returns a status that is kept.
type Teapot struct{}

func (Teapot) Error() string { return "teapot" }

// StatusCode returns 418.
func (Teapot) StatusCode() int { return http.StatusTeapot }

func teapot(*web.Request) *web.Response { return web.Fail(Teapot{}) }

// Rendered answers for itself, so its status isn't read.
type Rendered struct{}

func (Rendered) Error() string { return "rendered" }

// StatusCode returns 302.
func (Rendered) StatusCode() int { return http.StatusFound }

// Respond renders the answer.
func (Rendered) Respond(*web.Request) *web.Response { return web.Redirect("/") }

func rendered(*web.Request) *web.Response { return web.Fail(Rendered{}) }

// A Case is a handler, and the function that holds its want when it has one.
type Case struct {
	Handler func(*web.Request) *web.Response
	At      any
	// Status is what the framework answers without a kernel.
	Status int
}

// Cases are the handlers that the oracle runs.
var Cases = []Case{
	{aborted, aborted, 500},
	{formatted, formatted, 500},
	{returned, returned, 500},
	{beyond, beyond, 500},
	{permanent, permanent, 500},
	{unmodified, unmodified, 500},
	{found, found, 302},
	{foundForGood, foundForGood, 301},
	{done, done, 200},
	{failed, Beyond.StatusCode, 500},
	{redirected, Redirected.StatusCode, 500},
	{accepted, (*Accepted).StatusCode, 500},
	{missing, missing, 404},
	{lowest, lowest, 400},
	{highest, highest, 599},
	// Zero says that there is no status, so it isn't reported.
	{unstated, unstated, 500},
	{teapot, teapot, 418},
	// Without a kernel nothing calls Respond, which answers in an application.
	{rendered, rendered, 500},
}

var errNone = errors.New("none")
