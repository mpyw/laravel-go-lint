package oracle_test

import (
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/auth/linked"
	"example.com/app/auth/linked/linkedpackage"
	"example.com/app/auth/linked/reassigned"
)

// The pages that auth's emails link to are reported as routetable's, not as an area of the
// oracle's: a want stands where a function of another package is given, or at the route.

// TestTheApplicationRefusesAPageWithoutItsParameter boots each application of package linked
// and the one of package linkedpackage. It must refuse the routes that the wants say, in their
// words, and no other page.
func TestTheApplicationRefusesAPageWithoutItsParameter(t *testing.T) {
	cases := []struct {
		options func() laravel.Options
		// routes are the functions, but the case's own, that have wants of it.
		routes []any
	}{
		{options: linked.Imported},
		{options: linked.Prefixed},
		{options: linked.Versioned},
		{options: linked.Local, routes: []any{linked.LocalRoutes}},
		{options: linked.Grouped, routes: []any{linked.GroupedRoutes}},
		{options: linked.Fine},
		{options: linked.Optional},
		{options: linked.Hosted},
		{options: linked.Mounted},
		{options: linked.Renamed},
		{options: reassigned.Options},
		{options: func() laravel.Options { return laravel.Options{Packages: []laravel.Package{linkedpackage.Package{}}} }, routes: []any{linkedpackage.Package.Register}},
	}
	for i, c := range cases {
		var wants []string
		for _, function := range append([]any{c.options}, c.routes...) {
			file, line := placeOf(function)
			for _, want := range wantsWithin(t, file, line) {
				wants = append(wants, want.String())
			}
		}
		t.Run(fmt.Sprintf("pages:%d", i), func(t *testing.T) {
			options := c.options()
			options.Config, options.Drivers, options.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
			var lines []string
			if _, err := laravel.New(options); err != nil {
				for _, line := range strings.Split(err.Error(), "\n") {
					lines = append(lines, strings.TrimPrefix(line, "auth: "))
				}
			}
			if len(wants) != len(lines) {
				t.Errorf("the wants are %q, but the application fails with %q", wants, lines)
			}
			for _, line := range lines {
				if !slices.ContainsFunc(wants, func(want string) bool { return matchesWhole(want, line) }) {
					t.Errorf("no want says %q", line)
				}
			}
		})
	}
}

func matchesWhole(pattern, line string) bool {
	return regexp.MustCompile(`^(?:` + pattern + `)$`).MatchString(line)
}
