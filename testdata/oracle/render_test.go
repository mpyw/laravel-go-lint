package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"example.com/app/web/headprop"
	"example.com/app/web/propfunc"
	"example.com/app/web/shape"
	"example.com/app/web/title"
	"example.com/app/web/unfilled"
)

// rendered answers an Inertia visit with page, on a route with the middleware m,
// and returns what failed the response, or nil.
func rendered(m inertia.Middleware, page web.Handler) error {
	m.Version = func(*web.Request) string { return "v1" }
	var cause error
	visit := httptest.NewRequest("GET", "/", nil)
	visit.Header.Set("X-Inertia", "true")
	visit.Header.Set("X-Inertia-Version", "v1")
	kernel(func(r *web.Request) *web.Response {
		res := page.Through(m).Respond(r)
		cause = res.Cause()

		return res
	}).ServeHTTP(httptest.NewRecorder(), visit)

	return cause
}

// blank is a page without props of its own.
func blank(*web.Request) *web.Response { return inertia.Render("Blank") }

// renderArea is the cases of a page's head: the props that take its name, the
// title templates, and the schemas without a type, and of pages that aren't a
// struct. The Unsure functions aren't here: the analyzer is silent on
// them, and most fail. Each case without a report must render, so any failure is one
// that an analyzer should report.
var renderArea = func() area {
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
	}
	// A case only notes how the page failed, since it can't return it.
	var failed error
	add := func(name string, origin any, m inertia.Middleware, page web.Handler) {
		a.groups[name] = append(a.groups[name], func() { failed = rendered(m, page) })
		a.origins[name] = append(a.origins[name], origin)
	}
	for _, page := range headprop.Pages {
		add("web/headprop.Pages", page, inertia.Middleware{}, page)
	}
	for _, m := range headprop.Shares {
		add("web/headprop.Shares", m.Share, m, blank)
	}
	for _, page := range title.Pages {
		add("web/title.Pages", page, inertia.Middleware{}, page)
	}
	for _, page := range shape.Pages {
		add("web/shape.Pages", page, inertia.Middleware{}, page)
	}
	a.outcome = func(run func()) (string, bool) {
		run()
		if failed == nil {
			return "", false
		}
		got := failed.Error()
		if panicked, ok := errors.AsType[*web.PanicError](failed); ok {
			got = fmt.Sprint(panicked.Value)
		}
		got = strings.TrimPrefix(strings.TrimPrefix(got, "inertia: "), "head: ")

		return got, true
	}

	return a
}()

// failingFunction finds the type of the function in a report of inertiapage.
var failingFunction = regexp.MustCompile(`can't call (?:its field \w+, )?an? (.+?)(?:, but only .*|: (?:make|declare) .*)?\$$`)

// TestAPropFunctionThatIsntCalledFailsThePage runs each case of package propfunc.
// The words of a report are ours, since encoding/json/v2 picks one of its own at
// random. The framework must fail to encode a value of the type that the report
// names, or, for a scroll prop, say that the value isn't a page of items. A case
// without a report must render, which it does only when each function in it was
// called.
func TestAPropFunctionThatIsntCalledFailsThePage(t *testing.T) {
	check := func(name string, origin any, m inertia.Middleware, page web.Handler) {
		file, line := placeOf(origin)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			err := rendered(m, page)
			wants := wantsAt(t, file, line)
			if len(wants) == 0 {
				if err != nil {
					t.Errorf("no analyzer reports the page, but it fails with %q", err)
				}
				return
			}
			if err == nil {
				t.Fatal("an analyzer reports the page, but it renders")
			}
			if len(wants) != 1 {
				t.Fatalf("the page can fail on only one of the %d reports: give each a case of its own", len(wants))
			}
			// A want is a pattern, and a type in it has only escaped characters but
			// for the arguments of a generic one.
			typ := failingFunction.FindStringSubmatch(wants[0].String())[1]
			encoding := regexp.MustCompile(`^inertia: encoding the props of \w+: json: .* marshal from Go ` + typ + `(?: |$)`)
			scroll := regexp.MustCompile(`^inertia: the scroll prop \w+ is a ` + typ + `, which isn't a page of items: `)
			if !encoding.MatchString(err.Error()) && !scroll.MatchString(err.Error()) {
				t.Errorf("the page fails with %q, which isn't about the function that the report names", err)
			}
		})
	}
	for _, page := range propfunc.Pages {
		check("Pages", page, inertia.Middleware{}, page)
	}
	for _, m := range propfunc.Shares {
		check("Shares", m.Share, m, blank)
	}
	check("Method", propfunc.Store.Share, propfunc.Method, blank)
}

// TestAPageWithAnEmptyValueFailsToRender runs each case of package unfilled. The
// words of its reports are ours. A case with a report must fail for the value
// that the report names, and one without must render.
func TestAPageWithAnEmptyValueFailsToRender(t *testing.T) {
	// What the framework says, by what the report says.
	words := []struct{ ours, theirs string }{
		{"isn't a paginator", "which isn't a page of items"},
		{"empty", "leave the field out instead"},
	}
	for _, page := range unfilled.Cases {
		file, line := placeOf(page)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			err := rendered(inertia.Middleware{}, page)
			wants := wantsAt(t, file, line)
			switch {
			case len(wants) == 0 && err != nil:
				t.Errorf("no analyzer reports the page, but it fails with %q", err)
			case len(wants) == 0:
			case err == nil:
				t.Fatal("an analyzer reports the page, but it renders")
			default:
				for _, w := range words {
					if strings.Contains(wants[0].String(), w.ours) && !strings.Contains(err.Error(), w.theirs) {
						t.Errorf("the page fails with %q, not with %q", err, w.theirs)
					}
				}
			}
		})
	}
}
