// Package readme_test checks that every example in the README and the docs
// pages reports what the page says, that the fix it shows as a diff leaves no
// report, and that the examples a page lists as silent report nothing.
package readme_test

import (
	"errors"
	"fmt"
	"go/token"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/analyzers"
	"github.com/mpyw/laravel-go-lint/internal/oddcode"
)

// An example is the code of a table row of a page, and the report it must
// have: the one that the page gives, or "" for a row of a silent table. A row
// that is a diff gives two examples, one for each side.
type example struct {
	page, side, code, report string
}

// The sides of a diff. The side of an example that is Go code is "".
const (
	oldSide = "old side (the lines with a space or -)"
	newSide = "new side (the lines with a space or +)"
)

// String says which example this is, for a failure.
func (e example) String() string {
	if e.side == "" {
		return fmt.Sprintf("the %s example\n%s\n", e.page, e.code)
	}

	return fmt.Sprintf("the %s of the %s diff, which is\n%s\n", e.side, e.page, e.code)
}

var (
	// Any table or row tag, with attributes or not, so a table the test
	// can't read is counted and fails it.
	tableTag      = regexp.MustCompile(`<table\b`)
	rowTag        = regexp.MustCompile(`<tr\b`)
	tablePattern  = regexp.MustCompile(`(?s)<table>\s*<thead>\s*<tr>(.*?)</tr>\s*</thead>\s*<tbody>(.*?)</tbody>\s*</table>`)
	rowPattern    = regexp.MustCompile("(?s)<td>\\s*```(go|diff)\\n(.*?)```\\s*</td>\\s*<td>(.*?)</td>")
	reportPattern = regexp.MustCompile(`^(❌ |⚠️ )?<code>(.*?)</code>`)
	// A text block, which has no place for the label of a report.
	textPattern = regexp.MustCompile("(?m)^```text\n(.*)")
)

// legend says what the labels of the reports stand for. The README and each page with reports
// have it.
const legend = `| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |`

// The header of a table of reports, and of a table of silent examples.
const (
	reportedHeader = "<th>Code</th><th>Report</th>"
	silentHeader   = "<th>Code</th><th>Why it isn't checked</th>"
)

// pages are the files whose tables hold examples: the README and every
// docs page.
func pages(t *testing.T) []string {
	t.Helper()
	docs, err := filepath.Glob("../../docs/*.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) == 0 {
		t.Fatal("there are no docs pages")
	}

	return append([]string{"../../README.md"}, docs...)
}

// examples reads every table of every page.
func examples(t *testing.T) []example {
	t.Helper()
	var es []example
	for _, path := range pages(t) {
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		found, err := examplesOf(filepath.Base(path), string(text))
		if err != nil {
			t.Fatal(err)
		}
		es = append(es, found...)
	}

	return es
}

// examplesOf reads every table of a page. A table it can't read, or a row
// whose code isn't a Go block or a diff, is an error, so no example goes
// unchecked. So is a report without a label before it.
func examplesOf(page, text string) ([]example, error) {
	var es []example
	tables := tablePattern.FindAllStringSubmatchIndex(text, -1)
	if n := len(tableTag.FindAllStringIndex(text, -1)); n != len(tables) {
		return nil, fmt.Errorf("%s has %d tables, but the test reads only %d", page, n, len(tables))
	}
	for _, table := range tables {
		header, body := text[table[2]:table[3]], text[table[4]:table[5]]
		rows := rowPattern.FindAllStringSubmatch(body, -1)
		if n := len(rowTag.FindAllStringIndex(body, -1)); n != len(rows) {
			return nil, fmt.Errorf("a table of %s has %d rows, but only %d hold a go or a diff block and a cell", page, n, len(rows))
		}
		for _, m := range rows {
			language, code, cell := m[1], m[2], m[3]
			switch header {
			case reportedHeader:
				r := reportPattern.FindStringSubmatch(strings.TrimSpace(cell))
				if r == nil {
					return nil, fmt.Errorf("the %s row for %q gives no report", page, code)
				}
				if r[1] == "" {
					return nil, fmt.Errorf("the %s report %q needs a label before it, ❌ or ⚠️", page, r[2])
				}
				// HTML shows a run of spaces as one, so a page writes
				// each space after the first as &nbsp;, which stands
				// for a space.
				if strings.Contains(r[2], "  ") {
					return nil, fmt.Errorf("the %s report %q holds two spaces, which HTML shows as one: write the second as &nbsp;", page, r[2])
				}
				report := html.UnescapeString(strings.ReplaceAll(r[2], "&nbsp;", " "))
				if language == "go" {
					es = append(es, example{page, "", code, report})
					continue
				}
				before, after, err := sides(code)
				if err != nil {
					return nil, fmt.Errorf("the %s diff\n%s\n%w", page, code, err)
				}
				es = append(es, example{page, oldSide, before, report}, example{page, newSide, after, ""})
			case silentHeader:
				if language != "go" {
					return nil, fmt.Errorf("the %s row for %q is a diff, but a silent example has no report to fix", page, code)
				}
				es = append(es, example{page, "", code, ""})
			default:
				return nil, fmt.Errorf("%s has a table whose header is %q, which is neither %q nor %q", page, header, reportedHeader, silentHeader)
			}
		}
		if _, ok := settings[page]; !ok && len(rows) > 0 {
			return nil, fmt.Errorf("%s has examples, but settings has no source for them", page)
		}
	}

	if m := textPattern.FindStringSubmatch(text); m != nil {
		return nil, fmt.Errorf("the %s report %q is in a text block, which holds no label: write ❌ or ⚠️ and the report as code", page, m[1])
	}

	return es, nil
}

// sides cuts a diff into the code before the change and the code after it.
// Each line starts with a space, - or +, which isn't part of the code. An
// empty line is one of both sides, since editors drop a space at the end.
func sides(diff string) (before, after string, err error) {
	for line := range strings.Lines(diff) {
		switch line[0] {
		case '\n':
			before += line
			after += line
		case ' ':
			before += line[1:]
			after += line[1:]
		case '-':
			before += line[1:]
		case '+':
			after += line[1:]
		default:
			return "", "", fmt.Errorf("has the line %q, which doesn't start with a space, - or +", line)
		}
	}
	if before == after {
		return "", "", errors.New("changes nothing")
	}
	if strings.TrimSpace(after) == "" {
		return "", "", errors.New("has no code on its new side, so it shows no fix")
	}

	return before, after, nil
}

