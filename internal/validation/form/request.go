// What a call of web.Request asks of a form is asked by the walks of form.go,
// bind.go, and authorize.go, so it joins their namespace.
//
//declscope:namespace form

package form

import "go/types"

// Bound returns the problem that each call of web.Request, such as Bind, panics
// on first for t, or nil. The call walks t with dot.CheckSometimes
// (internal/dot/struct.go:201), which refuses a misplaced Sometimes, and then
// with checkBindSchema (web/bind.go:157), which refuses a type that input can't
// bind to. One that only binds the form looks for nothing else.
func Bound(t types.Type) *Problem {
	found, _ := boundWalks(t)

	return found
}

// boundWalks is Bound, and reports also whether one of the two walks ends before
// it is over, with found or without.
func boundWalks(t types.Type) (found *Problem, ended bool) {
	var w walk
	if w.visit(t, false, nil, nil) {
		return w.found, true
	}
	var b bindWalk
	ended = b.visit(t, bindField{})

	return b.found, ended
}

// Requested returns the problem that a validating call of web.Request, such as
// Validate, panics on for the struct type t, or nil. The call walks t as Bound
// says, and then with checkAuthorizeSchema. It then runs the form's Authorize
// methods, and walks last with checkSchema. A Problem doesn't hold an Authorize
// method that runs on nil, so Requested returns nil when one may come first.
// given is Validated's.
func Requested(t types.Type, given bool) *Problem {
	if found, ended := boundWalks(t); ended {
		return found
	}
	var a authorizeWalk
	if a.visit(t, nil, authorizeAt{}) || mayRunOnNil(t) {
		return a.found
	}
	w := walk{schema: true, request: true, given: given}
	w.visit(t, false, nil, nil)

	return w.found
}
