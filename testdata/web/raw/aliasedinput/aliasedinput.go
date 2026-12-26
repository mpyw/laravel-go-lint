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
	posts, err := model.Query[Post]().WhereRaw("name = '" + r.FormValue("name") + "'").Get(r) // want `^this query allows SQL injection, since r\.FormValue\("name"\) comes from the request and WhereRaw runs it as SQL: write \? for the whole text and its quotes, and pass the text as an argument$`
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

// List gives a response of another name.
func List(r *web.Request) *Response {
	posts, err := model.Query[Post]().WhereRaw("name = '" + r.FormValue("name") + "'").Get(r) // want `^this query allows SQL injection, since r\.FormValue\("name"\) comes from the request and WhereRaw runs it as SQL: write \? for the whole text and its quotes, and pass the text as an argument$`
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}
