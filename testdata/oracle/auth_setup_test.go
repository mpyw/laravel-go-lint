package oracle_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/guards/providers"
	"example.com/app/auth/guards/stacks"
	"example.com/app/auth/guards/verify"
	"example.com/app/auth/session/misspelled"
	"example.com/app/auth/session/provided"
	"example.com/app/auth/session/unkeyed"
	"example.com/app/auth/session/unmailed"
)

// The reports of authsetup, and those of modelcolumn on the guards of a whole program,
// aren't areas of the oracle: each needs an application of its own.

// setUp gives an application with options, which it closes when the test ends.
func setUp(t *testing.T, options laravel.Options) (*laravel.App, error) {
	options.Config, options.Drivers, options.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
	app, err := laravel.New(options)
	if err == nil {
		t.Cleanup(func() { _ = app.Close() })
	}

	return app, err
}

// inRoute gives what run panics with in a request to path of an application with options,
// whose web routes add registers. The application would recover the panic, so the route
// keeps it.
func inRoute(t *testing.T, options laravel.Options, path string, run func(r *web.Request)) (message string) {
	reached := false
	options.Routes = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get(path, func(r *web.Request) *web.Response {
			reached = true
			message = panicOf(func() { run(r) })

			return web.Text("")
		})
	}}
	app, err := setUp(t, options)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
	if !reached {
		t.Fatalf("the route isn't reached: %d %s", response.Code, response.Body)
	}

	return message
}

// TestModelUsersPanicsForTheColumnsOfAProgram runs each case of the programs with a column
// that their user model lacks. The framework panics with the words of the report at the
// case, or at the middleware for a login.
func TestModelUsersPanicsForTheColumnsOfAProgram(t *testing.T) {
	programs := []struct {
		command    string
		middleware func(*laravel.Middleware, *config.Config)
		cases      []func(*web.Request)
		clean      []func(*web.Request)
		users      []laravel.UserProvider
	}{
		{"auth/session/misspelledapp", misspelled.Middleware, misspelled.Cases, nil, nil},
		{"auth/session/unmailedapp", unmailed.Middleware, unmailed.Cases, nil, nil},
		{"auth/session/unkeyedapp", unkeyed.Middleware, unkeyed.Cases, unkeyed.Clean, nil},
		{"auth/session/providedapp", provided.Middleware, provided.Cases, provided.Clean, []laravel.UserProvider{
			laravel.Users[provided.Member](provided.Accounts{auth.ModelUsers[provided.Member]{Username: "handle"}}),
		}},
	}
	for _, program := range programs {
		t.Run(program.command, func(t *testing.T) {
			wants := wantsOfMain(t, program.command)
			reported := map[*regexp.Regexp]bool{}
			for i, c := range program.cases {
				got := inRoute(t, laravel.Options{Middleware: program.middleware, Users: program.users}, "/case", c)
				words, ok := strings.CutPrefix(got, "model: ")
				if want := matching(wants, words); ok && want != nil {
					// Every want with these words is one of the case's.
					for _, w := range wants {
						reported[w] = reported[w] || w.String() == want.String()
					}
					continue
				}
				t.Errorf("case %d panics with %q, not with any of %v", i, got, wants)
			}
			for _, w := range wants {
				if !reported[w] {
					t.Errorf("no case panics with %v", w)
				}
			}
			for i, c := range program.clean {
				if got := inRoute(t, laravel.Options{Middleware: program.middleware, Users: program.users}, "/case", c); got != "" {
					t.Errorf("clean case %d panics with %q", i, got)
				}
			}
		})
	}
}

