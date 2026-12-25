package oracle_test

import (
	"log/slog"
	"os"
	"regexp"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/lang"

	"example.com/app/localization/shop/pages"
)

// TestAPlaceholderThatNoNameFillsIsShown writes each text with the translations of the
// application that the cases are in. One with a want must show a placeholder in English,
// which has no file. One without a want either shows none, or shows one in a language
// whose translation doesn't read the name that English leaves unused.
func TestAPlaceholderThatNoNameFillsIsShown(t *testing.T) {
	app, err := laravel.New(laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler), Translations: os.DirFS("../localization/shop/lang")})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	ctx := app.Context(t.Context())
	left := regexp.MustCompile(`:[A-Za-z]`)
	for _, c := range pages.Unfilled {
		file, line := placeOf(c)
		if len(wantsAt(t, file, line)) == 0 {
			t.Errorf("%s:%d: the case has no want", file, line)
		}
		if got := c(ctx); !left.MatchString(got) {
			t.Errorf("%s:%d: the text is %q, which shows no placeholder", file, line, got)
		}
	}
	// The names that English leaves unused are read in Spanish.
	spanish := lang.WithLocale(ctx, "es")
	for _, c := range pages.Filled[5:8] {
		file, line := placeOf(c)
		if got := c(spanish); left.MatchString(got) {
			t.Errorf("%s:%d: the text is %q, which shows a placeholder", file, line, got)
		}
	}
}
