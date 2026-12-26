// Command publisher is a program whose packages read and validate the same forms.
package main

import (
	"go.laravel.com"
	"go.laravel.com/web"

	"example.com/app/web/unrun/publisher/drafts"
	"example.com/app/web/unrun/publisher/posts"
	"example.com/app/web/unrun/publisher/requests"
)

func main() { // want `^the Rules method of requests\.StoreNote checks nothing, since Request\.Bind at example\.com/app/web/unrun/publisher/drafts/drafts\.go:19 never runs it: call Request\.Validate$` `^the Rules method of drafts\.Reply checks nothing, since Request\.JSONInto at example\.com/app/web/unrun/publisher/drafts/drafts\.go:24 never runs it: call Request\.ValidateInto$`
	_ = laravel.Options{Logger: nil}
	_ = []func(r *web.Request) error{drafts.Store, posts.Store, note}
}

func note(r *web.Request) error {
	_, err := r.Bind[requests.StoreNote]() // want `^the Rules method of requests\.StoreNote checks nothing, since Request\.Bind never runs it: call Request\.Validate$`
	return err
}
