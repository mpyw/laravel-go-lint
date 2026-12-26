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
		return model.Create(r, &Item{Name: "a"}) // want `^model\.Create fails when it runs after the response, since r is canceled then: name the context of this function literal, such as ctx, and use it$`
	})

	return web.NoContent()
}
