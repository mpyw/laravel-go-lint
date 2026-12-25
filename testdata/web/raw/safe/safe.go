// Package safe is the cases of package holes with the fix of each report, and those that
// check the text themselves. No input gets out of its place.
package safe

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/process"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"example.com/app/web/raw/forms"
	"example.com/app/web/raw/holes"
)

func rows[T any](value T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(value)
}

func users(q *db.Query, ctx context.Context) *web.Response { return rows(q.Get[holes.User](ctx)) }

// Queries give a value as an argument, or check a name.
var Queries = []func(*web.Request) *web.Response{
	Bound, Contained, Compared, Raw, Native, Switched, Looked, Listed, Matched, Parsed, Refused, Ruled, RuledHere, Escaped, Unescaped, Checked, CheckedForm, CheckedTwice, Emptied, Refilled, Flagged, Tested, Quoted, Counted, CountedBetween, In,
}

func Bound(r *web.Request) *web.Response {
	return users(db.Table("users").WhereRaw("name = ?", r.FormValue("name")), r)
}

func Contained(r *web.Request) *web.Response {
	return users(db.Table("users").WhereRaw("name like ?", "%"+r.FormValue("name")+"%"), r)
}

func Compared(r *web.Request) *web.Response {
	return rows(db.Select[holes.User](r, "select * from users where id = ? order by "+order(r.FormValue("sort")), r.FormValue("name")))
}

// order gives the order for a name that a request sends.
func order(name string) string {
	if name == "name" {
		return "name"
	}

	return "id"
}

func Raw(r *web.Request) *web.Response {
	return users(db.Table("users").WhereGt("id", db.Raw("0 + ?", r.FormValue("name"))), r)
}

func Native(r *web.Request) *web.Response {
	_, err := db.From(r).ExecContext(r, "delete from users where name = ?", r.FormValue("name"))

	return rows(0, err)
}

func Switched(r *web.Request) *web.Response {
	sort := "id"
	switch r.FormValue("sort") {
	case "name":
		sort = "name"
	case "newest":
		sort = "id desc"
	}

	return users(db.Table("users").OrderByRaw(sort), r)
}

func Looked(r *web.Request) *web.Response {
	allowed := map[string]bool{"id": true, "name": true}
	sort := r.FormValue("sort")
	if !allowed[sort] {
		sort = "id"
	}

	return users(db.Table("users").OrderByRaw(sort), r)
}

func Listed(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if !slices.Contains([]string{"id", "name"}, sort) {
		return web.NoContent()
	}

	return users(db.Table("users").OrderByRaw(sort), r)
}

func Matched(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if !regexp.MustCompile(`^[a-z]+$`).MatchString(sort) {
		return web.NoContent()
	}

	return users(db.Table("users").OrderByRaw("users."+sort), r)
}

func Parsed(r *web.Request) *web.Response {
	id := r.FormValue("name")
	if _, err := strconv.Atoi(id); err != nil {
		return web.NoContent()
	}

	return users(db.Table("users").WhereRaw("id = "+id), r)
}

func Refused(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if sort != "id" && sort != "name" {
		return web.NoContent()
	}

	return users(db.Table("users").OrderByRaw(sort), r)
}

func Ruled(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Lookup]()
	if err != nil {
		return web.Fail(err)
	}

	return users(db.Table("users").OrderByRaw(form.Sort), r)
}

func RuledHere(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Computed]()
	if err != nil {
		return web.Fail(err)
	}

	return users(db.Table("users").OrderByRaw(form.Name), r)
}

func Escaped(r *web.Request) *web.Response {
	return users(db.Table("users").WhereRaw("name = '"+strings.ReplaceAll(r.FormValue("name"), "'", "''")+"'"), r)
}

// Unescaped writes a text in quotes that Go adds, which the database reads as a name.
func Unescaped(r *web.Request) *web.Response {
	return users(db.Table("users").WhereRaw(fmt.Sprintf("id = %d", len(r.FormValue("name")))), r)
}

// Checked reads the same input again.
func Checked(r *web.Request) *web.Response {
	switch r.URL.Query().Get("sort") {
	case "id", "name":
		return users(db.Table("users").OrderByRaw(r.FormValue("sort")), r)
	}

	return web.NoContent()
}

func CheckedForm(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains([]string{"id", "name"}, form.Sort) {
		return web.NoContent()
	}

	return users(db.Table("users").OrderByRaw(form.Sort), r)
}

// CheckedTwice checks what holds the text.
func CheckedTwice(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	order := sort + " desc"
	if order != "id desc" {
		return web.NoContent()
	}

	return users(db.Table("users").OrderByRaw(order), r)
}