// row is a table of a page with one row.
func row(header, language, code, cell string) string {
	return "<table>\n<thead>\n<tr>" + header + "</tr>\n</thead>\n<tbody>\n<tr>\n<td>\n\n```" +
		language + "\n" + code + "```\n\n</td>\n<td>" + cell + "</td>\n</tr>\n</tbody>\n</table>\n"
}

func TestExamplesOfAPage(t *testing.T) {
	const report = "❌ <code>a &lt; b</code>"
	for _, tt := range []struct {
		name, text string
		want       []example
		err        string
	}{
		{"Go code with a report", row(reportedHeader, "go", "f()\n", report), []example{{"console.md", "", "f()\n", "a < b"}}, ""},
		{"Go code that is silent", row(silentHeader, "go", "f()\n", "It is right."), []example{{"console.md", "", "f()\n", ""}}, ""},
		{
			"a diff",
			row(reportedHeader, "diff", " func() {\n-\tf(1)\n+\tx := 2\n+\tf(x)\n\n \tg()\n }\n", report),
			[]example{
				{"console.md", oldSide, "func() {\n\tf(1)\n\n\tg()\n}\n", "a < b"},
				{"console.md", newSide, "func() {\n\tx := 2\n\tf(x)\n\n\tg()\n}\n", ""},
			},
			"",
		},
		{
			"a diff that only takes a line away",
			row(reportedHeader, "diff", " f()\n-g()\n", report),
			[]example{{"console.md", oldSide, "f()\ng()\n", "a < b"}, {"console.md", newSide, "f()\n", ""}},
			"",
		},
		{"a line without a mark", row(reportedHeader, "diff", " f(func() {\n-\tg()\n\th()\n })\n", report), nil, "doesn't start with a space, - or +"},
		{"a diff that changes nothing", row(reportedHeader, "diff", " f()\n", report), nil, "changes nothing"},
		{"a diff that takes all the code away", row(reportedHeader, "diff", "-f()\n\n-g()\n", report), nil, "has no code on its new side"},
		{"a silent diff", row(silentHeader, "diff", "-f()\n+g()\n", "It is right."), nil, "no report to fix"},
		{"another language", row(reportedHeader, "console", "$ f\n", report), nil, "only 0 hold a go or a diff block"},
		{"a row without a report", row(reportedHeader, "diff", "-f()\n+g()\n", "a"), nil, "gives no report"},
		{"a report without a label", "#### F\n\n❌ It fails.\n\n" + row(reportedHeader, "go", "f()\n", "<code>a</code>"), nil, "needs a label"},
		{"a report in a text block", "```text\na\n```\n", nil, "is in a text block"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := examplesOf("console.md", tt.text)
			if !slices.Equal(got, tt.want) {
				t.Errorf("the page has the examples %q, not %q", got, tt.want)
			}
			if tt.err == "" && err != nil || tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)) {
				t.Errorf("the error is %v, not one with %q", err, tt.err)
			}
		})
	}
}

func TestEachPageWithReportsSaysWhatTheLabelsStandFor(t *testing.T) {
	for _, path := range pages(t) {
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if (strings.Contains(string(text), reportedHeader) || filepath.Base(path) == "README.md") && !strings.Contains(string(text), "\n"+legend+"\n") {
			t.Errorf("%s has no table with the legend %q", path, legend)
		}
	}
}

// The models preamble declares what the models page's examples use, as
// the models package and its surroundings do.
const modelsPreamble = `package %s

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var (
	ctx       context.Context
	u         User
	p         Post
	c         Comment
	a         Address
	admin     Role
	name      string
	comments  func(*model.Builder[Comment]) *model.Builder[Comment]
	users     *factory.Factory[User]
	posts     *factory.Factory[Post]
	userRoles *factory.Factory[UserRole]
	_         = db.Values{}
	_         = []any{ctx, u, p, c, a, admin, name, comments, users, posts, userRoles}
)
`

// The writes preamble has the model and the application of the examples of modelwrite that
// handle a request.
const writesPreamble = `package %s

import (
	"time"

	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type Post struct {
	ID        int64      ` + "`json:\"id\"`" + `
	Title     string     ` + "`json:\"title\"`" + `
	DeletedAt *time.Time ` + "`json:\"-\"`" + `
}

var (
	_ = laravel.Options{Logger: nil}
	_ = date.Now
	_ = db.Values{}
	_ = model.Query[Post]
)
`

// The sometimes preamble is the writes preamble with the validation package, for the
// updates of the fields that a request may omit.
var sometimesPreamble = strings.Replace(writesPreamble, `"go.laravel.com/db"`, `"go.laravel.com/db"
	"go.laravel.com/validation"`, 1) + `
var _ validation.Rules
`

// The factories preamble declares what the factories page's examples
// use: the factories of testdata/factory/relation, and its Book, Tag, and
// Author, whose books are has_many.
const factoriesPreamble = `package %s

import (
	"context"
	"database/sql/driver"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

type Book struct {
	ID       int64
	AuthorID int64
}

type Author struct {
	ID    int64
	Books []Book ` + "`model:\"has_many\"`" + `
	Tags  []Tag  ` + "`model:\"belongs_to_many\"`" + `
}

type Tag struct{ ID int64 }

var (
	ctx       context.Context
	u         User
	users     *factory.Factory[User]
	posts     *factory.Factory[Post]
	comments  *factory.Factory[Comment]
	userRoles *factory.Factory[UserRole]
	authors   *factory.Factory[Author]
	books     *factory.Factory[Book]
	fake      *factory.Faker
	_         = time.Hour
	_         driver.Valuer
	_         model.Model
	_         = db.Values{}
	_         = []any{ctx, u, users, posts, comments, userRoles, authors, books}
)
`

// The scheduling preamble declares what the scheduling page's examples
// use. Their statements run in a schedule function, which receives s, and
// their declarations, such as a function that returns laravel.Options, are
// the package's own.
const schedulingPreamble = `package %s

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/schedule"
	"go.laravel.com/task"
)

type Package struct{}

type SendEmails struct{}

func (SendEmails) Handle(context.Context) error { return nil }

func flush(context.Context) error { return nil }

func double(_ context.Context, n int) (int, error) { return 2 * n, nil }

func show(context.Context, int) error { return nil }

func fromCache(context.Context) (int, error) { return 1, nil }

func fromDisk(context.Context) (int, error) { return 1, nil }

var (
	run   func(context.Context) error
	expr  string
	name  string
	at    string
	every time.Duration
	more  []laravel.Tick
	items []int
	limit int
	fns   []func(context.Context) (int, error)
	_     = time.February
	_     *schedule.Schedule
	_     laravel.Tick
	_     task.TimeoutError
)
`

