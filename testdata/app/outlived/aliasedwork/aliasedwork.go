// Package aliasedwork runs work with a request that is over, which has another name.
package aliasedwork

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Request is a request.
type Request = web.Request

// Item is a model.
type Item struct {
	ID   int64
	Name string
}

// Store creates the item once the response is sent.
func Store(r *Request) *web.Response {
	r.Background(func(context.Context) error {
		return model.Create(r, &Item{Name: "a"}) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create fails: name the context of this function literal, such as ctx, and use it instead$`
	})

	return web.NoContent()
}