// Emptied reaches the query only without a text.
func Emptied(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if name != "" {
		return web.NoContent()
	}
	q := db.Table("users")
	if sort := r.FormValue("sort"); sort == "" {
		q = q.WhereRaw("name <> '" + sort + "'")
	}
	if sort := r.FormValue("sort"); sort != "" {
		q = q.Limit(5)
	} else {
		q = q.WhereRaw("name <> '" + sort + "'")
	}

	return users(q.WhereRaw("name <> '"+name+"'"), r)
}

// Refilled has another text by then.
func Refilled(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if len(sort) > 0 {
		sort = "id"
	}
	where := "id > 0"
	if r.Method == "HEAD" {
		where += r.FormValue("name")

		return web.NoContent()
	}
	if r.Method == "PATCH" {
		where += r.FormValue("name")
	} else {
		return users(db.Table("users").WhereRaw(where).WhereRaw("'' = '"+sort+"' or 1 = 1"), r)
	}

	return web.NoContent()
}

func Flagged(r *web.Request) *web.Response {
	column := ""
	if r.FormValue("sort") == "name" {
		column = r.FormValue("sort")
	} else {
		column = "id"
	}

	return users(db.Table("users").OrderByRaw(column), r)
}

// Tested asks a function, which may refuse the text.
func Tested(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if !known(sort) {
		return web.NoContent()
	}

	return users(db.Table("users").OrderByRaw(sort), r)
}

func known(name string) bool { return name == "id" }

func Quoted(r *web.Request) *web.Response {
	return users(db.Table("users").OrderBy(r.FormValue("sort")).WhereEq("name", r.FormValue("name")), r)
}

// Counted compares a number that is no column, so SQLite needs a number as the argument too.
func Counted(r *web.Request) *web.Response {
	least, err := strconv.Atoi(r.FormValue("name"))
	if err != nil {
		return web.Fail(err)
	}

	return users(db.Table("users").SelectRaw("min(id) as id, name").GroupBy("name").HavingRaw("count(*) > ?", least), r)
}

func CountedBetween(r *web.Request) *web.Response {
	least, err := strconv.Atoi(r.FormValue("name"))
	if err != nil {
		return web.Fail(err)
	}

	return users(db.Table("users").SelectRaw("min(id) as id, name").GroupBy("name").HavingRaw("count(*) between ? and 5", least), r)
}

// In gives a list of numbers.
func In(r *web.Request) *web.Response {
	var ids []int
	for text := range strings.SplitSeq(r.FormValue("name"), ",") {
		id, err := strconv.Atoi(text)
		if err != nil {
			return web.Fail(err)
		}
		ids = append(ids, id)
	}

	return users(db.Table("users").WhereRaw("id in (?)", db.In(ids)), r)
}

// Commands give the text to a program as an argument.
var Commands = []func(*web.Request) *web.Response{Run, Started, Piped}

func Run(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if strings.HasPrefix(name, "-") {
		return web.NoContent()
	}
	res, err := process.Run(r, "echo", name, "out.png")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Output)
}

func Started(r *web.Request) *web.Response {
	running, err := process.Start(r, "echo", "name: "+r.FormValue("name"))
	if err != nil {
		return web.Fail(err)
	}
	res, err := running.Wait()
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Output)
}

// Piped gives the text to a shell in a variable that the line has in quotes.
func Piped(r *web.Request) *web.Response {
	res, err := process.Env("NAME", r.FormValue("name")).Shell(r, `echo "name: $NAME" | cat`)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Output)
}

// Pages escape the text.
var Pages = []func(*web.Request) *web.Response{View, EscapedPage, Text, TextOfPage}

func View(r *web.Request) *web.Response {
	return web.View("page", map[string]any{"Name": r.FormValue("name")})
}

func EscapedPage(r *web.Request) *web.Response {
	return web.HTML("<h1>" + html.EscapeString(r.FormValue("name")) + "</h1>")
}

func Text(r *web.Request) *web.Response { return web.Text(r.FormValue("name")) }

// TextOfPage isn't rendered as HTML.
func TextOfPage(r *web.Request) *web.Response {
	return web.HTML(r.FormValue("name")).WithHeader("content-type", "text/plain")
}

// Mails escape the text.
var Mails = []func(*web.Request) *web.Response{Contact}

func Contact(r *web.Request) *web.Response {
	err := mail.Send(r, mail.Message{
		To:      []mail.Address{{Email: "a@example.com"}},
		Subject: "Hello from " + r.FormValue("name"),
		View:    "page",
		Data:    map[string]any{"Name": r.FormValue("name")},
	})

	return rows(0, err)
}

// Files are of a disk, which has no path out of its folder.
var Files = []func(*web.Request) *web.Response{File, Download}

func File(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(storage.From(r), "exports/"+form.Name)
}

func Download(r *web.Request) *web.Response {
	return web.DiskDownload(storage.From(r), "exports/"+r.PostFormValue("name"), "export.csv")
}