// The auth preamble declares what the auth page's examples use: Member and
// Accounts, which the page shows, and the rest.
const authPreamble = `package %s

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	fixtures "example.com/app/auth/column"
)

type (
	Member   = fixtures.Member
	Accounts = fixtures.Accounts
)

type Team struct{ ID, OwnerID int64 }

type Signup struct{ Email, Password string }

type Account struct {
	ID       int64
	Email    string
	Password string ` + "`json:\"-\"`" + `
}

func (a Account) AuthIdentifier() string    { return "" }
func (a Account) AuthPassword() string      { return a.Password }
func (a Account) AuthRememberToken() string { return "" }

func prepare(*Account) {}

type Join struct{ Email, Password string }

func (f *Join) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

type Imported struct{ PasswordHash string }

type Profile struct {
	ID             int64
	Name, Password string
}

func (p Profile) AuthIdentifier() string    { return "" }
func (p Profile) AuthPassword() string      { return p.Password }
func (p Profile) AuthRememberToken() string { return "" }

func find(*web.Request) *Profile { return nil }

var orders web.Handler

func prepareProfile(*Profile) {}

type Subscriber struct {
	ID        int64
	Email     string
	TwoFactor *crypt.Encrypted[auth.TwoFactorCredentials] ` + "`json:\"-\"`" + `
}

func (s Subscriber) AuthIdentifier() string    { return "" }
func (s Subscriber) AuthPassword() string      { return "" }
func (s Subscriber) AuthRememberToken() string { return "" }

func UpdateTeam(team *Team) auth.Ability[Member] {
	return func(_ context.Context, member *Member) error {
		return auth.Allow(member.ID == team.OwnerID)
	}
}

var (
	ctx    context.Context
	team   *Team
	member *Member
	login  string
	column string
	_      laravel.UserProvider
	_      auth.Users[Member] = Accounts{}
	_      = strconv.Itoa
	_      = sql.ErrNoRows
	_      = errors.Is
	_      *routing.Channels
	_      *web.Request
	_      model.Model
	_      = fmt.Sprint
	_      = hash.Check
	_      = strings.HasPrefix
	_      = social.GitHub
	_      = crypt.AES256CBC
	_      = json.Valid
	_      = os.Getenv
)
`

// The auth program preamble declares the user types and providers of the examples of
// the auth page that need a whole program. It doesn't import the fixtures of the other
// examples, since those register providers of their own.
const authProgramPreamble = `package main // %s

import (
	"context"
	"strconv"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type Clerk struct {
	ID    int64
	Email string
}

func (Clerk) AuthIdentifier() string    { return "" }
func (Clerk) AuthPassword() string      { return "" }
func (Clerk) AuthRememberToken() string { return "" }

type clerks struct{ auth.ModelUsers[Clerk] }

func challenge(*web.Request) *web.Response { return web.Text("") }

var (
	_ = crypt.New
	_ = strconv.Itoa
)

type Staff struct {
	ID     int64
	Handle string
}

func (Staff) AuthIdentifier() string    { return "" }
func (Staff) AuthPassword() string      { return "" }
func (Staff) AuthRememberToken() string { return "" }

type staffUsers struct{ auth.ModelUsers[Staff] }

func (staffUsers) FindByEmail(context.Context, string) (*Staff, error) { return nil, nil }

type Keyed struct {
	ID    int64 ` + "`db:\"staff_id\"`" + `
	Email string
}

func (Keyed) AuthIdentifier() string    { return "" }
func (Keyed) AuthPassword() string      { return "" }
func (Keyed) AuthRememberToken() string { return "" }

type keyedUsers struct{ auth.ModelUsers[Keyed] }

func (keyedUsers) UpdateRememberToken(context.Context, *Keyed, string) error { return nil }

type Verified struct{ ID int64 }

func (Verified) AuthIdentifier() string       { return "" }
func (Verified) AuthPassword() string         { return "" }
func (Verified) AuthRememberToken() string    { return "" }
func (Verified) HasVerifiedEmail() bool       { return false }
func (Verified) EmailForVerification() string { return "" }

type lookups struct{}

func (lookups) Find(context.Context, string) (*Verified, error)                { return nil, nil }
func (lookups) FindForLogin(context.Context, string) (*Verified, error)        { return nil, nil }
func (lookups) FindByEmail(context.Context, string) (*Verified, error)         { return nil, nil }
func (lookups) UpdatePassword(context.Context, *Verified, string) error        { return nil }
func (lookups) UpdateRememberToken(context.Context, *Verified, string) error   { return nil }

var (
	_ *config.Config
	_ *web.Request
	_ *routing.Router
	_ *laravel.Options
)
`

// The validation preamble declares what the validation page's examples use:
// a form, whose Rules method an example declares, a model, and a pattern. The request
// is given to the function around an example.
const validationPreamble = `package %s

import (
	"context"
	"database/sql/driver"
	"net/netip"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StoreProduct struct {
	SKU string
}

type Tag struct {
	ID    int64
	Name  string
	Names string
}

// MustAgree is a rule of the validation page's own.
type MustAgree struct{}

func (MustAgree) Validate(context.Context, validation.Field) error { return nil }

func (*MustAgree) Implicit() bool { return true }

// KnownCode is one whose Bail validation doesn't find.
type KnownCode struct{}

func (KnownCode) Validate(context.Context, validation.Field) error { return nil }

func (*KnownCode) Bail() bool { return true }

var (
	pattern string
	_       context.Context
	_       driver.Value
	_       date.Date
	_       time.Time
	_       netip.Addr
	_       model.Model
	_       validation.Rules
	_       rule.Check
	_       *web.Request
)
`

