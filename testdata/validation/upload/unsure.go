package upload

import (
	"io"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	own "example.com/app/validation/own/rule"
	"example.com/app/validation/shared"
)

// looped points to itself, so the framework never gets out of it.
type looped *looped

// content is an upload itself, though it is a list of bytes.
type content []byte

func (content) Name() string { return "a.txt" }

func (content) Size() int64 { return 1 }

func (content) ContentType() string { return "text/plain" }

func (content) Extension() string { return "txt" }

func (content) Open() (io.ReadCloser, error) { return nil, io.EOF }

type rare struct {
	Photos  []*web.Upload
	Extra   any
	Items   []any
	Loop    looped
	Content content
	Title   string
	Boxes   []shared.Page[struct{ ID int }]
}

var (
	image = rule.Image
	mimes = rule.Mimes
)

// Unsure are calls that the analyzer leaves alone. In most of them the rule
// fails for every value. The oracle doesn't run them, and must not: one never
// returns.
func Unsure(f *rare) []validation.Rules {
	photos := &f.Photos

	return []validation.Rules{
		// The type isn't known to be a list, or may be an upload.
		validation.For(f, rule.Field(&f.Extra, rule.Image)),
		validation.For(f, rule.Field(&f.Items, rule.Each(rule.Image))),
		validation.For(f, rule.Field(&f.Loop, rule.Image)),
		validation.For(f, rule.Field(&f.Content, rule.File)),
		// It is one value, though no upload.
		validation.For(f, rule.Field(&f.Title, rule.Image)),
		// Its text isn't known.
		validation.For(f, rule.Field(&f.Boxes, rule.Image)),
		// The field isn't.
		validation.For(f, rule.Field(photos, rule.Image)),
		// The rule isn't written in the call.
		validation.For(f, rule.Field(&f.Photos, image)),
		validation.For(f, rule.Field(&f.Photos, mimes("png"))),
		// It isn't the framework's.
		validation.For(f, rule.Field(&f.Photos, own.Image)),
		// The framework never gets it.
		validation.For(f, rule.Field(&f.Photos, rule.When(false, rule.Image))),
		// It counts the uploads.
		validation.For(f, rule.Field(&f.Photos, rule.Max(2))),
	}
}
