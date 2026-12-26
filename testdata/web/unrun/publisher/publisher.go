// Command publisher is a program whose packages read and validate the same forms.
package main

import (
	"go.laravel.com"
	"go.laravel.com/web"

	"example.com/app/web/unrun/publisher/drafts"
	"example.com/app/web/unrun/publisher/posts"
	"example.com/app/web/unrun/publisher/requests"
)

func main() { // want `^Request\.Bind at example\.com/app/web/unrun/publisher/drafts/drafts\.go:19 never runs the Rules method of requests\.StoreNote, since it only reads the input: call Request\.Validate, which reads the input and runs the method$` `^Request\.JSONInto at example\.com/app/web/unrun/publisher/drafts/drafts\.go:24 never runs the Rules method of drafts\.Reply, since it only reads the input: call Request\.ValidateInto, which reads the input and runs the method$`
	_ = laravel.Options{Logger: nil}
	_ = []func(r *web.Request) error{drafts.Store, posts.Store, note}
}

func note(r *web.Request) error {
	_, err := r.Bind[requests.StoreNote]() // want `^Request\.Bind never runs the Rules method of requests\.StoreNote, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
	return err
}
