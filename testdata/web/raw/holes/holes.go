// Package holes is the cases whose text of a request is read as SQL, as a shell line, as
// HTML, or as a path. Each input is called name or sort.
package holes

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/web"

	"example.com/app/web/raw/forms"
)

// A User is a row of the table users.
type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func rows[T any](value T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(value)
}

// Queries are those that the database reads.
var Queries = []func(*web.Request) *web.Response{
	Quoted, Contained, Listed, Compared, Unquoted, Sorted, Ordered, OrderedModel, Preferred, Trimmed, Asked, AskedFirst, Formatted, Grouped, Raw,
	Selected, SelectedInto, One, OneInto, Written, Script, Native, NativeRow, Prepared, Connected, Built, Added, Named, Queried, Agent, Referred,
	Bound, Validated, Filtered, Filled, Defaulted, Fields, Shown, Transacted, Typed, Parenthesized, Interval, Path, Branched, Either, Posted, Member, Chosen, Declared, Numbered, Joined, Doubled, Repeated, Prefixed, Counted, CountedBetween, Told, UnquotedFirst, NativeList,
}

func Quoted(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("name = '" + r.FormValue("name") + "'").Get[User](r)) // want `^r\.FormValue\("name"\) comes from the request, and the database reads it as SQL, since WhereRaw takes its text as it is: write a \? in place of the whole text in quotes, quotes included, and give that text as its argument$`
}

func Contained(r *web.Request) *web.Response {
	return rows(model.Query[User]().WhereRaw("name like '%" + r.FormValue("name") + "%'").Get(r)) // want `reads it as SQL, since WhereRaw takes its text as it is: write a \? in place of the whole text in quotes`
}

func Listed(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("name in ('a', '" + r.FormValue("name") + "')").Get[User](r)) // want `write a \? in place of the whole text in quotes`
}

func Compared(r *web.Request) *web.Response {
	return rows(db.Table("users").OrWhereRaw("id = " + r.FormValue("name")).Get[User](r)) // want `since OrWhereRaw takes its text as it is: write a \? in its place, and give it as an argument, converted with strconv when it is a number$`
}

func Unquoted(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("id in (" + r.FormValue("name") + ")").Get[User](r)) // want `since WhereRaw takes its text as it is: write a \? in its place, and give db\.In with a slice of the values as the argument, each converted with strconv when it is a number$`
}

func Sorted(r *web.Request) *web.Response {
	return rows(db.Table("users").OrderByRaw(r.FormValue("sort")).Get[User](r)) // want `^r\.FormValue\("sort"\) comes from the request, and the database reads it as SQL, since OrderByRaw takes its text as it is: give a value as the argument of a \?, converted with strconv when it is a number, and choose a column or an order in a switch over the ones that you allow$`
}

func Ordered(r *web.Request) *web.Response {
	sort := r.FormValue("sort")

	return rows(db.Table("users").OrderByRaw(sort + " desc").Get[User](r)) // want `^sort comes from the request, and the database reads it as SQL`
}

func OrderedModel(r *web.Request) *web.Response {
	var sort string
	sort = r.FormValue("sort")

	return rows(model.Query[User]().OrderByRaw(sort).Get(r)) // want `^sort comes from the request`
}

func Preferred(r *web.Request) *web.Response {
	return rows(db.Table("users").OrderByRaw(cmp.Or(r.FormValue("sort"), "id")).Get[User](r)) // want `^cmp\.Or\(r\.FormValue\("sort"\), "id"\) comes from the request`
}

func Trimmed(r *web.Request) *web.Response {
	sort := strings.ToLower(strings.TrimSpace(r.FormValue("sort")))

	return rows(db.Table("users").OrderByRaw(string(sort)).Get[User](r)) // want `^sort comes from the request`
}

func Asked(r *web.Request) *web.Response {
	q := db.Table("users")
	if name := r.FormValue("name"); name != "" {
		q = q.WhereRaw("name = '" + name + "'") // want `^name comes from the request`
	}

	return rows(q.Get[User](r))
}

func AskedFirst(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if name == "" || r.Method == "HEAD" {
		return web.NoContent()
	}

	return rows(db.Table("users").WhereRaw("name = '" + (name) + "'").Get[User](r)) // want `^name comes from the request`
}

