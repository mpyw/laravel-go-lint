package oracle_test

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"reflect"
	"regexp"
	"runtime"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/distinct"
	"example.com/app/validation/upload"
)

// What a rule does with a value.
const (
	ruleFails  = "fails"
	rulePasses = "passes"
)

var (
	// distinctMessage and uploadMessage are what the framework says of a field
	// that fails the rule, or the message that a case gives it.
	distinctMessage = regexp.MustCompile(`^(The .* field has a duplicate value\.|Wrong\.)$`)
	uploadMessage   = regexp.MustCompile(`^(The .* field must be (an image|a file|a file of type: png)\.|The .* field must have one of the following extensions: png\.|Wrong\.)$`)
)

// TestADistinctOutsideAnEachNeverFails runs each case of package distinct
// against the framework, with a value that is or holds a repeat. The reports are
// in our words, since the framework says nothing. A rule with a want must pass,
// and one without must fail. The rules of distinct.Nested are in the forms that
// the cases hold, and must pass.
//
// distinct.Unsure isn't here: the analyzer is silent on it.
func TestADistinctOutsideAnEachNeverFails(t *testing.T) {
	for group, cases := range map[string][]distinct.Case{
		"Written": distinct.Written, "Fields": distinct.Fields, "Elements": distinct.Elements, "Inputs": distinct.Inputs, "Nested": distinct.Nested,
	} {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				want := ruleFails
				if len(wantsAt(t, file, line)) > 0 || group == "Nested" {
					want = rulePasses
				}
				if got := outcome(distinctMessage, func() (validation.Errors, error) { return c(context.Background()) }); got != want {
					t.Errorf("the rule %s, but by its want it %s", got, want)
				}
			})
		}
	}
}

// TestAnUploadRuleFailsOnAList runs each case of package upload against the
// framework, which binds a request with images to its form. The reports are in
// our words, since the framework's don't tell why the rule fails. A rule with a
// want must fail, and one without must pass. The same request with texts must
// fail both, which shows that the rule of a case that passes read an upload.
//
// upload.Unsure isn't here: the analyzer is silent on it.
func TestAnUploadRuleFailsOnAList(t *testing.T) {
	// The framework removes an upload after the response, and there is none.
	t.Setenv("TMPDIR", t.TempDir())
	png := "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89"
	for group, cases := range map[string][]upload.Case{
		"Rules": upload.Rules, "Fields": upload.Fields, "Elements": upload.Elements, "Direct": upload.Direct,
	} {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				want := rulePasses
				if len(wantsAt(t, file, line)) > 0 {
					want = ruleFails
				}
				images, texts := uploading(t, "a.png", png), uploading(t, "a.txt", "a")
				if got := outcome(uploadMessage, func() (validation.Errors, error) { return c(images) }); got != want {
					t.Errorf("the rule %s, but by its want it %s", got, want)
				}
				if got := outcome(uploadMessage, func() (validation.Errors, error) { return c(texts) }); got != ruleFails {
					t.Errorf("the rule %s for uploads that are no images", got)
				}
			})
		}
	}
}

// startOf returns the place of a case, a function.
func startOf(c any) (string, int) {
	fn := runtime.FuncForPC(reflect.ValueOf(c).Pointer())

	return fn.FileLine(fn.Entry())
}

// outcome runs a case, and tells whether its rule passes, or fails with nothing
// but messages of the rule.
func outcome(message *regexp.Regexp, run func() (validation.Errors, error)) string {
	var errs validation.Errors
	var err error
	if panicked := panicOf(func() { errs, err = run() }); panicked != "" || err != nil {
		return fmt.Sprintf("panics with %q, or returns the error %v", panicked, err)
	}
	if len(errs) == 0 {
		return rulePasses
	}
	for _, e := range errs {
		for _, m := range e.Messages {
			if !message.MatchString(m) {
				return fmt.Sprintf("fails with %v", errs)
			}
		}
	}

	return ruleFails
}

// uploading returns a request that gives each field of package upload's forms
// uploads with the name and the content.
func uploading(t *testing.T, name, content string) *web.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, field := range []string{"photos[]", "photos[]", "docs[a]", "rooms[x][]", "rooms[x][]", "slots[1]", "avatar"} {
		part, err := form.CreateFormFile(field, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.WriteField("tags[]", "a"); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())

	return web.NewRequest(r)
}
