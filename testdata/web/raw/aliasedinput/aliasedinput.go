// Package aliasedinput puts input into SQL in handlers that give the types of the framework other
// names.
package aliasedinput

import (
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type (
	Request  = web.Request
	Response = web.Response
)

// Post is a model.
type Post struct {
	ID   int64
	Name string
}

// Index takes a request of another name.
func Index(r *Request) *web.Response {
	posts, err := model.Query[Post]().WhereRaw("name = '" + r.FormValue("name") + "'").Get(r) // want `^r\.FormValue\("name"\) comes from the request, and the database reads it as SQL, since WhereRaw takes its text as it is: write a \? in place of the whole text in quotes, quotes included, and give that text as its argument$`
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

// List gives a response of another name.
func List(r *web.Request) *Response {
	posts, err := model.Query[Post]().WhereRaw("name = '" + r.FormValue("name") + "'").Get(r) // want `^r\.FormValue\("name"\) comes from the request, and the database reads it as SQL, since WhereRaw takes its text as it is: write a \? in place of the whole text in quotes, quotes included, and give that text as its argument$`
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}
