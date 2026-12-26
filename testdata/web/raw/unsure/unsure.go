// Package unsure is the cases that have no report since the text may be safe, or be meant.
// Some of them are holes.
package unsure

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"net/http"
	"net/url"
	"os"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/process"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"example.com/app/web/raw/forms"
)

func sorted(ctx context.Context, sort string) *web.Response {
	users, err := db.Table("users").OrderByRaw(sort).Get[struct{ ID int64 }](ctx)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func order(sort string) *db.Query { return db.Table("users").OrderByRaw(sort) }

// Index checks the request for list.
func Index(r *web.Request) *web.Response {
	if r.FormValue("sort") != "id" {
		return web.NoContent()
	}

	return list(r)
}

func list(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

// find isn't a handler, so its caller has the request.
func find(r *web.Request) *db.Query { return db.Table("users").OrderByRaw(r.FormValue("sort")) }

func Path(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").WhereRaw("id = " + r.PathValue("user")))
}

func Cookie(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").WhereRaw("id = " + r.CookieValue("user")))
}

// Tenant is what a proxy sets.
func Tenant(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").WhereRaw("id = " + r.Header.Get("X-Tenant")))
}

func HeaderOfPage(r *web.Request) *web.Response {
	return web.HTML("<p>" + r.Header.Get("User-Agent") + "</p>")
}

// Checked gives the request to a function that may refuse it.
func Checked(r *web.Request) *web.Response {
	if !allowed(r) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func allowed(r *web.Request) bool { return r.FormValue("sort") == "id" }

func CheckedInner(r *web.Request) *web.Response {
	if !allowedInner(r.Request) || !allowedQuery(r.URL.Query()) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func allowedInner(r *http.Request) bool { return r.FormValue("sort") == "id" }

func allowedQuery(q url.Values) bool { return q.Get("sort") == "id" }

func CheckedURL(r *web.Request) *web.Response {
	if u := r.URL; u.Query().Get("sort") != "id" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func CheckedQuery(r *web.Request) *web.Response {
	q := r.URL.Query()
	if q["sort"][0] != "id" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(q.Get("sort")))
}

func CheckedByContext(r *web.Request) *web.Response {
	if !allowedIn(r, "sort") || !allowedAny(r) || !allowedAll("sort", r) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func allowedIn(context.Context, string) bool { return true }

func allowedAny(any) bool { return true }

func allowedAll(string, ...any) bool { return true }

func CheckedByValue(r *web.Request) *web.Response {
	check := func(r *web.Request) bool { return r.FormValue("sort") == "id" }
	if !check(r) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func Changed(r *web.Request) *web.Response {
	r.Transform(func(string, any) any { return "id" })

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func ChangedURL(r *web.Request) *web.Response {
	r.URL.Path = "/"
	r.URL.RawQuery = "sort=id"

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func ChangedPath(r *web.Request) *web.Response {
	r.URL.Path = "/"

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func ChangedForm(r *web.Request) *web.Response {
	r.Form.Set("sort", "id")

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func ChangedHeader(r *web.Request) *web.Response {
	r.Header.Set("User-Agent", "")

	return web.JSON(db.Table("users").OrderByRaw(r.Header.Get("User-Agent")))
}

func Another(r *web.Request) *web.Response {
	r = web.NewRequest(&http.Request{})

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func AnotherName(r *web.Request) *web.Response {
	other := r

	return web.JSON(db.Table("users").OrderByRaw(other.FormValue("sort")))
}

// Keyed reads an input whose name isn't known.
func Keyed(r *web.Request) *web.Response {
	for _, key := range []string{"sort"} {
		if r.FormValue(key) != "id" {
			return web.NoContent()
		}
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func Cleaned(r *web.Request) *web.Response {
	form, err := r.Query[forms.Cleaned]()
	if err != nil {
		return web.Fail(err)
	}

	return sorted(r, form.Column()+db.Raw(form.Name).SQL)
}

func Decoded(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Decoded]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(form.Name))
}

func Typed(r *web.Request) *web.Response {
	form, err := r.Query[forms.Typed]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(string(form.Name)))
}

func CheckedForm(r *web.Request) *web.Response {
	form, err := r.Query[forms.Search]()
	if err != nil || !valid(form) {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func valid(form forms.Search) bool { return form.Sort == "id" }

func ChangedField(r *web.Request) *web.Response {
	form, err := r.Query[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	form.Sort = "id"

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func ChangedFields(r *web.Request) *web.Response {
	form, err := r.Query[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	form.Sort, form.Name = order2(form.Sort)

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func order2(string) (string, string) { return "id", "" }

func ReadTwice(r *web.Request) *web.Response {
	var form forms.Search
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func Replaced(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	form = forms.Search{Sort: "id"}

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func Pointer(r *web.Request) *web.Response {
	form := new(forms.Search)
	if err := r.BindInto(form); err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func Unread(r *web.Request) *web.Response {
	var form forms.Search

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

// RuledHere has its rules in the call.
func RuledHere(r *web.Request) *web.Response {
	var form forms.Search
	if err := r.ValidateInto(&form, rules(&form)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func Pointed(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	clean(&sort)

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func clean(sort *string) { *sort = "id" }

func Ranged(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	for _, sort = range []string{"id"} {
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func Written(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	func() { sort = "id" }()

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func WrittenInside(r *web.Request) *web.Response {
	var sort string
	func() { sort = r.FormValue("sort") }()

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func Assigned(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	sort, ok := strings.CutPrefix(sort, "-")
	if !ok {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func Several() func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		var sort, ok = strings.CutPrefix(r.FormValue("sort"), "-")
		if !ok {
			return web.NoContent()
		}

		return web.JSON(db.Table("users").OrderByRaw(sort))
	}
}

func Itself(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	sort = sort[1:]

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func Kept(r *web.Request) *web.Response {
	columns := map[string]string{"name": r.FormValue("sort")}
	kept := []string{r.FormValue("name")}
	sort := r.FormValue("sort")
	if len(columns)+len(kept) == 0 {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort + r.FormValue("name")))
}

func Asked(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	empty := sort == ""
	if empty || sort > "a" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func AskedNot(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if !(sort == "") {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func AskedElse(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if sort == "" {
		sort = "id"
	} else if r.Method == "GET" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

// AskedOther keeps a text of its own for some method.
func AskedOther(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if r.Method == "GET" {
		sort = "id"
	}
	name := r.FormValue("name")
	if name == "a" {
		name = "id"
	}
	if name != "" {
		name = "id"
	}

	return web.JSON(db.Table("users").OrderByRaw(sort + name))
}

// Stopped adds the text and answers.
func Stopped(r *web.Request) *web.Response {
	where := "1 = 1"
	if r.Method == "HEAD" {
		where += r.FormValue("name")

		return web.NoContent()
	}

	return web.JSON(db.Table("users").WhereRaw(where))
}

func StoppedCase(r *web.Request) *web.Response {
	where := "1 = 1"
	switch r.Method {
	case "HEAD":
		where += r.FormValue("name")
		os.Exit(1)
	}

	return web.JSON(db.Table("users").WhereRaw(where))
}

func StoppedSelect(r *web.Request) *web.Response {
	where := "1 = 1"
	select {
	case <-r.Done():
		where += r.FormValue("name")
		panic("done")
	default:
	}

	return web.JSON(db.Table("users").WhereRaw(where))
}

func Shown(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if !view.Exists(r, name) {
		return web.NoContent()
	}
	sort := r.FormValue("sort")
	var column string
	if _, err := fmt.Sscan(sort, &column); err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(name + sort))
}

func Written2(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").OrderByRaw(fmt.Sprintf("%q", r.FormValue("sort")) + fmt.Sprintf("%[1]s", r.FormValue("sort")) + fmt.Sprintf(r.FormValue("sort"))))
}

func Written3(r *web.Request) *web.Response {
	args := []any{r.FormValue("sort")}

	return web.JSON(db.Table("users").OrderByRaw(fmt.Sprintf("%s", args...) + fmt.Sprintf("%s%", r.FormValue("name"))))
}

// Handled is given to a function that may check the request first.
var Handled = guarded(func(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
})

func guarded(h web.Handler) web.Handler { return h }

var handled = func(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

// Console runs what an administrator writes.
func Console(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, form.Name); err != nil {
		return web.Fail(err)
	}
	if _, err := db.Select[int](r, "explain "+form.Name); err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").WhereRaw(form.SQL))
}

func Whole(r *web.Request) *web.Response {
	name := r.FormValue("name")
	if _, err := db.Exec(r, name); err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, "explain "+name); err != nil {
		return web.Fail(err)
	}
	if _, err := process.Shell(r, name+" --help"); err != nil {
		return web.Fail(err)
	}
	_, err := process.Shell(r, "cd /tmp && "+r.FormValue("command"))
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Preview shows the HTML that a person writes.
func Preview(r *web.Request) *web.Response {
	return web.HTML("<main>" + r.FormValue("name") + "</main>")
}

func Rendered(r *web.Request) *web.Response {
	form, err := r.Bind[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML("<main>" + form.HTML + "</main>")
}

func Response(r *web.Request) *web.Response {
	res := web.HTML(r.FormValue("name"))
	res.Header.Set("Content-Type", "text/plain")

	return res
}

// ResponseOfCall changes what a function inside it returns.
func ResponseOfCall(r *web.Request) *web.Response {
	res := func() *web.Response { return web.HTML(r.FormValue("name")) }()
	res.Header.Set("Content-Type", "text/plain")

	return res
}

func ResponseOfText(r *web.Request) *web.Response {
	if r.Method == "HEAD" {
		return web.HTML(r.FormValue("name")).WithHeader(r.Method, "")
	}

	return web.HTML(r.FormValue("name")).WithBody(web.Text(""))
}

func Mail(r *web.Request) *web.Response {
	message := mail.Message{HTML: r.FormValue("name")}
	message.View = "page"
	if err := mail.Send(r, message); err != nil {
		return web.Fail(err)
	}
	if err := mail.Send(r, mail.Message{View: "page", HTML: r.FormValue("name")}); err != nil {
		return web.Fail(err)
	}

	return web.Fail(mail.Send(r, mail.Message{Text: r.FormValue("name")}))
}

// Signed may be behind a signed URL, whose parameters are the application's own.
func Signed(r *web.Request) *web.Response {
	form, err := r.Query[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	if r.Method == "HEAD" {
		return web.File("exports/" + r.FormValue("name"))
	}

	return web.Download("exports/"+form.Name, "export.csv")
}

// Named has a folder in its path that has to exist.
func Named(r *web.Request) *web.Response {
	return web.File("/srv/report-" + r.PostFormValue("name"))
}

// WholePath is a file manager.
func WholePath(r *web.Request) *web.Response { return web.File(r.PostFormValue("name")) }

func Programs(r *web.Request) *web.Response {
	if _, err := process.Run(r, "env", "-c", "echo "+r.FormValue("name")); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func ProgramsOfShell(r *web.Request) *web.Response {
	if _, err := process.Run(r, "sh", "-x", "echo "+r.FormValue("name")); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Value(r *web.Request) *web.Response {
	run := process.Shell
	if _, err := run(r, "echo "+r.FormValue("name")); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Several2 are the results of one call.
func Several2(r *web.Request) *web.Response {
	_, err := db.Exec(both(r))

	return web.Fail(err)
}

func both(r *web.Request) (context.Context, string) { return r, "select 1" }

// Routes registers a handler that has more than the request.
func Routes(route *routing.Router) {
	route.Get("/", Index)
}

func rules(form *forms.Search) validation.FieldRules {
	return rule.Field(&form.Sort, rule.In("id"))
}

// Verified has the parameters that the application signed.
func Verified(r *web.Request) *web.Response {
	if !r.HasValidSignature() {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

// Values reads the text by methods that it holds.
func Values(r *web.Request) *web.Response {
	get := r.FormValue
	if get("sort") != "id" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func ValuesOfQuery(r *web.Request) *web.Response {
	get := r.URL.Query().Get
	if get("sort") != "id" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func ValuesOfTwo(r *web.Request) *web.Response {
	first, second := r.URL.Query(), r.URL.Query()
	if first.Has("sort") && second["sort"][0] != "id" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(first.Get("sort") + cmp.Or[string]()))
}

func ValueOfForm(r *web.Request) *web.Response {
	form, err := r.Query[struct {
		Name string    `json:"name"`
		Sort *string   `json:"sort"`
		Page [2]string `json:"page"`
	}]()
	if err != nil || form.Sort == nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(*form.Sort + form.Page[0]))
}

// Later has the text only the second time.
func Later(r *web.Request) *web.Response {
	sort := ""
	for range 2 {
		if _, err := db.Table("users").OrderByRaw(sort).Count(r); err != nil {
			return web.Fail(err)
		}
		sort += r.FormValue("sort")
	}

	return web.NoContent()
}

// Elsewhere adds the text in one clause, and uses it in another.
func Elsewhere(r *web.Request) *web.Response {
	where := "1 = 1"
	switch r.Method {
	case "POST":
		r.Report(nil)
		where += r.FormValue("name")
		<-r.Done()
	case "GET":
		return web.JSON(db.Table("users").WhereRaw(where))
	}
	other := "1 = 1"
	select {
	case <-r.Done():
		other += r.FormValue("name")
	default:
		return web.JSON(db.Table("users").WhereRaw(other))
	}

	return web.NoContent()
}

type holder struct {
	r    *web.Request
	sort string
}

// Others reads other requests, and other values.
func Others(r *web.Request) *web.Response {
	inner := new(http.Request)
	q := url.Values{}
	if r.Method == "HEAD" {
		q = inner.URL.Query()
	}

	return web.JSON(db.Table("users").OrderByRaw(holder{r: r}.r.FormValue("sort") + inner.FormValue("sort") + q.Get("sort") + url.Values{}.Get("sort") + inner.URL.Query().Get("sort") + query().Get("sort")))
}

func query() url.Values { return nil }

func Given(r *web.Request) *web.Response {
	if !allowedAll("sort", "id", r) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func GivenToAny(r *web.Request) *web.Response {
	if !allowedEach(r.Context(), r) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

func allowedEach(...any) bool { return true }

func Unnamed(r *web.Request) *web.Response {
	var form forms.Search
	target := &form
	if err := errors.Join(r.BindInto(target), r.BindInto(new(forms.Search))); err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func Spread(r *web.Request) *web.Response {
	var form forms.Search
	if _, err := r.Bind[forms.Search](); err != nil {
		return web.Fail(err)
	}
	if err := r.BindInto(target()); err != nil {
		return web.Fail(err)
	}

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func target() any { return new(forms.Search) }

func SpreadBag(r *web.Request) *web.Response {
	var form forms.Search
	if err := r.ValidateIntoBag(bag()); err != nil {
		return web.Fail(err)
	}
	r.Report(nil)

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

func bag() (string, any) { return "search", new(forms.Search) }

// Counted finds the text among the keys of a map.
func Counted(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if seen := (map[string]bool{sort: true}); !seen["id"] {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

// Held keeps the text in a field.
func Held(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	var h holder
	h.sort = sort
	if h.sort != "id" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

func HeldPair(r *web.Request) *web.Response {
	var sort, name = r.FormValue("sort"), "id"
	if name == sort {
		return web.JSON(db.Table("users").OrderByRaw(sort))
	}

	return web.NoContent()
}

func Unkeyed(r *web.Request) *web.Response {
	message := mail.Message{}
	message.HTML = r.FormValue("name")

	return web.JSON(message)
}

// FolderOfParts has a part before the text that may be a folder that doesn't exist.
func FolderOfParts(r *web.Request) *web.Response {
	return web.File(os.Getenv("EXPORTS") + "report-" + r.PostFormValue("name"))
}

// Enclosed writes the field in parentheses.
func Enclosed(r *web.Request) *web.Response {
	form, err := r.Query[forms.Search]()
	if err != nil {
		return web.Fail(err)
	}
	(form.Sort) = "id"

	return web.JSON(db.Table("users").OrderByRaw(form.Sort))
}

// Signature writes the text to a hash that it compares.
func Signature(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	h := hmac.New(sha256.New, []byte("key"))
	fmt.Fprint(h, sort)
	if !hmac.Equal(h.Sum(nil), []byte(r.Header.Get("X-Signature"))) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

// SignatureOfField writes the text to a hash that a struct holds.
func SignatureOfField(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	signer := struct{ Stdout hash.Hash }{hmac.New(sha256.New, []byte("key"))}
	fmt.Fprint(signer.Stdout, sort)
	if !hmac.Equal(signer.Stdout.Sum(nil), []byte(r.Header.Get("X-Signature"))) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

// Appended compares the bytes of the text.
func Appended(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if string(fmt.Append(nil, sort)) != "id" {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}

// OfRoute asks whether the text is the name of the route.
func OfRoute(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if !r.RouteIs(sort) {
		return web.NoContent()
	}

	return web.JSON(db.Table("users").OrderByRaw(sort))
}
