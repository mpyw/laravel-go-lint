// Package billing asks for services of its own types. The packages that import it
// register them.
package billing

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
)

// Client is what From asks for a pointer to.
type Client struct{ Key string }

// New returns a pointer, so laravel.BuildServices(New) keeps a **Client.
func New(*config.Env, *laravel.App) *Client { return &Client{} }

// From returns the application's client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// Meter is what this package registers itself.
type Meter struct{ Count int }

// Register registers the meter that MeterFrom asks for.
func (m *Meter) Register(app *laravel.Registrar) error {
	app.Services(m)

	return nil
}

// MeterFrom returns the application's meter.
func MeterFrom(ctx context.Context) *Meter { return laravel.ServicesOf[*Meter](ctx) }