func Formatted(r *web.Request) *web.Response {
	return rows(db.Select[User](r, fmt.Sprintf("select * from users where id > %d and name = '%s' and '%%' = '%%'", 0, r.FormValue("name")))) // want `^r\.FormValue\("name"\) comes from the request, .* since db\.Select takes its text as it is: write a \? in place of the whole text in quotes`
}

func Grouped(r *web.Request) *web.Response {
	return rows(db.Table("users").GroupBy("id", "name").HavingRaw("max(id) > " + r.FormValue("name")).Get[User](r)) // want `since HavingRaw takes its text as it is: write a \? in its place`
}

func Raw(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereGt("id", db.Raw("0 + "+r.FormValue("name"))).Get[User](r)) // want `since db\.Raw takes its text as it is: give a value`
}

func Selected(r *web.Request) *web.Response {
	return rows(db.Table("users").SelectRaw(r.FormValue("name") + " as name").Get[User](r)) // want `since SelectRaw takes`
}

func SelectedInto(r *web.Request) *web.Response {
	var users []User
	err := db.SelectInto(r, &users, "select * from users order by "+r.FormValue("sort")) // want `since db\.SelectInto takes`

	return rows(users, err)
}

func One(r *web.Request) *web.Response {
	return rows(db.SelectOne[User](r, "select * from users where name <> '"+r.FormValue("name")+"'")) // want `since db\.SelectOne takes .* in place of the whole text in quotes`
}

func OneInto(r *web.Request) *web.Response {
	var user User
	err := db.SelectOneInto(r, &user, "select * from users where id >= "+r.FormValue("name")+" limit 1") // want `since db\.SelectOneInto takes its text as it is: write a \? in its place`

	return rows(user, err)
}

func Written(r *web.Request) *web.Response {
	_, err := db.Exec(r, "update users set name = '"+r.FormValue("name")+"' where id = 1") // want `since db\.Exec takes`

	return rows(0, err)
}

func Script(r *web.Request) *web.Response {
	_, err := db.Unprepared(r, "update users set name = '"+r.FormValue("name")+"' where id = 1") // want `since db\.Unprepared takes its text as it is$`

	return rows(0, err)
}

func Native(r *web.Request) *web.Response {
	_, err := db.From(r).ExecContext(r, "delete from users where name = '"+r.FormValue("name")+"'") // want `since ExecContext takes its text as it is: write a placeholder of the database in place of the whole text in quotes`

	return rows(0, err)
}

func NativeRow(r *web.Request) *web.Response {
	var id int64
	err := db.From(r).QueryRowContext(r, "select id from users where id > "+r.FormValue("name")).Scan(&id) // want `since QueryRowContext takes its text as it is: write a placeholder of the database in its place`

	return rows(id, err)
}

func Prepared(r *web.Request) *web.Response {
	statement, err := db.From(r).PrepareContext(r, "select id from users where id > "+r.FormValue("name")) // want `since PrepareContext takes its text as it is$`
	if err != nil {
		return web.Fail(err)
	}

	return rows(0, statement.Close())
}

func Connected(r *web.Request) *web.Response {
	return rows((*db.DB).Exec(db.From(r), r, "delete from users where id = "+r.FormValue("name"))) // want `since Exec takes its text as it is: write a \? in its place`
}

func Built(r *web.Request) *web.Response {
	name := r.FormValue("name")
	where := "name = '" + name + "'" // want `^name comes from the request, .* since db\.Select takes`
	query := "select * from users where " + where

	return rows(db.Select[User](r, query))
}

func Added(r *web.Request) *web.Response {
	query := "select * from users where 1 = 1"
	if name := r.FormValue("name"); name != "" {
		query += " and name = '" + name + "'" // want `^name comes from the request, .* in place of the whole text in quotes`
	}
	query += " limit 5"

	return rows(db.Select[User](r, query))
}

func Named(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("name = '" + r.URL.Query().Get("name") + "'").Get[User](r)) // want `^r\.URL\.Query\(\)\.Get\("name"\) comes from the request`
}

func Queried(r *web.Request) *web.Response {
	q := r.URL.Query()
	if !q.Has("sort") {
		return web.NoContent()
	}

	return rows(db.Table("users").OrderByRaw(q.Get("sort")).Get[User](r)) // want `^q\.Get\("sort"\) comes from the request`
}

func Agent(r *web.Request) *web.Response {
	_, err := db.Exec(r, "insert into users (name) values ('"+r.Header.Get("User-Agent")+"')") // want `^r\.Header\.Get\("User-Agent"\) comes from the request`

	return rows(0, err)
}

