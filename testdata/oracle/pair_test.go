package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/log"

	"example.com/app/app/paired"
)

// TestAWrongPairHasNoKey gives the framework the keys and values of each case of
// package paired. The framework gives no message, so the cases aren't an area: a want
// of keyvalue is in our words. When a case has a want, the log values or the span's
// attributes must hold a "!BADKEY", with the argument that the case says. Without one,
// they must hold none.
//
// paired.Unsure isn't here: the analyzer is silent on it.
func TestAWrongPairHasNoKey(t *testing.T) {
	provider := sdktrace.NewTracerProvider()
	app, err := laravel.New(laravel.Options{
		Config:         appConfig(),
		Drivers:        []db.Driver{sqlite.Driver},
		Logger:         slog.New(slog.DiscardHandler),
		TracerProvider: provider,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	base := app.Context(t.Context())

	for name, group := range map[string]struct {
		cases []paired.Case
		lost  func(ctx context.Context) (value string, found bool)
	}{
		"Logged": {paired.Logged, func(ctx context.Context) (string, bool) {
			for _, attr := range log.Attrs(ctx) {
				if attr.Key == "!BADKEY" {
					return fmt.Sprint(attr.Value.Any()), true
				}
			}

			return "", false
		}},
		"Traced": {paired.Traced, func(ctx context.Context) (string, bool) {
			span := trace.SpanFromContext(ctx).(interface{ Attributes() []attribute.KeyValue })
			for _, attr := range span.Attributes() {
				if attr.Key == "!BADKEY" {
					return attr.Value.AsString(), true
				}
			}

			return "", false
		}},
	} {
		for _, c := range group.cases {
			file, line := placeOf(c.Give)
			t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
				got, found := group.lost(c.Give(base))
				if reported := len(wantsAt(t, file, line)) > 0; reported != found {
					t.Errorf("an analyzer reports the call: %t, but the framework has a !BADKEY: %t", reported, found)
				}
				if found && got != fmt.Sprint(c.Bad) {
					t.Errorf("the !BADKEY holds %q, not %q", got, fmt.Sprint(c.Bad))
				}
			})
		}
	}
}
