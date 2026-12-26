package models

import (
	"context"

	"go.laravel.com/web"
)

// Client sends a token with each request.
type Client struct {
	ID       int64
	Email    string
	Verified bool
}

// AuthIdentifier is the same for each.
func (Client) AuthIdentifier() string { return "1" }

// AuthPassword is empty, since a client has none.
func (Client) AuthPassword() string { return "" }

// AuthRememberToken is empty too.
func (Client) AuthRememberToken() string { return "" }

// HasVerifiedEmail is false until the client follows the link.
func (c Client) HasVerifiedEmail() bool { return c.Verified }

// EmailForVerification is the address.
func (c Client) EmailForVerification() string { return c.Email }

// ClientOf gives the client of a request.
func ClientOf(r *web.Request) (*Client, error) {
	if r.BearerToken() == "" {
		return nil, nil
	}

	return &Client{ID: 1, Email: "a@example.com"}, nil
}

// Clients has the one client.
type Clients struct{}

// Find gives the client.
func (Clients) Find(context.Context, string) (*Client, error) { return &Client{ID: 1}, nil }

// FindForLogin finds nobody.
func (Clients) FindForLogin(context.Context, string) (*Client, error) { return nil, nil }

// FindByEmail finds nobody.
func (Clients) FindByEmail(context.Context, string) (*Client, error) { return nil, nil }

// UpdatePassword stores nothing.
func (Clients) UpdatePassword(context.Context, *Client, string) error { return nil }

// UpdateRememberToken stores nothing.
func (Clients) UpdateRememberToken(context.Context, *Client, string) error { return nil }

// MarkEmailAsVerified stores nothing.
func (Clients) MarkEmailAsVerified(context.Context, *Client) error { return nil }
