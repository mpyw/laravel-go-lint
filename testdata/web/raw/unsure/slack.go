package unsure

import (
	"context"
	"strings"

	"go.laravel.com/notification"
	"go.laravel.com/slack"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/web/raw/forms"
)

// Announce sends what someone writes as markup.
func Announce(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdown(r.FormValue("name") + "\n")})
}

// AnnouncedLine has the line break in a variable.
func AnnouncedLine(r *web.Request) *web.Response {
	end := " "
	end = "\n"

	return web.JSON(slack.Message{Text: slack.Markdown(r.FormValue("name") + end)})
}

// AnnouncedPointer sets the line break through a pointer.
func AnnouncedPointer(r *web.Request) *web.Response {
	end := "page"
	p := &end
	*p = "\n"

	return web.JSON(slack.Message{Text: slack.Markdown(r.FormValue("name") + end)})
}

// Announced has an input whose name says that it may be markup.
func Announced(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdown("Announcement: " + r.FormValue("message"))})
}

func previewTemplate(r *web.Request) *web.Response {
	return web.JSON(slack.Message{Text: slack.Markdown("Preview of " + r.FormValue("name"))})
}

// CheckedMarkup checks the text once it is markup.
func CheckedMarkup(r *web.Request) *web.Response {
	text := slack.Markdown("New order from " + r.FormValue("name"))
	if strings.ContainsAny(string(text), "<>&") {
		return web.NoContent()
	}

	return web.JSON(slack.Message{Text: text})
}

// CheckedOnce has one more conversion of the text, which it checks.
func CheckedOnce(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if slack.Markdown("From "+name) != "From ann" {
		return web.NoContent()
	}

	return web.JSON(slack.Message{Text: slack.Markdown("New order from " + name)})
}

// CleanedMarkup gives the markup to a function that takes the mentions out.
func CleanedMarkup(r *web.Request) *web.Response {
	text := slack.Markdown("New order from " + r.FormValue("name"))
	text = quiet(text)

	return web.JSON(slack.Message{Text: text, Thread: string(quiet(slack.Markdown("Order of " + r.FormValue("name"))))})
}

// A PointedAt has rules that name it through its pointer.
type PointedAt struct{ Name string }

// Rules lets letters alone through.
func (o *PointedAt) Rules() validation.Rules {
	return validation.For(o, rule.Field(&(*o).Name, rule.Regex("^[a-z]+$")))
}

// PointedAtOrder sends a name that its form has checked.
func PointedAtOrder(r *web.Request) (*web.Response, error) {
	order, err := r.Validate[PointedAt]()
	if err != nil {
		return nil, err
	}

	return web.JSON(slack.Message{Text: slack.Markdown("New order from " + order.Name)}), nil
}

func quiet(text slack.Markdown) slack.Markdown {
	return slack.Markdown(strings.NewReplacer("<", "", ">", "").Replace(string(text)))
}

// A Notice may clean its text before it sends it.
type Notice struct {
	Text slack.Markdown
	// Lines are the rest of it.
	Lines map[slack.Markdown]bool
}

// GivenMarkup gives the markup to other code, in some way each time.
func GivenMarkup(r *web.Request) *web.Response {
	name := r.FormValue("name")
	var notice Notice
	notice.Text = slack.Markdown("Order of " + name)
	texts := []slack.Markdown{"", slack.Markdown("Order of " + name)}
	texts[0] = slack.Markdown("Order of " + name)
	last, _ := slack.Markdown("Order of "+name), 1
	_ = slack.Markdown("Order of " + name)
	latest = slack.Markdown("Order of " + name)

	return web.JSON([]any{
		notice, texts, Notice{Text: slack.Markdown("Order of " + name), Lines: map[slack.Markdown]bool{slack.Markdown("Order of " + name): true}},
		slack.Markdown("Order of "+name) == "", string(last), func() slack.Markdown { return slack.Markdown("Order of " + name) },
	})
}

var latest slack.Markdown

// StoreOrder has rules that leave no markup in its fields.
type StoreOrder struct {
	Email string
	Plan  string
	Name  string
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Plan, rule.Required, rule.In("a", "b")),
		rule.Field(&f.Name, rule.Required, rule.Regex("^[a-z]+$")),
	)
}

func Ruled(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(slack.Message{Text: slack.Markdown(form.Email + " bought " + form.Plan + " as " + form.Name)})
}

// Renamed names its form in another way for its rules.
type Renamed struct{ Name string }

func (f *Renamed) Rules() validation.Rules {
	return validation.For(f, rule.Field(&struct{ form *Renamed }{f}.form.Name, rule.Regex("^[a-z]+$")))
}

func RuledByAnother(r *web.Request) *web.Response {
	form, err := r.Validate[Renamed]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(slack.Message{Text: slack.Markdown("New order from " + form.Name)})
}

// CheckedText refuses the text before it is markup.
func CheckedText(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.ContainsAny(form.Name, "<>&") {
		return web.JSON(slack.Message{Text: "New order"})
	}

	return web.JSON(slack.Message{Text: slack.Markdown("New order from " + form.Name)})
}

// An Order is a model. Its fields don't say who wrote them, or whether they are escaped.
type Order struct {
	ID           int64
	CustomerName string
	ChannelName  string
	IPAddress    string
	Description  string
}

func (o *Order) clean() { o.CustomerName = string(slack.Escape(o.CustomerName)) }

func escaped(o *Order) *Order {
	other := *o
	other.clean()

	return &other
}

// Paid is a notification, whose method has no request.
type Paid struct{ Order *Order }

func (n Paid) Messages(context.Context, *Order) (notification.Messages, error) {
	n.Order.clean()

	return notification.Messages{Channels: []any{slack.Message{
		Text: slack.Markdown("Paid by " + n.Order.CustomerName + ", " + escaped(n.Order).CustomerName),
		Blocks: []slack.Block{
			slack.Section{Text: slack.Markdown("In #" + n.Order.ChannelName + " from " + n.Order.IPAddress)},
			slack.Section{Text: slack.Markdown("About " + n.Order.Description)},
		},
	}}}, nil
}

var _ = previewTemplate