// The web preamble declares what the web page's examples use. The request is
// given to the function around an example.
const webPreamble = `package %s

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/process"
	"go.laravel.com/slack"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

var (
	_ context.Context
	_ pagination.Page
	_ = fmt.Sprintf
	_ = http.StatusGone
	_ validation.Rules
	_ rule.Check
	_ auth.Denial
	_ io.Reader
	_ netip.Addr
	_ head.Head
	_ inertia.Props
	_ *web.Request
	_ *db.Query
	_ model.UpdatingHook
	_ = strings.HasPrefix
	_ = strconv.Atoi
	_ *db.Query
	_ *process.Result
	_ = storage.From

	support mail.Address
	sales   Office
)

type User struct {
	ID   int64
	Name string
}

type TeamSize struct {
	TeamID int64
}

type Operator struct{ ID int64 }

func (Operator) AuthIdentifier() string    { return "" }
func (Operator) AuthPassword() string      { return "" }
func (Operator) AuthRememberToken() string { return "" }

type ListUsers struct {
	Sort string
}

func (f *ListUsers) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Sort, rule.In("id", "name")))
}

type Office struct{ ID int64 }

func (Office) SlackRoute() slack.Route { return slack.Route{Channel: "C0123ABCDEF"} }

type alert struct{ message slack.Message }

func (a alert) Messages(context.Context, Office) (notification.Messages, error) {
	return notification.Messages{Channels: []any{a.message}}, nil
}

func save(*web.Request) error { return nil }
`

// The database preamble declares what the database page's examples use.
const databasePreamble = `package %s

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	. "example.com/app/model/models"
)

var (
	_          laravel.Options
	ctx        context.Context
	id         int64
	ids        []int64
	posts      *db.Query
	op, column string
	name       string
	user       User
	users      []User
	comments   []Comment
	floats     []float64
	offset     int
	values     db.Values
	narrow     func(*db.Query) *db.Query
	table      *schema.Blueprint
	statuses   []string
	score      Score
	args       []any
	shared     []db.Migration
	key        any
	r          *web.Request
	conn       *db.DB
	_          *model.Builder[User]
	_          = []any{ctx, id, ids, posts, op, column, name, user, users, comments, floats, offset, values, narrow, table, statuses, score, args, shared, r, conn, time.Second, sql.ErrNoRows, errors.Is}
)

func createPostsTable(context.Context) error { return nil }

func createTagsTable(context.Context) error { return nil }

func seedUsers(context.Context) error { return nil }

func seedTeams(context.Context) error { return nil }

func register(r *web.Request, user *User) error { return model.Create(r, user) }

func retitle(ctx context.Context, post Post) error {
	return model.Update(ctx, &post, db.Values{"title": "none"})
}
`

// The routes preamble declares what the routes page's examples use, but for
// the router, which the function around an example is given.
const routesPreamble = `package %s

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/lang"
	"go.laravel.com/log"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

type Order struct{ ID int64 }

type Post struct {
	ID   int64
	Slug string
}

func answer(any, error) *web.Response { return nil }

type SignedUp struct{ Name string }

type Sync struct{}

func noIndex(r *web.Request, next web.Next) *web.Response { return next(r) }

func published(q *db.Query) *db.Query { return q.Where("status", "=", "published") }

var (
	_ model.Request
	_ = lang.Get

	search ai.Tool
	ids    []string
	_ = queue.Release
	_ time.Duration

	ctx      context.Context
	id       int64
	post     struct{ ID int64 }
	comment  struct{ ID int64 }
	params   []any
	key      any
	path     string
	team     string
	debug    bool
	admin    func(*routing.Router)
	show     web.Handler
	metrics  http.Handler
	throttle middleware.Throttle
	r        *web.Request
	_        routing.Resource
	_        auth.Authenticate
	_        = view.Share
	_        = urls.Route
	_        = broadcast.ToOthers
	_        db.Values
	_        = event.Muted
	_        = log.With
	_        laravel.Routes
	_        config.Config
)
`

// The queues preamble declares what the queues page's examples use. The request
// and the schedule are given to the function around an example.
const queuesPreamble = `package %s

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"
)

type (
	Post struct {
		ID           int64
		CommentCount int
		Builds       int64
	}
	Comment struct {
		ID     int64
		PostID int64
	}
	Build struct {
		ID   int64
		Live bool
	}
)

func rebuildAll(context.Context) error { return nil }

func deliver(context.Context, string) error { return nil }

var (
	_ = mail.Send
	_ = deliver
	_ = auth.ID
	_ = rebuildAll
	_ = slog.Info
	_ db.Values
	_ = []any{Post{}, Comment{}, Build{}}
	_ model.CreatingHook
	_ context.Context
	_ = fmt.Sprintf
	_ = strconv.FormatInt
	_ sync.Mutex
	_ time.Duration
	_ laravel.Options
	_ queue.Options
	_ schedule.Config
	_ *web.Request
	_ workflow.Options
)
`

// The JSON preamble declares what the JSON page's examples use. The request is given
// to the function around an example.
const jsonPreamble = `package %s

import (
	"context"
	"strconv"
	"sync"
	"time"

	"go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclient"
	"go.laravel.com/log"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/queue"
	"go.laravel.com/slack"
	"go.laravel.com/web"
	"go.laravel.com/workflow"
)

type Import struct{}

func (Import) Handle(ctx context.Context) error { return nil }

type Account struct {
	ID       int64
	Password string ` + "`json:\"-\"`" + `
}

var _ = cache.Forget

func sendAfter(context.Context, time.Duration) error { return nil }

func deliver(context.Context, string) error { return nil }

func exported(path string) {}

type Customer struct{ Email string }

func (c Customer) MailAddress() mail.Address { return mail.Addr(c.Email) }

type Notice struct{ Message mail.Message }

func (n Notice) Messages(context.Context, Customer) (notification.Messages, error) {
	return notification.Messages{Mail: n.Message}, nil
}

type Onboard struct{}

func (Onboard) Handle(*workflow.Run) error { return nil }

var (
	_    = sendAfter
	_    broadcast.Channel
	_    = crypt.Encrypt
	_    db.Values
	_    feature.Global
	_    = httpclient.JSON
	_    = log.With
	_    slack.Button
	_    = deliver
	_    model.CreatingHook
	_    = exported
	_    context.Context
	_    sync.Mutex
	_    time.Duration
	_    = strconv.Itoa
	_    laravel.Options
	_    queue.Options
	_    *web.Request
	_    workflow.Options
)
`

