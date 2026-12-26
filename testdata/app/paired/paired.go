// Package paired gives keys and values to log.With and tracing.Start.
package paired

import (
	"context"
	"errors"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"

	"go.laravel.com/log"
	"go.laravel.com/tracing"
)

// A Plan is a string of its own type.
type Plan string

// A Tenant is what the cases tell of.
type Tenant struct {
	ID   int64
	Slug string
	Plan Plan
}

// Acme is the tenant of the cases.
var Acme = Tenant{7, "acme", "pro"}

// UserIDKey is a key as OpenTelemetry's semconv packages declare them.
const UserIDKey = attribute.Key("user.id")

const tier = "tier"

var (
	pairs   = []any{"tenant", Acme.Slug}
	attrs   = []slog.Attr{slog.String("tenant", Acme.Slug)}
	kvs     = []attribute.KeyValue{attribute.String("tenant", Acme.Slug)}
	errPaid = errors.New("paid")
)

type c = context.Context

// A Case gives a context keys and values. Bad is what its !BADKEY holds in the end,
// when there is one: a second argument without a key replaces the first.
type Case struct {
	Give func(ctx context.Context) context.Context
	Bad  any
}

func start(ctx context.Context, _ tracing.Span) context.Context { return ctx }

// Logged are calls of log.With.
var Logged = []Case{
	// A key without a value.
	{func(ctx c) c { return log.With(ctx, "tenant") }, "tenant"},                                              // want `^log\.With puts "tenant" under the key "!BADKEY", since no value follows it$`
	{func(ctx c) c { return log.With(ctx, "tenant", Acme.Slug) }, nil},                                        // the fix
	{func(ctx c) c { return log.With(ctx, "tenant", Acme.Slug, tier) }, "tier"},                               // want `^log\.With puts tier under the key "!BADKEY", since no value follows it$`
	{func(ctx c) c { return log.With(ctx, "tenant", "plan", "pro") }, "pro"},                                  // want `^log\.With puts "pro" under the key "!BADKEY", since no value follows it$`
	{func(ctx c) c { return log.With(ctx, Acme.Slug) }, "acme"},                                               // want `^log\.With puts Acme\.Slug under the key "!BADKEY", since no value follows it$`
	{func(ctx c) c { return log.With(ctx, slog.String("tenant", Acme.Slug), "plan") }, "plan"},                // want `^log\.With puts "plan" under the key "!BADKEY", since no value follows it$`
	{func(ctx c) c { return log.With(ctx, "tenant", slog.String("a", "b"), "plan") }, "plan"},                 // want `^log\.With puts "plan" under the key "!BADKEY", since no value follows it$`
	{func(ctx c) c { return log.With(ctx, "tenant", Acme.ID, "plan", Acme.Plan, slog.Int("seats", 3)) }, nil}, // each has its key
	{func(ctx c) c { return log.With(ctx) }, nil},                                                             // nothing is given

	// A value without a key.
	{func(ctx c) c { return log.With(ctx, Acme.ID) }, 7},                                       // want `^log\.With puts Acme\.ID under the key "!BADKEY", since a key must be a string, not an int64$`
	{func(ctx c) c { return log.With(ctx, Acme.ID, "plan", Acme.Plan) }, 7},                    // want `^log\.With puts Acme\.ID under the key "!BADKEY", since a key must be a string, not an int64$`
	{func(ctx c) c { return log.With(ctx, "tenant", "id", 7) }, 7},                             // want `^log\.With puts 7 under the key "!BADKEY", since a key must be a string, not an int$`
	{func(ctx c) c { return log.With(ctx, Acme.ID, 8) }, 8},                                    // want `^log\.With puts Acme\.ID under the key "!BADKEY", since a key must be a string, not an int64$`
	{func(ctx c) c { return log.With(ctx, Acme.Plan, "x") }, "x"},                              // want `^log\.With puts Acme\.Plan under the key "!BADKEY", since a key must be a string, not a paired\.Plan$`
	{func(ctx c) c { return log.With(ctx, nil) }, "<nil>"},                                     // want `^log\.With puts nil under the key "!BADKEY", since a key must be a string, not nil$`
	{func(ctx c) c { return log.With(ctx, errPaid) }, "paid"},                                  // want `^log\.With puts errPaid under the key "!BADKEY", since a key must be a string, not an error$`
	{func(ctx c) c { return log.With(ctx, map[string]any{"a": 1}) }, "map[a:1]"},               // want `^log\.With puts map\[string\]any\{…\} under the key "!BADKEY", since a key must be a string, not a map\[string\]any$`
	{func(ctx c) c { return log.With(ctx, attrs) }, "[tenant=acme]"},                           // want `^log\.With puts attrs under the key "!BADKEY", since a key must be a string, not a \[\]slog\.Attr$`
	{func(ctx c) c { return log.With(ctx, attribute.String("a", "b")) }, `{"a":"b"}`},          // want `^log\.With puts attribute\.String\("a", "b"\) under the key "!BADKEY", since a key must be a string, not an attribute\.KeyValue$`
	{func(ctx c) c { return log.With(ctx, pairs) }, "[tenant acme]"},                           // want `^log\.With puts pairs under the key "!BADKEY", since a key must be a string, not a \[\]any: write pairs\.\.\.$`
	{func(ctx c) c { return log.With(ctx, pairs...) }, nil},                                    // the fix
	{func(ctx c) c { return log.With(ctx, pairs, "a", "b") }, "[tenant acme]"},                 // want `^log\.With puts pairs under the key "!BADKEY", since a key must be a string, not a \[\]any$`
	{func(ctx c) c { return log.With(ctx, UserIDKey, Acme.ID) }, 7},                            // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key: write string\(UserIDKey\)$`
	{func(ctx c) c { return log.With(ctx, string(UserIDKey), Acme.ID) }, nil},                  // the fix
	{func(ctx c) c { return log.With(ctx, UserIDKey, "plan") }, "plan"},                        // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, UserIDKey, "plan", "pro") }, "user.id"},              // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, UserIDKey, slog.String("plan", "pro")) }, "user.id"}, // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, UserIDKey, UserIDKey) }, "user.id"},                  // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, UserIDKey, pairs) }, "[tenant acme]"},                // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, UserIDKey, any(7)) }, 7},                             // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, UserIDKey, Acme.ID, "plan") }, "plan"},               // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, []any{1, 2}) }, "[1 2]"},                             // want `^log\.With puts \[\]any\{…\} under the key "!BADKEY", since a key must be a string, not a \[\]any$`
	{func(ctx c) c { return log.With(ctx, UserIDKey) }, "user.id"},                             // want `^log\.With puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return log.With(ctx, "error", errPaid) }, nil},                            // any value will do
	{func(ctx c) c { return log.With(ctx, "tenant", nil, "attrs", attrs) }, nil},               // these too
}

