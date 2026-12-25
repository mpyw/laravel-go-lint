package status

import (
	"fmt"

	"go.laravel.com/web"
)

// Upstream holds the status that another server gave.
type Upstream struct{ Status int }

func (u Upstream) Error() string { return fmt.Sprint(u.Status) }

// StatusCode returns u.Status, which may be anything.
func (u Upstream) StatusCode() int { return u.Status }

// Tried returns 200 in one of its branches.
type Tried struct{ OK bool }

func (Tried) Error() string { return "tried" }

// StatusCode returns 200 or 500.
func (t Tried) StatusCode() int {
	if t.OK {
		return 200
	}

	return 500
}

// Response is no error, so the framework never asks for its status.
type Response struct{}

// StatusCode returns 200.
func (Response) StatusCode() int { return 200 }

// Named has a StatusCode of its own meaning.
type Named struct{}

func (Named) Error() string { return "named" }

// StatusCode returns a word.
func (Named) StatusCode() string { return "200" }

// Unsure gives a status that isn't a constant.
func Unsure(status int) []*web.Response {
	abort := web.Abort

	return []*web.Response{web.Abort(status), web.Abortf(status, "%w", errNone), web.Fail(web.Errorf(status, "x")), abort(200)}
}

// Silent says nothing: its StatusCode has no result, and no statement.
type Silent struct{}

func (Silent) Error() string { return "silent" }

func (Silent) StatusCode() {}