func Referred(r *web.Request) *web.Response {
	_, err := db.Exec(r, "insert into users (name) values ('"+r.Referer()+"'), ('"+r.UserAgent()+"')") // want `^r\.Referer\(\) comes from the request` `^r\.UserAgent\(\) comes from the request`

	return rows(0, err)
}

func Bound(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}

	return rows(db.Table("users").WhereRaw("name = '" + form.Name + "'").Get[User](r)) // want `^form\.Name comes from the request`
}

func Validated(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Lookup]()
	if err != nil {
		return web.Fail(err)
	}

	return rows(db.Table("users").WhereRaw("name = '" + form.Name + "'").OrderByRaw(form.Sort).Get[User](r)) // want `^form\.Name comes from the request`
}

func Filtered(r *web.Request) *web.Response {
	filters := forms.Search{Sort: "id", Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	return rows(db.Table("users").OrderByRaw(filters.Sort).Get[User](r)) // want `^filters\.Sort comes from the request`
}

func Filled(r *web.Request) *web.Response {
	var form struct {
		Name string `json:"name"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	name := form.Name

	return rows(db.Table("users").WhereRaw("name = '" + name + "'").Get[User](r)) // want `^name comes from the request`
}

func Defaulted(r *web.Request) *web.Response {
	form, err := r.Query[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Sort == "" {
		form.Sort = "id"
	}
	name := form.Name
	if name == "" {
		name = "a"
	}

	return rows(db.Table("users").WhereRaw("name = '" + name + "'").OrderByRaw(form.Sort).Get[User](r)) // want `^name comes from the request` `^form\.Sort comes from the request`
}

func Fields(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Page < 1 {
		form.Page = 1
	}

	return rows(db.Table("users").WhereRaw("name = '" + form.Name + "'").Offset(form.Page - 1).Limit(5).Get[User](r)) // want `^form\.Name comes from the request`
}

// Shown gives the text to a log and to a view, which tell nothing about it.
func Shown(r *web.Request) *web.Response {
	name := r.FormValue("name")
	fmt.Println("searching for", name)
	users, err := db.Table("users").WhereRaw("name = '" + name + "'").Get[User](r) // want `^name comes from the request`
	if err != nil {
		return web.Fail(err)
	}

	return web.View("users", map[string]any{"name": name, "users": users})
}

func Transacted(r *web.Request) *web.Response {
	name := r.FormValue("name")
	err := db.Transaction(r, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update users set name = '"+name+"' where id = 1") // want `^name comes from the request`

		return err
	})

	return rows(0, err)
}

func Typed(r *web.Request) *web.Response {
	type order string
	sort := order(r.FormValue("sort"))

	return rows(db.Table("users").OrderByRaw(string(sort)).Get[User](r)) // want `^sort comes from the request`
}

// Parenthesized has the input after a (, where it may be a column.
func Parenthesized(r *web.Request) *web.Response {
	return rows(db.Table("users").OrderByRaw("(" + r.FormValue("sort") + ")").Get[User](r)) // want `choose a column or an order in a switch over the ones that you allow$`
}

// Interval has a text in quotes that no ? may stand for.
func Interval(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("name <> x'00" + r.FormValue("name") + "'").Get[User](r)) // want `: give a value as the argument of a \?`
}

// Path ends with -> before the input, which PostgreSQL and MySQL read with a literal alone.
func Path(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("name->" + r.FormValue("name") + " is null").Get[User](r)) // want `: give a value as the argument of a \?`
}

func Branched(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if name == "" {
		return web.NoContent()
	} else {
		return rows(db.Table("users").WhereRaw("name = '" + name + "'").Get[User](r)) // want `^name comes from the request`
	}
}

func Either(r *web.Request) *web.Response {
	name := r.FormValue("name")
	q := db.Table("users")
	if name == "" {
		q = q.Latest("id")
	} else {
		q = q.Limit(5)
	}

	return rows(q.WhereRaw("name = '" + name + "'").Get[User](r)) // want `^name comes from the request`
}

func Posted(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("name = '" + r.PostFormValue("name") + "'").Get[User](r)) // want `^r\.PostFormValue\("name"\) comes from the request`
}

func Member(r *web.Request) *web.Response {
	return rows(model.Query[User]().OrWhereRaw("id < " + r.FormValue("name")).Get(r)) // want `since OrWhereRaw takes its text as it is: write a \? in its place`
}

// Chosen adds to the text in one clause of a switch over something else.
func Chosen(r *web.Request) *web.Response {
	where := "1 = 1"
	switch r.Method {
	case "POST":
		where += " and name = '" + r.FormValue("name") + "'" // want `^r\.FormValue\("name"\) comes from the request`
	}

	return rows(db.Table("users").WhereRaw(where).Get[User](r))
}

func Declared(r *web.Request) *web.Response {
	var sort = r.FormValue("sort")
	_ = sort

	return rows(db.Table("users").OrderByRaw(sort).Get[User](r)) // want `^sort comes from the request`
}

// Numbered has another check of the text's emptiness, and one of another text.
func Numbered(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if name != "" && r.Method == "POST" {
		r.Report(nil)
	} else if name == "" {
		r.Report(nil)
	}
	if name == "" {
		r.Report(nil)
	} else {
		for range 1 {
			r.Report(nil)
		}
	}

	return rows(db.Table("users").WhereRaw("name = '" + name + "'").Get[User](r)) // want `^name comes from the request`
}

// Joined adds the text to itself.
func Joined(r *web.Request) *web.Response {
	name := r.FormValue("name")
	where := "name = '" + name + "'" // want `^name comes from the request`
	where += " or id = 1"
	copied := where
	_ = copied

	return rows(db.Table("users").WhereRaw(where).Get[User](r))
}

// Doubled adds the text to itself by another variable.
func Doubled(r *web.Request) *web.Response {
	name := r.FormValue("name") // want `^r\.FormValue\("name"\) comes from the request`
	copied := name
	name += copied

	return rows(db.Table("users").WhereRaw("name = '" + name + "'").Get[User](r))
}

// Repeated has one report for a text that is in the SQL twice.
func Repeated(r *web.Request) *web.Response {
	order := "max(1, " + r.FormValue("sort") + ")" // want `^r\.FormValue\("sort"\) comes from the request`

	return rows(db.Table("users").OrderByRaw(order + ", " + order).Get[User](r))
}

// Prefixed has a part before the text that isn't known, and may open a quote.
func Prefixed(r *web.Request) *web.Response {
	return rows(db.Select[User](r, selected()+" where name = '"+r.FormValue("name")+"'")) // want `: give a value as the argument of a \?`
}

// UnquotedFirst has more in the list than the text.
func UnquotedFirst(r *web.Request) *web.Response {
	return rows(db.Table("users").WhereRaw("id in (" + r.FormValue("name") + ", 3)").Get[User](r)) // want `: give a value as the argument of a \?, converted with strconv when it is a number, and choose`
}

// NativeList is of a method that doesn't expand db.In.
func NativeList(r *web.Request) *web.Response {
	_, err := db.From(r).ExecContext(r, "delete from users where id in ("+r.FormValue("name")+")") // want `: give a value as the argument of a placeholder of the database, converted with strconv when it is a number, and choose`

	return rows(0, err)
}

// Counted compares a number that is no column.
func Counted(r *web.Request) *web.Response {
	return rows(db.Table("users").SelectRaw("min(id) as id, name").GroupBy("name").HavingRaw("count(*) > " + r.FormValue("name")).Get[User](r)) // want `since HavingRaw takes its text as it is: write a \? in its place, and give it as an argument, converted with strconv when it is a number$`
}

func CountedBetween(r *web.Request) *web.Response {
	return rows(db.Table("users").SelectRaw("min(id) as id, name").GroupBy("name").HavingRaw("count(*) between " + r.FormValue("name") + " and 5").Get[User](r)) // want `: give a value as the argument of a \?, converted with strconv when it is a number, and choose a column`
}

// Told prints the text, and has it in an error that it only logs.
func Told(r *web.Request) *web.Response {
	name := r.FormValue("name")
	fmt.Fprintf((os.Stdout), "searching for %s\n", name)
	fmt.Fprintln(os.Stderr, name)
	slog.Info("search", "error", fmt.Errorf("no user %s", name))

	return rows(db.Table("users").WhereRaw("name = '" + name + "'").Get[User](r)) // want `^name comes from the request`
}

func selected() string { return "select * from users" }

// Handler makes a handler.
func Handler() web.Handler {
	return func(r *web.Request) *web.Response {
		return rows(db.Table("users").WhereRaw("name = '" + r.FormValue("name") + "'").Get[User](r)) // want `^r\.FormValue\("name"\) comes from the request`
	}
}

// Commands are those that a shell runs.
var Commands = []func(*web.Request) *web.Response{Echo, EchoQuoted, Started, Runner, RunnerStarted, Program, ProgramStarted, Piped, Remote, Prepended, Local, Assigned, AssignedPath, Evaluated, Interpreted, Clustered, Tested, TestedInOne, PasswordAsked}

func output(res *process.Result, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Output)
}

func wait(running *process.Running, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return output(running.Wait())
}

func Echo(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo "+r.FormValue("name")+" out.png")) // want `^r\.FormValue\("name"\) comes from the request, and the shell runs the commands in it, since process\.Shell takes its text as it is: start the program itself with process\.Run, with r\.FormValue\("name"\) in an argument of its own, and refuse a text that starts with -$`
}

func EchoQuoted(r *web.Request) *web.Response {
	name := r.FormValue("name")

	return output(process.Shell(r, fmt.Sprintf("echo '%v'", name))) // want `^name comes from the request, and the shell runs the commands in it`
}

func Started(r *web.Request) *web.Response {
	return wait(process.StartShell(r, "echo "+r.FormValue("name"))) // want `since process\.StartShell takes its text as it is: start the program itself with process\.Start, with`
}

func Runner(r *web.Request) *web.Response {
	return output(process.Dir("/").Shell(r, "echo "+r.FormValue("name"))) // want `since Shell takes its text as it is: start the program itself with process\.Run, with`
}

func RunnerStarted(r *web.Request) *web.Response {
	return wait(process.Dir("/").StartShell(r, "echo "+r.FormValue("name"))) // want `since StartShell takes its text`
}

func Program(r *web.Request) *web.Response {
	return output(process.Run(r, "sh", "-c", "echo "+r.FormValue("name"))) // want `since process\.Run takes its text as it is: start the program itself with process\.Run, with`
}

func ProgramStarted(r *web.Request) *web.Response {
	return wait(process.Dir("/").Start(r, "/bin/sh", "-c", "echo "+r.FormValue("name"))) // want `since Start takes its text as it is: start the program itself with process\.Start, with`
}

func Piped(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo "+r.FormValue("name")+" | cat")) // want `since process\.Shell takes its text as it is$`
}

// Prepended has a part that isn't known, and may start another program.
func Prepended(r *web.Request) *web.Response {
	return output(process.Shell(r, os.Getenv("LARAVEL_GO_LINT_NONE")+"echo "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// Local has the text in the name of the program.
func Local(r *web.Request) *web.Response {
	return output(process.Shell(r, "./"+r.FormValue("name")+" --all")) // want `since process\.Shell takes its text as it is$`
}

// Assigned sets a variable for the program, which only a shell does.
func Assigned(r *web.Request) *web.Response {
	return output(process.Shell(r, "LANG=C echo "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// AssignedPath sets a variable to a path that ends like the name of a program.
func AssignedPath(r *web.Request) *web.Response {
	return output(process.Shell(r, "X=/usr/bin/cat "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// Evaluated has an option that takes code, and stays code as an argument.
func Evaluated(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo --execute="+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// Interpreted names a program that takes code.
func Interpreted(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo python3.12 "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// Clustered has the option for code after another one, as in perl -ne.
func Clustered(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo -ne "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// Tested has the option of zip for the program that tests the archive.
func Tested(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo zip a.zip b -T -TT "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func TestedInOne(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo zip a.zip b -TqTT "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// PasswordAsked has the option of wget for the program that asks for a password.
func PasswordAsked(r *web.Request) *web.Response {
	return output(process.Shell(r, "echo wget --use-askpass="+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// Remote gives the line to another shell, which would read an argument as code too.
func Remote(r *web.Request) *web.Response {
	return output(process.Shell(r, "sh -c 'echo "+r.FormValue("name")+"'")) // want `since process\.Shell takes its text as it is$`
}

// Each of these runs the program that an argument names, or installs one, so
// that an argument of its own makes no input safe.
func Packaged(r *web.Request) *web.Response {
	return output(process.Shell(r, "npx "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func Dockered(r *web.Request) *web.Response {
	return output(process.Shell(r, "docker run "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func GoRun(r *web.Request) *web.Response {
	return output(process.Shell(r, "/usr/local/go/bin/go run "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func Installed(r *web.Request) *web.Response {
	return output(process.Shell(r, "gem install "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// So does each of these, or it may, since nothing is known of the program.
func UvRun(r *web.Request) *web.Response {
	return output(process.Shell(r, "uv run "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func Pnpx(r *web.Request) *web.Response {
	return output(process.Shell(r, "pnpx "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func PoetryRun(r *web.Request) *web.Response {
	return output(process.Shell(r, "poetry run "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func CondaRun(r *web.Request) *web.Response {
	return output(process.Shell(r, "conda run "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func Tsx(r *web.Request) *web.Response {
	return output(process.Shell(r, "tsx "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func RFile(r *web.Request) *web.Response {
	return output(process.Shell(r, "Rscript "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func ComposeRun(r *web.Request) *web.Response {
	return output(process.Shell(r, "docker-compose run "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func DockerExe(r *web.Request) *web.Response {
	return output(process.Shell(r, "docker.exe run "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func Taskset(r *web.Request) *web.Response {
	return output(process.Shell(r, "taskset 1 "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func Git(r *web.Request) *web.Response {
	return output(process.Shell(r, "git "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func Submodules(r *web.Request) *web.Response {
	return output(process.Shell(r, "git submodule foreach "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

func OwnProgram(r *web.Request) *web.Response {
	return output(process.Shell(r, "./bin/task "+r.FormValue("name"))) // want `since process\.Shell takes its text as it is$`
}

// Logged has the name of a runner in an argument of another program.
func Logged(r *web.Request) *web.Response {
	return output(process.Shell(r, "git log -- docker "+r.FormValue("name"))) // want `start the program itself with process\.Run, with r\.FormValue\("name"\) in an argument of its own`
}

// Pages are those that a browser renders.
var Pages = []func(*web.Request) *web.Response{Page, PageWithStatus, PageOfForm}

func Page(r *web.Request) *web.Response {
	return web.HTML("<h1>" + r.URL.Query().Get("name") + "</h1>") // want `^r\.URL\.Query\(\)\.Get\("name"\) comes from the request, and the browser runs the scripts in it, since web\.HTML sends its text as it is: render a view with web\.View, which escapes it$`
}

func PageWithStatus(r *web.Request) *web.Response {
	return web.HTML(r.FormValue("name")).WithStatus(404).WithHeader("X-Page", "1") // want `^r\.FormValue\("name"\) comes from the request, and the browser runs`
}

func PageOfForm(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Lookup]()
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML(fmt.Sprintf("<p>%s</p>", form.Name)) // want `^form\.Name comes from the request, and the browser runs`
}

// Mails are those that a mail program renders.
var Mails = []func(*web.Request) *web.Response{Contact}

func Contact(r *web.Request) *web.Response {
	err := mail.Send(r, mail.Message{
		To:      []mail.Address{{Email: "a@example.com"}},
		Subject: "Hello from " + r.FormValue("name"),
		HTML:    "<p>" + r.FormValue("name") + "</p>", // want `^r\.FormValue\("name"\) comes from the request, and its HTML becomes a part of the email, since the HTML of a mail\.Message is sent as it is: set View and Data in its place, since a view escapes the text$`
	})

	return rows(0, err)
}

// Files are those that lead out of a folder.
var Files = []func(*web.Request) *web.Response{File, Download, Report, Folder}

func File(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}

	return web.File("exports/" + form.Name) // want `^form\.Name comes from the request, and may lead out of the folder, since web\.File follows each \.\. in its path: serve the file from a storage disk with web\.DiskFile, which refuses such a path$`
}

func Download(r *web.Request) *web.Response {
	return web.Download("exports/"+r.PostFormValue("name"), "export.csv") // want `since web\.Download follows each \.\. in its path: serve the file from a storage disk with web\.DiskDownload`
}

func Folder(r *web.Request) *web.Response {
	return web.File(folder() + "/" + r.PostFormValue("name")) // want `^r\.PostFormValue\("name"\) comes from the request, and may lead out of the folder`
}

func folder() string { return "exports" }

func Report(r *web.Request) *web.Response {
	return web.File("exports/report-" + r.PostFormValue("name")) // want `^r\.PostFormValue\("name"\) comes from the request, and may lead out of the folder`
}