// Traced are calls of tracing.Start.
var Traced = []Case{
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", "user.id")) }, "user.id"},                      // want `^tracing\.Start puts "user\.id" under the key "!BADKEY", since no value follows it$`
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", "user.id", Acme.ID)) }, nil},                   // the fix
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", Acme.ID)) }, 7},                                // want `^tracing\.Start puts Acme\.ID under the key "!BADKEY", since a key must be a string, not an int64$`
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", UserIDKey, Acme.ID)) }, 7},                     // want `^tracing\.Start puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key: write string\(UserIDKey\)$`
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", UserIDKey, UserIDKey.Int64(7))) }, "user.id"},  // want `^tracing\.Start puts UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute\.Key$`
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", string(UserIDKey), Acme.ID)) }, nil},           // the fix
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", kvs)) }, `[{"tenant":"acme"}]`},                // want `^tracing\.Start puts kvs under the key "!BADKEY", since a key must be a string, not a \[\]attribute\.KeyValue$`
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", pairs)) }, "[tenant acme]"},                    // want `^tracing\.Start puts pairs under the key "!BADKEY", since a key must be a string, not a \[\]any: write pairs\.\.\.$`
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", pairs...)) }, nil},                             // the fix
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular", UserIDKey.Int64(7), slog.Int("a", 1))) }, nil}, // each has its key
	{func(ctx c) c { return start(tracing.Start(ctx, "Popular")) }, nil},                                       // the name isn't a key
}