// The app preamble declares what the app page's examples use. The request, a
// context, and the console are given to the function around an example.
const appPreamble = `package %s

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclient"
	"go.laravel.com/log"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/tracing"
	"go.laravel.com/web"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
)

type Order struct {
	ID   int64
	Path string
}

type Base struct{}

func (Base) Name() string                                { return "drafts:prune" }
func (Base) Description() string                         { return "Delete old drafts" }
func (Base) Run(context.Context, *console.Console) error { return nil }

func push(context.Context, string) error { return nil }

func countOrdersOf(context.Context, string) (int, error) { return 0, nil }

var _ = ai.Prompt

type Owner struct{ ID int64 }

func (Owner) AuthIdentifier() string    { return "" }
func (Owner) AuthPassword() string      { return "" }
func (Owner) AuthRememberToken() string { return "" }

var _ = auth.ID

var _ = regexp.MustCompile

func configure(*laravel.Middleware) {}

var (
	order Order
	url   string
	id    string
	_     context.Context
	_     time.Duration
	_     laravel.Options
	_     *cache.Cache
	_     *config.Config
	_     *console.Console
	_     *db.DB
	_     *httpclient.Client
	_     model.Model
	_     *routing.Router
	_     *web.Request
	_     *flag.FlagSet
	_     = strconv.Itoa
	_     = fmt.Sprint
	_     io.Writer
	_     os.Signal
	_     = strings.Join
	_     = slog.Int
	_     middleware.TrimStrings
	_     = log.With
	_     tracing.Span
	_     = semconv.UserIDKey
	_     feature.Global
)
`

// The application context preamble declares what that page's examples use. The
// test is given to the function around an example.
const appContextPreamble = `package %s

import (
	"context"
	"html/template"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// An Install is a command.
type Install struct{}

func (Install) Signature() string { return "install" }

type SendMail struct{}

func (SendMail) Handle(context.Context) error { return nil }

type User struct {
	ID    int64
	Posts []Post ` + "`model:\"has_many\"`" + `
}

type Post struct {
	ID     int64
	UserID int64
	User   *User ` + "`model:\"belongs_to\"`" + `
}

func count(context.Context) (int, error) { return 0, nil }

func (User) AuthIdentifier() string    { return "1" }
func (User) AuthPassword() string      { return "" }
func (User) AuthRememberToken() string { return "" }

var (
	app      *laravel.App
	client   *laraveltest.Client
	options  laravel.Options
	conn     *db.DB
	form     struct{ Name string }
	transfer func(context.Context) error
	r        *web.Request
	customer mail.Address
	shipped  mail.Mailable
	post     *Post
	values   db.Values
	_        testing.TB

	CountUsers = laravel.Once(count)
	_        time.Duration
	_        cache.Cache
	_        console.Console
	_        config.Config
	_        template.FuncMap
	_        date.Date
	_        = auth.WithUser[User]
	_        = model.Query[User]
	_        = queue.From
	_        = schema.HasTable
	_        = validation.Validate[struct{ Name string }]
)
`

// The events preamble declares what the events page's examples use.
const eventsPreamble = `package %s

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/slack"
	"go.laravel.com/sms"
	"go.laravel.com/web"
)

type User struct {
	ID    int64
	Email string
	Phone string
}

type Order struct {
	ID   int64
	Slug string
}

// An Account is who logs in.
type Account struct{ ID int64 }

func (Account) AuthIdentifier() string    { return "" }
func (Account) AuthPassword() string      { return "" }
func (Account) AuthRememberToken() string { return "" }

func authorize(*web.Request) (bool, error) { return false, nil }
func mayView(*web.Request) (bool, error)   { return false, nil }
func isStaff(*web.Request) (bool, error)   { return false, nil }

type Approve struct{ InvoiceID int64 }

type Refund struct{ InvoiceID int64 }

func (Approve) Handle(context.Context, *slack.Interaction) error { return nil }
func (Refund) Handle(context.Context, *slack.Interaction) error  { return nil }

func listedActions() []slack.Action { return nil }

var (
	customer mail.Address
	shipped  mail.Message
	paid     notification.Notification[mail.Address]
	_        = listedActions

	_ context.Context
	_ time.Time
	_ laravel.Listener
	_ broadcast.Channel
	_ event.Listener
	_ mail.Message
	_ model.Change
	_ notification.Messages
	_ queue.Options
	_ routing.Channels
	_ slack.Message
	_ sms.Text
	_ auth.Authenticatable
	_ = authorize
	_ = mayView
	_ = isStaff
)
`

// The storage preamble declares what the storage page's examples use. The request
// is given to the function around an example.
const infraPreamble = `package %s

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"
	"go.laravel.com/queue"
	"go.laravel.com/redis"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Form struct{ Avatar *web.Upload }
type Profile struct{ Avatar string }

func freeName(context.Context, validation.Field) error { return nil }
func generate(context.Context) error { return nil }
type Bill struct{ Total numeric.Decimal }

var (
	_      = rule.Required
	_      = redis.From
	form   Form
	profile Profile
	client *laraveltest.Client
	due    date.Date
	image  []byte
	team   string
	name   string
	id     int64
	input  string
	url    string
	api    *httpclient.Client
	prices []numeric.Decimal
	_      = fmt.Sprintf
	_      = path.Join
	_      = slices.Contains[[]string]
	_      = strings.TrimPrefix
	_      numeric.Decimal
	_      = []any{due, time.Now}
	_      storage.File
	_      time.Duration
	_      cache.Cache
	_      db.Values
	_      = generate
	_      queue.Options
	_      = urls.Route
	_      *web.Request
	_      laravel.Options
)

var order, invoice Bill
`

// The search preamble declares what the search page's examples use. The request is
// given to the function around an example.
const searchPreamble = `package %s

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"example.com/app/search/models"
)

var (
	terms  string
	column string
	_      context.Context
	_      laravel.Options
	_      *db.Query
	_      model.Change
	_      = search.Query[models.Post]
	_      *web.Request
)
`

// A setting is the source around a page's examples. The preamble imports and
// declares what they use, on both sides of a diff. One that only some use has a
// use of its own there, such as _ = strconv.Itoa. A line of it that has a report
// ends in the onPurpose comment, or the new side of a diff can't pass. Standalone holds the source, in place of the preamble,
// for an example that contains its key. Fn opens the function that holds
// an example's statements, func _() { when it is empty.
type setting struct {
	preamble   string
	standalone map[string]string
	fn         string
}

// The ai preamble declares what the AI page's examples use.
const aiPreamble = `package %s

import (
	"context"

	"go.laravel.com/ai"
	"go.laravel.com/numeric"
)

type input struct{}

var (
	ctx     context.Context
	q, id   string
	key     string
	support ai.Definition[string]
	lookup  ai.Tool
	owner   ai.Owner
	_       = []any{ctx, q, id, key, support, lookup, owner, numeric.Parse}

	refundOrder func(context.Context, input) (string, error)
	isLarge     func(context.Context, input) (bool, error)
	prepare     ai.PrepareStepFn
)
`

