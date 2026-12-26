// Package aliasedresponse commits a failed response in a handler that gives the request another name.
package aliasedresponse

import (
	"context"

	"go.laravel.com/db"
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

// Store commits the first item without the second.
func Store(r *Request) *web.Response {
	res, err := db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
		if err := model.Create(ctx, &Item{Name: "a"}); err != nil {
			return nil, err
		}
		if err := model.Create(ctx, &Item{Name: "b"}); err != nil {
			return web.Fail(err), nil // want `^this failed response doesn't roll the transaction back, since its function returns a nil error: return the error that web\.Fail is given, and call web\.Fail outside the transaction$`
		}

		return web.NoContent(), nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return res
}
