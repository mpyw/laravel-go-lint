package safe

import (
	"fmt"

	"go.laravel.com/slack"
	"go.laravel.com/web"
)

// Messages escape the text, or write it in a way that holds no markup.
var Messages = []func(*web.Request) *web.Response{EscapedByFormat, EscapedAlone, EscapedFirst, Hashed}

func EscapedByFormat(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdownf("New order from %s", r.FormValue("name"))})
}

func EscapedAlone(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: "New order from " + slack.Escape(r.FormValue("name"))})
}

func EscapedFirst(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdown("New order from " + string(slack.Escape(r.FormValue("name"))))})
}

// Hashed has verbs that write no markup.
func Hashed(r *web.Request) *web.Response {
	name := r.FormValue("name")

	return web.JSON(slack.Message{Text: slack.Markdown(fmt.Sprintf("Order %x %X %T", name, name, name))})
}