// The localization preamble declares what the localization page's examples use.
const localizationPreamble = `package %s

import (
	"context"

	"go.laravel.com/lang"
)

var (
	ctx   context.Context
	name  string
	count int
	_     = []any{ctx, name, count, lang.Get}
)
`

// The sources of the pages about a whole application, and of those about values and outside
// services.
var (
	appPages   = setting{appPreamble, nil, "func _(r *web.Request, ctx context.Context, c *console.Console) {\n"}
	infraPages = setting{infraPreamble, map[string]string{"httpclient.": inProgram(infraPreamble, "_ = laravel.Options{Logger: nil}")}, "func _(r *web.Request) {\n"}
)

// settings has a setting for each page with examples.
//
// On the models page, an example that declares a method of Land needs its
// own Land, one that names Broken needs a model whose tags are wrong, and
// one of shops a model whose relationship reads a model with no ID.
//
// On the factories page, an example declares the model of racks, shelves,
// or shops, and the factory of it is declared here. A shop's relationship
// reads Nokey, a model with no ID. The models package has a Shelf, so the
// example of shelves doesn't import it.
var settings = map[string]setting{
	"models.md": {modelsPreamble, map[string]string{
		"validation.Sometimes": sometimesPreamble,
		// The writes that go wrong are of a Post whose fields JSON names. The delete is
		// one of a program.
		"func Store(":   fmt.Sprintf(writesPreamble, "%s"),
		"func Edit(":    fmt.Sprintf(writesPreamble, "%s"),
		"func Import(":  fmt.Sprintf(writesPreamble, "%s"),
		"func Destroy(": fmt.Sprintf(writesPreamble, "main // %s") + "\nfunc main() {}\n",
		// The method is declared on a Post of the example's own.
		"scope=Featured": "package %s\n\nimport \"go.laravel.com/model\"\n\nvar _ model.Model\n",
		"func (Land)": `package %s

import "go.laravel.com/model"

type Land struct{ ID int64 }

func tableFromConfig() string { return "lands" }

var _ = model.Query[Land]().Where("lands.whatever", "=", 1)
`,
		"func (a *Article) Updating": `package %s

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

func slug(s string) string { return strings.ToLower(s) }

var (
	_ context.Context
	_ db.Values
)
`,
		"[Account]": `package %s

import (
	"context"

	"go.laravel.com/crypt"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Link struct{ Token string }

func keyedHash(value string) string { return value }

type Account struct {
	ID        int64
	Token     crypt.Encrypted[string] ` + "`db:\"github_token\"`" + `
	TokenHash string
}

var (
	ctx   context.Context
	token string
	_     = model.Query[Account]
	_     = []any{ctx, token, keyedHash, rule.Required}
	_     validation.Rules
)
`,
		"shops": modelsPreamble + `
type Nokey struct{ Name string }

type Shop struct {
	ID      int64
	OwnerID int64
	Owner   *Nokey ` + "`model:\"belongs_to\"`" + `
}

var shops *factory.Factory[Shop]
`,
		"Broken": modelsPreamble + `
type Broken struct {
	ID    int64
	Posts []Post ` + "`model:\"hasmany\"`" + `
}
`,
	}, ""},
	"factories.md": {factoriesPreamble, map[string]string{
		"racks.": factoriesPreamble + "\nvar racks *factory.Factory[Rack]\n",
		"shelves.": `package %s

import "go.laravel.com/factory"

type Book struct {
	ID       int64
	AuthorID int64
}

var (
	books   *factory.Factory[Book]
	shelves *factory.Factory[Shelf]
)
`,
		"shops.": factoriesPreamble + "\ntype Nokey struct{ Name string }\n\nvar shops *factory.Factory[Shop]\n",
	}, ""},
	"auth.md": {authPreamble, map[string]string{
		// The reports on a program's guards and providers are in package main.
		"laravel.Run(": authProgramPreamble,
		// The report on a login with a provider that nothing registers is only in a program.
		`"GitLab"`: inProgram(authPreamble, ""),
		// The report names the package of the user type.
		"func (s *Subscriber)": inProgram(authPreamble, ""),
	}, "func _(r *web.Request, channel *routing.Channels) {\n"},
	"scheduling.md": {schedulingPreamble, nil, "func _(ctx context.Context, s *schedule.Schedule) {\n"},
	"routes.md": {routesPreamble, map[string]string{
		// The report on a signed link that nothing checks is only in a program.
		`SignedRoute(r, "leave"`: fmt.Sprintf(routesPreamble, "main // %s") + "\nfunc main() {}\n",
	}, "func _(route *routing.Router) {\n"},
	"validation.md":      {validationPreamble, nil, "func _(ctx context.Context, r *web.Request) {\n"},
	"database.md":        {databasePreamble, nil, ""},
	"web.md":             {webPreamble, nil, "func _(ctx context.Context, r *web.Request) {\n"},
	"queues.md":          {queuesPreamble, nil, "func _(r *web.Request, s *schedule.Schedule) {\n"},
	"workflows.md":       {queuesPreamble, nil, "func _(r *web.Request, s *schedule.Schedule) {\n"},
	"json.md":            {jsonPreamble, nil, "func _(r *web.Request) {\n"},
	"app-context.md":     {appContextPreamble, nil, "func _(t *testing.T) {\n"},
	"search.md":          {searchPreamble, nil, "func _(r *web.Request) {\n"},
	"events.md":          {eventsPreamble, nil, "func _(r *web.Request) {\n"},
	"mail.md":            {eventsPreamble, nil, "func _(r *web.Request) {\n"},
	"ai.md":              {aiPreamble, nil, ""},
	"background-work.md": appPages,
	// A function without laravel.BuildServices is reported only in a program.
	"services.md":        {appPreamble, map[string]string{"func currency(": inProgram(appPreamble, "")}, appPages.fn},
	"config.md":          appPages,
	"logging.md":         appPages,
	"console.md":         appPages,
	"numbers.md":         infraPages,
	"dates.md":           infraPages,
	"storage.md":         infraPages,
	"cache.md":           infraPages,
	"http-client.md":     infraPages,
	"dropped-results.md": {routesPreamble, nil, "func _(route *routing.Router) {\n"},
	"middleware.md": {routesPreamble, map[string]string{
		// The report on a global middleware is only in a program, and so are those on the
		// middleware of an application.
		"Without(middleware.TrimStrings": inProgram(routesPreamble, ""),
		"func bootstrap(":                inProgram(appPreamble, ""),
	}, "func _(route *routing.Router) {\n"},
	"localization.md": {localizationPreamble, nil, ""},
}

