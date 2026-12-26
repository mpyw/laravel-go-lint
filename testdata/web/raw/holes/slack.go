package holes

import (
	"fmt"

	"go.laravel.com/slack"
	"go.laravel.com/web"

	"example.com/app/web/raw/forms"
)

// Messages are those that Slack reads. Each answers with the message as Slack gets it.
var Messages = []func(*web.Request) *web.Response{
	SendMessage, Section, ToldFirst, Kept, Extended, Set, Small, Nested, Browsed, Linked,
}

type markdown = slack.Markdown

// SendMessage has message in its name, which says nothing of its text.
func SendMessage(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdown("New order from " + r.FormValue("name"))}) // want `^a visitor can write links and <!channel> into this message, since r\.FormValue\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf$`
}

func Section(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Lookup]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(slack.Message{Text: "New order", Blocks: []slack.Block{
		slack.Section{Fields: []slack.Field{{Label: "Customer", Value: markdown(fmt.Sprintf("*%s*", form.Name))}}}, // want `^a visitor can write links and <!channel> into this message, since form\.Name comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`
	}})
}

// ToldFirst joins the text before the conversion.
func ToldFirst(r *web.Request) *web.Response {
	text := "Order of " + r.FormValue("name") // want `^a visitor can write links and <!channel> into this message, since r\.FormValue\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`

	return web.JSON(&slack.Message{Text: ("Hello. " + (slack.Markdown)(text))})
}

// Kept has the markup in a variable that goes into two places.
func Kept(r *web.Request) *web.Response {
	var text = slack.Markdown(r.FormValue("name") + " ordered") // want `^a visitor can write links and <!channel> into this message, since r\.FormValue\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`

	return web.JSON(slack.Message{Text: text, Blocks: []slack.Block{slack.Section{Text: text}}})
}

func Extended(r *web.Request) *web.Response {
	text := slack.Markdown("New order")
	text += slack.Markdown(" from " + r.FormValue("name")) // want `^a visitor can write links and <!channel> into this message, since r\.FormValue\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`
	text = text + "."

	return web.JSON(slack.Message{Text: text})
}

func Set(r *web.Request) *web.Response {
	message := &slack.Message{Text: "New order"}
	message.Text = slack.Markdown("New order from " + r.FormValue("name")) // want `^a visitor can write links and <!channel> into this message, since r\.FormValue\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`

	return web.JSON(message)
}

func Small(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: "New order", Blocks: []slack.Block{
		slack.Context{Elements: []slack.ContextElement{slack.Markdown("From " + r.FormValue("name"))}}, // want `^a visitor can write links and <!channel> into this message, since r\.FormValue\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`
	}})
}

// Nested gives the markup to Markdownf, which doesn't escape what is markup already.
func Nested(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdownf("*%s*", slack.Markdown("From "+r.FormValue("name")))}) // want `^a visitor can write links and <!channel> into this message, since r\.FormValue\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`
}

func Browsed(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdown("Seen with " + r.UserAgent())}) // want `^a visitor can write links and <!channel> into this message, since r\.UserAgent\(\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`
}

func Linked(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdown("<https://example.com|" + r.URL.Query().Get("name") + ">")}) // want `^a visitor can write links and <!channel> into this message, since r\.URL\.Query\(\)\.Get\("name"\) comes from the request and slack\.Markdown doesn't escape it: use slack\.Markdownf`
}
