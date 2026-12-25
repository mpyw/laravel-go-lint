package unasked_test

import (
	"reflect"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
	"github.com/mpyw/laravel-go-lint/internal/web/unasked"
)

const (
	folder = "web/unrun/programs/"
	module = "example.com/app/"
	report = "Request.Bind at example.com/app/web/unrun/programs/drafts/drafts.go:9 never runs the Rules method of requests.StorePost, since it only reads the input: call Request.Validate, which reads the input and runs the method"
)

// source is a package with imports of the framework and of the other sources, and code.
func source(name, code string, imports ...string) string {
	text := "package " + name + "\n\nimport (\n"
	for _, path := range imports {
		if path[0] == '_' {
			path = `_ "` + module + folder + path[1:] + `"`
		}
		text += "\t" + path + "\n"
	}

	return text + ")\n\n" + code + "\n"
}

const (
	laravel    = `"go.laravel.com"`
	web        = `"go.laravel.com/web"`
	validation = `"go.laravel.com/validation"`
	requests   = `"` + module + folder + `requests"`
	leaked     = `"` + module + folder + `leaked"`
	program    = "func main() { _ = laravel.Options{Logger: nil} }"
)

// TestWholePrograms runs the analyzer as go vet does, on programs that read a form in one
// package, and that may validate it in another, some of them below others.
func TestWholePrograms(t *testing.T) {
	sources := map[string]string{
		"requests": source("requests", "type StorePost struct{ Title string }\n\nfunc (*StorePost) Rules() validation.Rules { return validation.Rules{} }", validation),
		"drafts": source("drafts", "func Store(r *web.Request) error {\n\t_, err := r.Bind[requests.StorePost]()\n\treturn err\n}",
			web, requests),
		"posts":   source("posts", "func Store(r *web.Request) error { _, err := r.Validate[requests.StorePost](); return err }", web, requests),
		"held":    source("held", "type One[T any] struct{ In T }\n\ntype Pair struct {\n\tID    One[int]\n\tPosts [1]map[string]One[requests.StorePost]\n}\n\nfunc Store(r *web.Request) error { _, err := r.Validate[Pair](); return err }", web, requests),
		"unnamed": source("unnamed", "func Store(r *web.Request) error {\n\t_, err := r.Validate[struct {\n\t\trequests.StorePost\n\t\tAt string\n\t}]()\n\treturn err\n}", web, requests),
		"parts": source("parts", `type Page struct{ requests.StorePost }

func Store(r *web.Request) error {
	form, err := r.Bind[Page]()
	if err == nil {
		_, err = validation.Validate(r, &form.StorePost)
	}
	return err
}`, web, validation, requests),
		"hand":   source("hand", "var Rules = (&requests.StorePost{}).Rules()", requests),
		"forms":  source("forms", "func Check(r *web.Request, form any) error { return r.ValidateInto(form) }", web),
		"routes": source("routes", "", "_drafts"),
		"boot":   source("boot", "var Options = laravel.Options{Logger: nil}", laravel),
		"above":  source("above", "", "_boot", "_posts"),
		// Exported names lead to types that aren't exported, so another package can validate
		// what they give.
		"leaked": source("leaked", `type (
	post   struct{ Title string }
	note   struct{ Title string }
	reply  struct{ Title string }
	Post   = post
	Thread struct{ Replies []reply }
)

func (*post) Rules() validation.Rules { return validation.Rules{} }
func (*note) Rules() validation.Rules { return validation.Rules{} }
func (*reply) Rules() validation.Rules { return validation.Rules{} }

// Posts gives a form by a method alone.
type Posts struct{}

type edit struct{ Title string }

func (*edit) Rules() validation.Rules { return validation.Rules{} }

func (Posts) Form() *edit { return nil }

func New(error) (*note, error) { return nil, nil }

func draft(r *web.Request) {
	r.Bind[post]()
	r.Bind[note]()
	r.Bind[reply]()
	r.Bind[edit]()
}

var _ = draft`, web, validation),
		"checks": source("checks", `func Check(r *web.Request) {
	form, _ := leaked.New(nil)
	validation.Validate(r, form)
	r.Validate[leaked.Post]()
	r.Validate[leaked.Thread]()
	validation.Validate(r, leaked.Posts{}.Form())
}`, web, validation, leaked),

		"lost":      source("main", program, laravel, "_routes"),
		"twice":     source("main", program, laravel, "_routes", "_drafts"),
		"booted":    source("main", "func main() {}", "_routes", "_boot"),
		"published": source("main", program, laravel, "_routes", "_posts"),
		"below":     source("main", "func main() {}", "_routes", "_above"),
		"holding":   source("main", program, laravel, "_routes", "_held"),
		"partly":    source("main", program, laravel, "_parts"),
		"byhand":    source("main", program, laravel, "_routes", "_hand"),
		"helped":    source("main", program, laravel, "_routes", "_forms"),
		"checked":   source("main", program, laravel, "_checks"),
		"tool":      source("main", "func main() { _ = laravel.Options{} }", laravel, "_routes"),
		"quiet":     source("main", program, laravel, "_posts"),
		"anonymous": source("main", program, laravel, "_routes", "_unnamed"),
	}
	run := func(module string) map[string][]string {
		in := map[string]string{}
		for name, source := range sources {
			in[folder+name] = source
		}

		return vetted.Messages(t, unasked.Analyzer, module, in)
	}
	want := map[string][]string{folder + "lost": {report}, folder + "twice": {report}, folder + "booted": {report}}
	if got := run("example.com/app"); !reflect.DeepEqual(got, want) {
		t.Errorf("the reports are %q, not %q", got, want)
	}
	// A call in another module isn't the user's.
	if got := run("example.com/other"); len(got) > 0 {
		t.Errorf("a call of another module has the reports %q", got)
	}
}

func TestFact(*testing.T) { new(unasked.Fact).AFact() }
