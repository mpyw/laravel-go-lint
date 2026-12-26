// Package markup sends Slack messages that are made of the text of others.
package markup

import (
	"context"
	"fmt"

	"go.laravel.com/slack"
	"go.laravel.com/web"
)

type Order struct {
	ID           int64
	CustomerName string
	Email        string
	Number       string
	Body         string
	SlackName    string
	Status       Status
	Kind         Kind
	Title        Heading
	Subject      Shown
	Note         slack.Markdown
	Reason       Free
	Bio          int
}

type Status string

const Paid Status = "paid"

type Kind int

// Heading has constants, so it is one of them.
type Heading string

const Welcome Heading = "Welcome"

// Shown writes itself in another way.
type Shown string

func (s Shown) String() string { return "subject" }

type Free string

// Row has no ID, so it is no model.
type Row struct{ Name string }

func (Order) TableName() string { return "orders" }

type markdown = slack.Markdown

// Reported are the messages whose text can notify a channel.
var Reported = []func(o *Order) slack.Markdown{
	func(o *Order) slack.Markdown {
		return slack.Markdown("New order from " + o.CustomerName) // want `^Slack reads o\.CustomerName as markup, such as <!channel> or a link, since slack\.Markdown sends its text as it is: build the text with slack\.Markdownf, which escapes each argument$`
	},
	func(o *Order) slack.Markdown {
		return slack.Markdown(fmt.Sprintf("Order %s of %s", o.Number, o.Email)) // want `^Slack reads o\.Email as markup`
	},
	func(o *Order) slack.Markdown {
		return markdown(string(o.Reason) + "!") // want `^Slack reads o\.Reason as markup`
	},
	func(o *Order) slack.Markdown {
		return slack.Markdown(("<mailto:x|" + o.CustomerName) + ">") // want `^Slack reads o\.CustomerName as markup`
	},
}

// Silent are the messages whose text is the application's, or escaped.
var Silent = []func(o *Order, r Row) slack.Markdown{
	// A field alone may be markup on purpose.
	func(o *Order, _ Row) slack.Markdown { return slack.Markdown(o.CustomerName) },
	func(o *Order, _ Row) slack.Markdown {
		return slack.Markdownf("New order from %s", o.CustomerName)
	},
	func(o *Order, _ Row) slack.Markdown { return "New order from " + slack.Escape(o.CustomerName) },
	func(o *Order, _ Row) slack.Markdown {
		return slack.Markdown("New order from " + string(slack.Escape(o.CustomerName)))
	},
	// Another field, a number, a type with constants, and markup on purpose.
	func(o *Order, _ Row) slack.Markdown {
		return slack.Markdown("Order " + o.Number + " " + o.Body + " " + o.SlackName + " " + string(o.Status))
	},
	func(o *Order, _ Row) slack.Markdown {
		return slack.Markdown(fmt.Sprintf("Order %d %d %s %s %s %v", o.ID, o.Kind, o.Title, o.Subject, o.Note, o.Bio))
	},
	// No model.
	func(_ *Order, r Row) slack.Markdown { return slack.Markdown("Hello " + r.Name) },
	// The function writes the field.
	func(o *Order, _ Row) slack.Markdown {
		o.CustomerName = string(slack.Escape(o.CustomerName))

		return slack.Markdown("New order from " + o.CustomerName)
	},
	// A constant, and a variable.
	func(o *Order, _ Row) slack.Markdown {
		const channel = "<!channel> "
		text := "Hello " + o.CustomerName

		return slack.Markdown(channel+"hi") + slack.Markdown(text)
	},
	// Another conversion.
	func(o *Order, _ Row) slack.Markdown { return slack.Markdown([]byte("a" + o.CustomerName)) },
}

// Deliver is for the preview of a template, by its name.
func previewTemplate(o *Order) slack.Markdown {
	return slack.Markdown("Preview of " + o.CustomerName)
}

var _ = previewTemplate

// Handle reads the text of the request.
func Handle(r *web.Request) *web.Response {
	message := slack.Markdown("New order from " + r.FormValue("customer")) // want `^r\.FormValue\("customer"\) comes from the request, and Slack reads it as markup, such as <!channel> or a link, since slack\.Markdown sends its text as it is: build the text with slack\.Markdownf, which escapes each argument$`
	// A text that an input's name says is markup.
	announce := slack.Markdown("Announcement: " + r.FormValue("markdown"))

	return send(r, message+announce)
}

type StoreOrder struct {
	Customer string
	Markdown string
}

// Store sends what a form holds.
func Store(r *web.Request) *web.Response {
	var form StoreOrder
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	return send(r, slack.Markdown("Order of "+form.Customer+" "+form.Markdown)) // want `^form\.Customer comes from the request, and Slack reads it`
}

// Checked may have refused the text.
func Checked(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if name != "ann" {
		return web.NoContent()
	}

	return send(r, slack.Markdown("Hello "+name))
}

// Sent holds the last text that a handler sends.
var Sent slack.Markdown

func send(_ context.Context, text slack.Markdown) *web.Response {
	Sent = text

	return web.NoContent()
}
