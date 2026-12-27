package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"net/http"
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
	"go.laravel.com/hash"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/guards/providers"
	"example.com/app/auth/guards/single"
	"example.com/app/auth/guards/stacked"
	"example.com/app/auth/guards/stacks"
	"example.com/app/auth/guards/verify"
	"example.com/app/auth/guards/without"
	"example.com/app/auth/session/misspelled"
	"example.com/app/auth/session/named"
	"example.com/app/auth/session/provided"
	"example.com/app/auth/session/unkeyed"
	"example.com/app/auth/session/unmailed"
)

// The reports of authconfig, and those of modelcolumn on the guards of a whole program,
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
// whose web routes add registers.
func inRoute(t *testing.T, options laravel.Options, path string, run func(r *web.Request)) (message string) {
	options.Routes = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get(path, func(r *web.Request) *web.Response {
			run(r)

			return web.Text("")
		})
	}}
	message, _ = answersOf(t, options, path)

	return message
}

// answersOf gives what the handler of path panics with, which the application recovers and
// reports, and what it responds, in an application with options.
func answersOf(t *testing.T, options laravel.Options, path string) (message string, response *httptest.ResponseRecorder) {
	t.Helper()
	options.Errors.Report = func(_ context.Context, err error) {
		if panicked, ok := errors.AsType[*web.PanicError](err); ok {
			message = fmt.Sprint(panicked.Value)
		}
	}
	app, err := setUp(t, options)
	if err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
	if response.Code == http.StatusNotFound {
		t.Fatalf("the application has no route %s", path)
	}

	return message, response
}

// TestModelUsersPanicsForTheColumnsOfAProgram requests the routes of the programs with a
// column that their user model lacks. The framework panics with the words of the report at
// the call, or at the middleware for a login.
func TestModelUsersPanicsForTheColumnsOfAProgram(t *testing.T) {
	programs := []struct {
		command      string
		options      laravel.Options
		cases, clean []string
	}{
		{"auth/session/misspelledapp", laravel.Options{Middleware: misspelled.Middleware, Routes: laravel.Routes{Web: misspelled.Routes}}, misspelled.Cases, nil},
		{"auth/session/unmailedapp", laravel.Options{Middleware: unmailed.Middleware, Routes: laravel.Routes{Web: unmailed.Routes}}, unmailed.Cases, nil},
		{"auth/session/unkeyedapp", laravel.Options{Middleware: unkeyed.Middleware, Routes: laravel.Routes{Web: unkeyed.Routes}}, unkeyed.Cases, unkeyed.Clean},
		{"auth/session/providedapp", laravel.Options{Middleware: provided.Middleware, Routes: laravel.Routes{Web: provided.Routes}, Users: []laravel.UserProvider{
			laravel.Users[provided.Member](provided.Accounts{ModelUsers: auth.ModelUsers[provided.Member]{Username: "handle"}}),
		}}, provided.Cases, provided.Clean},
		{"auth/session/namedapp", laravel.Options{Middleware: named.Middleware, Routes: laravel.Routes{Web: named.Routes}}, []string{"/logout", "/reset"}, []string{"/attempt"}},
	}
	for _, program := range programs {
		t.Run(program.command, func(t *testing.T) {
			wants := wantsOfMain(t, program.command)
			reported := map[*regexp.Regexp]bool{}
			for _, path := range program.cases {
				got, _ := answersOf(t, program.options, path)
				words, ok := strings.CutPrefix(got, "model: ")
				if want := matching(wants, words); ok && want != nil {
					// Every want with these words is one of the case's.
					for _, w := range wants {
						reported[w] = reported[w] || w.String() == want.String()
					}
					continue
				}
				t.Errorf("%s panics with %q, not with any of %v", path, got, wants)
			}
			for _, w := range wants {
				if !reported[w] {
					t.Errorf("no case panics with %v", w)
				}
			}
			for _, path := range program.clean {
				if got, _ := answersOf(t, program.options, path); got != "" {
					t.Errorf("clean case %s panics with %q", path, got)
				}
			}
		})
	}
}