// inProgram gives the preamble as that of package main, whose main function has the code: some
// analyzers report only there.
func inProgram(preamble, code string) string {
	return strings.Replace(preamble, "package %s", "package main // %s", 1) + "\nfunc main() { " + code + " }\n"
}

// split cuts an example into the declarations it opens with and the
// statements after them. A statement starts on the first line that isn't
// blank, indented, a comment, or a line that opens or closes a
// declaration.
func split(code string) (decls, stmts string) {
	lines := strings.SplitAfter(code, "\n")
	for i, line := range lines {
		switch {
		case strings.TrimSpace(line) == "",
			strings.HasPrefix(line, "\t"),
			strings.HasPrefix(line, "//"),
			strings.HasPrefix(line, "type "),
			strings.HasPrefix(line, "func "),
			strings.HasPrefix(line, "var All = "),
			strings.HasPrefix(line, "var Scoring = "),
			strings.HasPrefix(line, "var vat = "),
			strings.HasPrefix(line, "var orderCount = "),
			strings.HasPrefix(line, "var search = "),
			strings.HasPrefix(line, ") "), // the results of a function whose parameters have lines of their own
			strings.HasPrefix(line, "}"):
			continue
		}

		return strings.Join(lines[:i], ""), strings.Join(lines[i:], "")
	}

	return code, ""
}

var middlewareRE = regexp.MustCompile(`(?m)^func (\w+)\(r \*web\.Request, next `)

// write puts the example in a package of its own, and returns the lines
// the example spans. Its declarations go at the top level, and its
// statements in a function.
func write(t *testing.T, dir string, i int, e example) (string, int, int) {
	t.Helper()
	pkg := fmt.Sprintf("example%d", i)
	s := settings[e.page]
	src := s.preamble
	var keys []string
	for key, alt := range s.standalone {
		if strings.Contains(e.code, key) {
			src = alt
			keys = append(keys, key)
		}
	}
	if len(keys) > 1 {
		t.Fatalf("%sholds the keys %q, so its source is ambiguous", e, keys)
	}
	src = fmt.Sprintf(src, pkg) + "\n"
	// The pages split long tags across lines, as Go can't.
	code := strings.ReplaceAll(e.code, "` +\n\t\t`", "")
	start := strings.Count(src, "\n") + 1
	decls, stmts := split(code)
	src += decls
	if stmts != "" {
		fn := s.fn
		if fn == "" {
			fn = "func _() {\n"
		}
		src += fn + stmts + "}\n"
	}
	end := strings.Count(src, "\n")
	// A function that takes next is a middleware, so the framework must take it as one.
	for _, m := range middlewareRE.FindAllStringSubmatch(decls, -1) {
		src += "var _ web.MiddlewareFunc = " + m[1] + "\n"
	}
	path := filepath.Join(dir, pkg, pkg+".go")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	return path, start, end
}

// A report is what an analyzer says, and where.
type report struct {
	pos               token.Position
	message, analyzer string
}

// analyze runs the analyzers on the packages. An analyzer that fails is an
// error, since it would look silent.
func analyze(list []*analysis.Analyzer, pkgs []*packages.Package) ([]report, error) {
	graph, err := checker.Analyze(list, pkgs, nil)
	if err != nil {
		return nil, err
	}
	var reports []report
	for act := range graph.All() {
		if act.Err != nil {
			return nil, fmt.Errorf("%s fails on %s: %w", act.Analyzer.Name, act.Package.ID, act.Err)
		}
		if !act.IsRoot {
			continue
		}
		for _, d := range act.Diagnostics {
			reports = append(reports, report{act.Package.Fset.Position(d.Pos), d.Message, act.Analyzer.Name})
		}
	}

	return reports, nil
}

func TestAnalyzeGivesTheErrorOfAnAnalyzer(t *testing.T) {
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax}, "errors")
	if err != nil {
		t.Fatal(err)
	}
	failing := &analysis.Analyzer{
		Name: "failing",
		Doc:  "fail",
		Run:  func(*analysis.Pass) (any, error) { return nil, errors.New("no luck") },
	}
	if _, err := analyze([]*analysis.Analyzer{failing}, pkgs); err == nil || !strings.Contains(err.Error(), "failing fails on errors: no luck") {
		t.Errorf("the error is %v, not the analyzer's", err)
	}
}

// onPurpose ends a line of a preamble whose report the page is about.
const onPurpose = "// reported on purpose"

// counts reports whether a report on a line of an example's file is the
// example's. On a new side, one in the preamble is too, since the fix may have
// led to it.
func counts(side, line string, inExample bool) bool {
	return inExample || side == newSide && !strings.HasSuffix(line, onPurpose)
}

// dropsResults says whether an example's report is only of the result that it drops.
// Most examples show one call, and leave out what the program does with its result, so
// droppedresult counts on the page about it alone.
func dropsResults(page, analyzer string) bool {
	return analyzer == "droppedresult" && page != "dropped-results.md"
}

func TestCounts(t *testing.T) {
	for _, tt := range []struct {
		name, side, line string
		inExample, want  bool
	}{
		{"in Go code", "", "f()", true, true},
		{"in the preamble of Go code", "", "var x = f()", false, false},
		{"in an old side", oldSide, "f()", true, true},
		{"in the preamble of an old side", oldSide, "var x = f()", false, false},
		{"in a new side", newSide, "f()", true, true},
		{"in the preamble of a new side", newSide, "var x = f()", false, true},
		{"on purpose in the preamble of a new side", newSide, "var x = f() " + onPurpose, false, false},
		{"on purpose in a new side", newSide, "f() " + onPurpose, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := counts(tt.side, tt.line, tt.inExample); got != tt.want {
				t.Errorf("the report counts: %t, not %t", got, tt.want)
			}
		})
	}
}

// lineOf is a line of a file, counted from 1.
func lineOf(t *testing.T, path string, line int) string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return strings.Split(string(src), "\n")[line-1]
}