// wantsOfMain gives the wants at the main function of the command in a folder of testdata,
// whose hints name the places of the reports.
func wantsOfMain(t *testing.T, folder string) []*regexp.Regexp {
	t.Helper()
	file, err := filepath.Abs(filepath.Join("..", folder, filepath.Base(folder)+".go"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "main" {
			if wants := wantsAt(t, file, 1+strings.Count(string(source[:fn.Pos()]), "\n")); len(wants) > 0 {
				return wants
			}
		}
	}
	t.Fatalf("%s has no want", file)

	return nil
}

// TestALaterSessionTakesThePlaceOfAnEarlier runs an application with each case of package
// stacks, and reads the logged-in user as the type that the report names. The guard of
// that type isn't there.
func TestALaterSessionTakesThePlaceOfAnEarlier(t *testing.T) {
	readers := map[string]func(r *web.Request){
		"User":  func(r *web.Request) { auth.User[people.User](r.Context()) },
		"Admin": func(r *web.Request) { auth.User[people.Admin](r.Context()) },
	}
	named := regexp.MustCompile(`people\\\.(User|Admin)\\\] logs`)
	lost := func(t *testing.T, want *regexp.Regexp, got string) {
		user := named.FindStringSubmatch(want.String())[1]
		if !strings.HasPrefix(got, "auth: this route's authentication logs in ") || !strings.HasSuffix(got, "not people."+user) {
			t.Errorf("reading a people.%s panics with %q", user, got)
		}
	}
	for _, c := range stacks.Middleware {
		file, line := startOf(c)
		for _, want := range wantsAt(t, file, line) {
			lost(t, want, inRoute(t, laravel.Options{Middleware: c}, "/case", readers[named.FindStringSubmatch(want.String())[1]]))
		}
	}
	for i, c := range stacks.Clean {
		if got := inRoute(t, laravel.Options{Middleware: c}, "/case", readers["User"]); got != "" {
			t.Errorf("clean case %d panics with %q", i, got)
		}
	}
	t.Run("route", func(t *testing.T) {
		got := ""
		app, err := setUp(t, laravel.Options{Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			stacks.Routes(route, func(r *web.Request) *web.Response {
				got = panicOf(func() { readers["User"](r) })

				return web.Text("")
			})
		}}})
		if err != nil {
			t.Fatal(err)
		}
		app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/both", nil))
		file, line := startOf(stacks.Routes)
		for _, want := range wantsAt(t, file, line) {
			lost(t, want, got)
		}
	})
}

// TestTwoProvidersOfOneTypeStopTheBoot gives laravel.New each case of package providers.
func TestTwoProvidersOfOneTypeStopTheBoot(t *testing.T) {
	refused := func(t *testing.T, c func() laravel.Options) string {
		_, err := setUp(t, c())
		if err == nil {
			return ""
		}
		words, ok := strings.CutPrefix(err.Error(), "laravel: ")
		if !ok {
			t.Fatal(err)
		}

		return words
	}
	for i, c := range providers.Cases {
		file, line := startOf(c)
		if want, got := wantsAt(t, file, line), refused(t, c); matching(want, got) == nil {
			t.Errorf("case %d gives %q, not %v", i, got, want)
		}
	}
	for i, c := range providers.Clean {
		if got := refused(t, c); got != "" {
			t.Errorf("clean case %d gives %q", i, got)
		}
	}
	for i, c := range providers.Unsure {
		if got := refused(t, c); !strings.Contains(got, "Options.Users has two") {
			t.Errorf("unsure case %d gives %q", i, got)
		}
	}
}

// verification gives the error of verify, a call of auth.VerifyEmail for U, in a request
// that follows the link that auth signs for a user.
func verification[U auth.MustVerifyEmail](t *testing.T, verifies func(*web.Request) error) error {
	var (
		link string
		got  error
		user U
	)
	guard := auth.Via(func(*web.Request) (*U, error) { return &user, nil })
	app, err := setUp(t, laravel.Options{Users: verify.Options.Users, Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get("/link", func(r *web.Request) *web.Response {
			link, got = auth.VerificationLink(r, &user)

			return web.Text("")
		})
		route.Middleware(guard).Get("/email/verify/{id}/{hash}", func(r *web.Request) *web.Response {
			got = verifies(r)

			return web.Text("")
		}).Name("verification.verify")
	}}})
	if err != nil {
		t.Fatal(err)
	}
	app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/link", nil))
	if got != nil || link == "" {
		t.Fatalf("no link: %v", got)
	}
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest("GET", link, nil))

	return got
}

// TestAProviderWithoutMarkEmailAsVerifiedStoresNoVerification follows a verification link
// for each user type of package verify.
func TestAProviderWithoutMarkEmailAsVerifiedStoresNoVerification(t *testing.T) {
	wants := wantsOfMain(t, "auth/guards/verifyapp")
	errs := []error{
		verification[verify.Lacking](t, verify.Cases[0]),
		verification[verify.Misshaped](t, verify.Cases[1]),
		verification[verify.Pointed](t, verify.Cases[2]),
	}
	for i, err := range errs {
		if err == nil {
			t.Errorf("case %d verifies", i)
			continue
		}
		words, ok := strings.CutPrefix(err.Error(), "auth: ")
		if !ok || !wants[i].MatchString(words) {
			t.Errorf("case %d gives %q, not %v", i, words, wants[i])
		}
	}
	if err := verification[verify.Stored](t, verify.Cases[3]); err != nil {
		t.Errorf("a provider that stores verifications gives %v", err)
	}
}
