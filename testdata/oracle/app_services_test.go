package oracle_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/app/plainly/handled"
	"example.com/app/app/plainly/pointed"
	"example.com/app/app/plainly/right"
	"example.com/app/app/plainly/valued"
)

// TestServicesOfAPlainFunction builds the application of each package of plainly, and asks it
// for its services. One whose program has a report must panic with its words. Then each fix
// that the words name must work: the type that the application keeps is asked for, or the one
// that is asked for is registered.
func TestServicesOfAPlainFunction(t *testing.T) {
	for _, c := range []struct {
		folder string
		// options are the package's, and fixed the services of the type that ask asks for.
		options laravel.Options
		fixed   any
		ask     func(ctx context.Context)
		// kept asks for the type that the application keeps.
		kept func(ctx context.Context)
	}{
		{
			"valued", valued.Options(), &valued.Services{},
			func(ctx context.Context) { valued.From(ctx) },
			func(ctx context.Context) { laravel.ServicesOf[valued.Services](ctx) },
		},
		{
			"pointed", pointed.Options(), pointed.Services{},
			func(ctx context.Context) { pointed.From(ctx) },
			func(ctx context.Context) { laravel.ServicesOf[*pointed.Services](ctx) },
		},
		{
			"handled", handled.Options(), &handled.Services{},
			func(ctx context.Context) { handled.From(ctx) },
			func(ctx context.Context) { laravel.ServicesOf[handled.Handle](ctx) },
		},
		{
			"right", right.Options(), &right.Services{},
			func(ctx context.Context) { right.From(ctx) },
			func(ctx context.Context) { laravel.ServicesOf[*right.Services](ctx) },
		},
	} {
		t.Run(c.folder, func(t *testing.T) {
			app, err := setUp(t, c.options)
			if err != nil {
				t.Fatal(err)
			}
			ctx := app.Context(context.Background())
			got := strings.TrimPrefix(panicOf(func() { c.ask(ctx) }), "laravel: ")
			wants := commandWants(t, "app/plainly/"+c.folder+"app", []int{1})[1]
			if len(wants) == 0 && got != "" || len(wants) > 0 && matching(wants, got) == nil {
				t.Errorf("the application gives %q, not %v", got, wants)
			}
			if got := panicOf(func() { c.kept(ctx) }); got != "" {
				t.Errorf("the type that the application keeps gives %q", got)
			}
			fixed := c.options
			fixed.Services = func(*config.Env, *laravel.App) any { return c.fixed }
			if app, err = setUp(t, fixed); err != nil {
				t.Fatal(err)
			}
			if got := panicOf(func() { c.ask(app.Context(context.Background())) }); got != "" {
				t.Errorf("the services of the type asked for give %q", got)
			}
		})
	}
}