// TestTheProviderOfAHintKeepsTheLogins logs a member in by its handle with the options of
// fixedapp, whose provider the hints of namedapp ask for. Without the Username that they
// name, the login panics.
func TestTheProviderOfAHintKeepsTheLogins(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := hash.Hasher{}.Make("secret")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if _, err := conn.Exec(ctx, "create table members (member_id integer primary key, handle text, password text, remember_token text)"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "insert into members values (1, 'ada', ?, '')", hash); err != nil {
		t.Fatal(err)
	}
	options := func(username string) laravel.Options {
		return laravel.Options{DB: conn, Middleware: named.Middleware, Routes: laravel.Routes{Web: named.Routes}, Users: []laravel.UserProvider{
			laravel.Users[named.Member](named.Members{ModelUsers: auth.ModelUsers[named.Member]{Username: username}}),
		}}
	}
	if got, response := answersOf(t, options("handle"), "/attempt"); got != "" || response.Body.String() != "in" {
		t.Errorf("a login panics with %q and responds %d %s", got, response.Code, response.Body)
	}
	for _, path := range []string{"/logout", "/reset"} {
		if got, _ := answersOf(t, options("handle"), path); got != "" {
			t.Errorf("%s panics with %q", path, got)
		}
	}
	if got, _ := answersOf(t, options(""), "/attempt"); !strings.Contains(got, `has no column "email"`) {
		t.Errorf("a login without the Username panics with %q", got)
	}
}

// wantsOfMain gives the wants at the main function of the command in a folder of testdata, or
// in a file of it, whose hints name the places of the reports.
func wantsOfMain(t *testing.T, folder string) []*regexp.Regexp {
	t.Helper()
	path := folder
	if filepath.Ext(path) == "" {
		path = filepath.Join(folder, filepath.Base(folder)+".go")
	}
	file, err := filepath.Abs(filepath.Join("..", path))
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
		file, line := startOf(c.Middleware)
		for _, want := range wantsAt(t, file, line) {
			lost(t, want, inRoute(t, c, "/case", readers[named.FindStringSubmatch(want.String())[1]]))
		}
	}
	for i, c := range stacks.Clean {
		if got := inRoute(t, c, "/case", readers["User"]); got != "" {
			t.Errorf("clean case %d panics with %q", i, got)
		}
	}
	t.Run("command", func(t *testing.T) {
		for _, want := range wantsOfMain(t, "auth/guards/stacksapp") {
			lost(t, want, inRoute(t, laravel.Options{Middleware: stacked.Middleware}, "/case", readers["User"]))
		}
	})
	t.Run("without", func(t *testing.T) {
		got := ""
		if _, response := answersOf(t, laravel.Options{Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			without.Routes(route, func(r *web.Request) *web.Response {
				got = panicOf(func() { readers["User"](r) })

				return web.Text("")
			})
		}}}, "/user"); got != "" || response.Code != 200 {
			t.Errorf("a route without the later guard panics with %q", got)
		}
	})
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
		file, line := startOf(stacks.Routes)
		wants := wantsAt(t, file, line)
		for i, path := range []string{"/both", "/one"} {
			app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
			lost(t, wants[i], got)
		}
	})
}

// TestTwoSessionsStopTheBootOfAnAPI holds the reports on package single to the error of
// laravel.New.
func TestTwoSessionsStopTheBootOfAnAPI(t *testing.T) {
	refused := func(name string, options laravel.Options, wants []*regexp.Regexp) {
		_, err := setUp(t, options)
		if err == nil || matching(wants, strings.TrimPrefix(err.Error(), "laravel: ")) == nil {
			t.Errorf("%s gives the error %v, want %v", name, err, wants)
		}
	}
	for i, c := range single.Middleware {
		file, line := startOf(c.Middleware)
		refused(fmt.Sprint("case ", i), c, wantsAt(t, file, line))
	}
	for i, c := range single.Clean {
		if _, err := setUp(t, c); err != nil {
			t.Errorf("clean case %d gives the error %v", i, err)
		}
	}
	refused("singleapp", laravel.Options{Middleware: single.Tokens}, wantsOfMain(t, "auth/guards/singleapp"))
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
func verification[U auth.MustVerifyEmail](t *testing.T, verifies func(*web.Request) *web.Response) error {
	var (
		link string
		got  error
		user U
	)
	users := []laravel.UserProvider{
		laravel.Users[verify.Lacking](verify.Lacks{}),
		laravel.Users[verify.Misshaped](verify.Misshapes{}),
		laravel.Users[verify.Pointed](verify.Points{}),
		laravel.Users[verify.Stored](verify.Stores{}),
	}
	guard := auth.Via(func(*web.Request) (*U, error) { return &user, nil })
	app, err := setUp(t, laravel.Options{Users: users, Errors: web.Errors{Report: func(_ context.Context, err error) { got = err }}, Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get("/link", func(r *web.Request) *web.Response {
			link, got = auth.VerificationLink(r, &user)

			return web.Text("")
		})
		route.Middleware(guard).Get("/email/verify/{id}/{hash}", func(r *web.Request) *web.Response {
			return verifies(r)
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
		verification[verify.Lacking](t, verify.VerifyLacking),
		verification[verify.Misshaped](t, verify.VerifyMisshaped),
		verification[verify.Pointed](t, verify.VerifyPointed),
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
	if err := verification[verify.Stored](t, verify.VerifyStored); err != nil {
		t.Errorf("a provider that stores verifications gives %v", err)
	}
}
