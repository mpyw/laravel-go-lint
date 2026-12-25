package oracle_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"example.com/app/auth/unenforced"
	"example.com/app/auth/user"
	"example.com/app/web/unasked"
)

// TestADroppedCheckRefusesNobody runs each case of package unenforced as a member that its
// check refuses. The code after the check must run when the case drops the outcome, which a
// want says, and must not run when it follows the report. Then it runs what follows the
// report as the owner, whom the check must let in.
//
// unenforced.Silent isn't here: the analyzer is silent on it.
func TestADroppedCheckRefusesNobody(t *testing.T) {
	visit := userVisitor(t)
	reaches := func(t *testing.T, run func(r *web.Request), id int64) bool {
		unenforced.Done = false
		path := "/member"
		if id == 0 {
			path = "/guest"
		}
		got := visit(path, "", func(r *web.Request) {
			if id != 0 {
				r = r.WithContext(auth.WithUser(r.Context(), &user.Member{ID: id}))
			}
			run(r)
		})
		if got != nil {
			t.Errorf("the case panics with %v", got)
		}

		return unenforced.Done
	}
	check := func(name string, dropped any, broken, fixed func(r *web.Request), stranger int64) {
		file, line := placeOf(dropped)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			if !reaches(t, broken, stranger) {
				t.Error("an analyzer says that the check refuses nobody, but the code after it doesn't run")
			}
			if reaches(t, fixed, stranger) {
				t.Error("the code after the check runs for a stranger, though the case follows the report")
			}
			if stranger != 0 && !reaches(t, fixed, 2) {
				t.Error("the check refuses the owner")
			}
		})
	}
	handle := func(h unenforced.Handler) func(r *web.Request) {
		return func(r *web.Request) { h(r) }
	}
	for _, c := range unenforced.Handlers {
		check("Handlers", c.Dropped, handle(c.Dropped), handle(c.Kept), 1)
	}
	for _, c := range unenforced.Strangers {
		check("Strangers", c.Dropped, handle(c.Dropped), handle(c.Kept), 0)
	}
	for _, c := range unenforced.Failings {
		fail := func(f unenforced.Failing) func(r *web.Request) {
			return func(r *web.Request) { _ = f(context.Context(r)) }
		}
		check("Failings", c.Dropped, fail(c.Dropped), fail(c.Kept), 1)
	}
	for _, c := range unenforced.Plains {
		plain := func(f unenforced.Plain) func(r *web.Request) {
			return func(r *web.Request) { f(r) }
		}
		check("Plains", c.Dropped, plain(c.Dropped), plain(c.Kept), 1)
	}
}

// TestAReadFormIsNotAuthorized runs each case of package unasked, whose forms refuse
// everyone. A call with a want must run no Authorize method, and give no error. The call that
// the report names must run it once, and give its denial.
//
// unasked.Silent isn't here: the analyzer is silent on it.
func TestAReadFormIsNotAuthorized(t *testing.T) {
	visit := userVisitor(t)
	run := func(t *testing.T, read func(r *web.Request) error) (asked int, err error) {
		unasked.Asked = 0
		if got := visit("/guest", "", func(r *web.Request) { err = read(r) }); got != nil {
			t.Errorf("the case panics with %v", got)
		}

		return unasked.Asked, err
	}
	for _, c := range unasked.Cases {
		file, line := placeOf(c.Skipped)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			if asked, err := run(t, c.Skipped); asked != 0 || err != nil {
				t.Errorf("an analyzer says that the call runs no Authorize method, but %d ran, and it gives %v", asked, err)
			}
			if asked, err := run(t, c.Asking); asked != 1 || web.StatusOf(err) != 403 {
				t.Errorf("the call that the report names runs the method %d times, and gives %v", asked, err)
			}
		})
	}
}
