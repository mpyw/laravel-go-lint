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
// methods, and walks last with checkSchema. given is Validated's. fresh is whether
// the form is a new one, whose pointers and interfaces are all nil. When it isn't,
// one that has an Authorize method may be nil or not, so Requested returns nil.
func Requested(t types.Type, given, fresh bool) *Problem {
	found, _ := requestWalks(t, given, fresh)

	return found
}

// Accepted reports whether a validating call of web.Request, without rules of its own, is
// certain to panic on no new form of the struct type t. Some embedded types with a Rules
// method stop the walk without a Problem: those that the call may refuse in words that no
// analyzer gives.
func Accepted(t types.Type) bool {
	_, ended := requestWalks(t, false, true)

	return !ended
}

// requestWalks is Requested, and reports also whether one of the walks ends before
// it is over, as boundWalks does.
func requestWalks(t types.Type, given, fresh bool) (found *Problem, ended bool) {
	if found, ended = boundWalks(t); ended {
		return found, true
	}
	var a authorizeWalk
	if a.visit(t, nil, authorizeAt{}) {
		return a.found, true
	}
	if found, ended = authorizeOnNil(t, !fresh); ended {
		return found, true
	}
	w := walk{schema: true, request: true, given: given}
	ended = w.visit(t, false, nil, nil)

	return w.found, ended
}