// makeFolder makes a folder in testdata for the test, and returns both. The go command
// leaves it out of ./..., since its name starts with _, so a test of another package that
// loads ./... there at the same time doesn't find it half made or half removed. Each
// package in it has to be named.
func makeFolder(t *testing.T, name string) (testdata, dir string) {
	t.Helper()
	testdata, err := filepath.Abs("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	dir, err = os.MkdirTemp(testdata, "_"+name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})

	return testdata, dir
}

func TestOtherTestsDoNotListAFolderOfThisOne(t *testing.T) {
	testdata, dir := makeFolder(t, "readme")
	if err := os.WriteFile(filepath.Join(dir, "made.go"), []byte("package unlisted\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for pattern, want := range map[string]bool{"./...": false, "./" + filepath.Base(dir): true} {
		pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName, Dir: testdata}, pattern)
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.ContainsFunc(pkgs, func(p *packages.Package) bool { return p.Name == "unlisted" }); got != want {
			t.Errorf("%s lists the folder: %t, not %t", pattern, got, want)
		}
	}
}

func TestDocsExamplesReportWhatTheDocsSay(t *testing.T) {
	es := examples(t)
	if len(es) < 43 {
		t.Fatalf("found only %d examples in the README and the docs pages", len(es))
	}
	testdata, dir := makeFolder(t, "readme")
	// The localization analyzer reads the lang folder above the examples.
	if err := os.MkdirAll(filepath.Join(dir, "lang"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lang", "es.json"), []byte(`{"Sign in": "Entrar"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	type span struct {
		path       string
		start, end int
	}
	spans := make([]span, len(es))
	patterns := make([]string, len(es))
	for i, e := range es {
		path, start, end := write(t, dir, i, e)
		spans[i] = span{path, start, end}
		patterns[i] = "./" + filepath.Base(dir) + "/" + filepath.Base(filepath.Dir(path))
	}
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Dir: testdata, Tests: false}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		t.Fatal(err)
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		where := pkg.ID + " "
		for i, s := range spans {
			if slices.Contains(pkg.GoFiles, s.path) {
				where = es[i].String()
			}
		}
		for _, err := range pkg.Errors {
			t.Errorf("%sdoesn't build: %v", where, err)
		}
	})
	if t.Failed() {
		t.FailNow()
	}
	if len(pkgs) != len(es) {
		t.Fatalf("%d examples have %d packages", len(es), len(pkgs))
	}
	// No example imports another. All at once take 10 GB of memory, and a runner of CI
	// has 16.
	var reports []report
	for some := range slices.Chunk(pkgs, 150) {
		found, err := analyze(analyzers.All, some)
		if err != nil {
			t.Fatal(err)
		}
		reports = append(reports, found...)
	}
	got := make([][]string, len(es))
	for _, r := range reports {
		for i, s := range spans {
			if r.pos.Filename == s.path && !dropsResults(es[i].page, r.analyzer) && counts(es[i].side, lineOf(t, s.path, r.pos.Line), r.pos.Line >= s.start && r.pos.Line <= s.end) {
				// The pages name the example's package requests.
				example := fmt.Sprintf("example%d.", i)
				got[i] = append(got[i], strings.NewReplacer(" an "+example, " a requests.", example, "requests.").Replace(r.message))
			}
		}
	}
	for i, e := range es {
		var want []string
		if e.report != "" {
			want = []string{e.report}
		}
		slices.Sort(got[i])
		if !slices.Equal(got[i], want) {
			t.Errorf("%sreports %q, but it must report %q", e, got[i], want)
		}
	}
	if t.Failed() {
		return
	}
	// The examples are many and small, and share their preambles, so each has
	// one or two of the changes.
	t.Run("OddCode", func(t *testing.T) { oddcode.Check(t, analyzers.All, pkgs, 40, 800) })
}

var (
	requirePattern = regexp.MustCompile(`(?m)^\s*(?:require\s+)?go\.laravel\.com (v\S+)`)
	// A page names the framework's version as `go.laravel.com` `v...`, or
	// as the framework's repository at `v...`.
	mentionPattern = regexp.MustCompile("(?:`go\\.laravel\\.com` `|framework's own repository at `)(v[^`]+)`")
)

// TestDocsNameTheFrameworkVersionTheModulesRequire holds each page to the version, or the
// commit, that the modules require.
func TestDocsNameTheFrameworkVersionTheModulesRequire(t *testing.T) {
	var want string
	for _, path := range []string{"../../go.mod", "../../testdata/go.mod"} {
		mod, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := requirePattern.FindSubmatch(mod)
		if m == nil {
			t.Fatalf("%s doesn't require go.laravel.com", path)
		}
		if want == "" {
			want = string(m[1])
		} else if string(m[1]) != want {
			t.Errorf("%s requires go.laravel.com %s, but go.mod requires %s", path, m[1], want)
		}
	}
	readme := false
	for _, path := range pages(t) {
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		mentions := mentionPattern.FindAllSubmatch(text, -1)
		if path == "../../README.md" {
			readme = len(mentions) > 0
		}
		for _, m := range mentions {
			if string(m[1]) != want {
				t.Errorf("%s names go.laravel.com %s, but the modules require %s", filepath.Base(path), m[1], want)
			}
		}
	}
	if !readme {
		t.Fatal("the README doesn't name the framework's version")
	}
}

var (
	overviewPattern = regexp.MustCompile("(?s)## Overview.*?```go\n(.*?)```\\s*```console\n\\$ laravelgolint \\./\\.\\.\\.\n(.*?)```")
	outputPattern   = regexp.MustCompile(`^app/app\.go:(\d+:\d+): (.*)$`)
)

// TestREADMEOverviewIsTheOutput runs the analyzers on the Overview's
// program, which the README shows as app/app.go, and wants each line of
// the output it shows, at its line and column.
func TestREADMEOverviewIsTheOutput(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	m := overviewPattern.FindSubmatch(readme)
	if m == nil {
		t.Fatal("the README's Overview has no program and output")
	}
	var want []string
	for _, line := range strings.Split(strings.TrimSpace(string(m[2])), "\n") {
		o := outputPattern.FindStringSubmatch(line)
		if o == nil {
			t.Fatalf("the Overview's output has a line that isn't a report on app/app.go: %s", line)
		}
		want = append(want, o[1]+": "+o[2])
	}
	testdata, dir := makeFolder(t, "overview")
	if err := os.MkdirAll(filepath.Join(dir, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app", "app.go"), m[1], 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: testdata}, "./"+filepath.Base(dir)+"/app")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("the Overview's program doesn't build")
	}
	reports, err := analyze(analyzers.All, pkgs)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range reports {
		got = append(got, fmt.Sprintf("%d:%d: %s", r.pos.Line, r.pos.Column, r.message))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the analyzers report\n%s\non the Overview's program, but the README shows\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
