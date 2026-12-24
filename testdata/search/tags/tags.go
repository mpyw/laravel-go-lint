// Package tags holds the cases of the search tags of the models that an application
// lists. Each of those with a report stops the boot.
package tags

import (
	"encoding"
	"encoding/json"
	"time"
	"uuid"

	"go.laravel.com"

	"example.com/app/search/models"
)

// A Level is a string with a name of its own.
type Level string

// A Point marshals to text through its pointer.
type Point struct{ X, Y int }

// MarshalText writes a point.
func (*Point) MarshalText() ([]byte, error) { return []byte("0,0"), nil }

// A Path is a list that marshals to text.
type Path []string

// MarshalText writes a path.
func (Path) MarshalText() ([]byte, error) { return []byte("/"), nil }

// A Base is embedded by the models of the cases, and so are the others.
type (
	Base struct {
		ID    int64
		Title string `search:"txt"`
	}
	Titled struct {
		Title string `search:"text"`
	}
	Named struct {
		Title string `search:"text"`
	}
	Outer struct{ Titled }
	Wrong struct {
		Note string `search:"txt"`
	}
)

// Lists are the lists of an application.
var Lists = []func() laravel.Options{
	// An option that the framework doesn't know.
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"txt"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "text"\?\))$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"text,searchable"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "searchable", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:""`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"text,weight=0"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "weight=0", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"text,weight=high"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "weight=high", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"text,weight=99999999999999999999"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "weight=99999999999999999999", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"text,3"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "3", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable$`
	},
	// The first problem of a tag is its error.
	func() laravel.Options {
		type Post struct {
			ID   int64 `search:"text,filtrable,txt"`
			Body string
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.ID has the search tag option "filtrable", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "filterable"\?\))$`
	},
	// Two ways to match.
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"text,fulltext"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title's search tag has more than one of text, prefix, and fulltext: keep the one that says how the field matches`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"prefix,filterable,prefix"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title's search tag has more than one of text, prefix, and fulltext: keep the one that says how the field matches`
	},
	// The key.
	func() laravel.Options {
		type Post struct {
			ID    int64  `search:"text"`
			Title string `search:"text"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.ID is the model's key, which a search doesn't match as text: remove its text, prefix, or fulltext tag, and look a row up by its key in your handler when a query is an ID`
	},
	func() laravel.Options {
		type Post struct {
			ID    string `db:"code" search:"prefix"`
			Title string `search:"text"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.ID is the model's key, which a search doesn't match as text: remove its text, prefix, or fulltext tag, and look a row up by its key in your handler when a query is an ID`
	},
	// A weight without a match.
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"filterable,weight=2"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title's search tag has a weight but no text, prefix, or fulltext: a weight ranks text matches, such as search:"text,weight=3"`
	},
	// The type of a field that the terms match.
	func() laravel.Options {
		type Post struct {
			ID    int64
			Votes int64 `search:"text"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Votes is tagged to match text, but it's a int64: tag a string field`
	},
	func() laravel.Options {
		type Post struct {
			ID     int64
			Labels []string `search:"fulltext"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Labels is tagged to match text, but it's a \[\]string: tag a string field`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Place *Point `search:"prefix"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Place is tagged to match text, but it's a \*tags.Point: tag a string field`
	},
	// The type of any other field. A json.RawMessage is another name of a jsontext.Value.
	func() laravel.Options {
		type Post struct {
			ID     int64
			Title  string   `search:"text"`
			Labels []string `search:"filterable"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Labels is a \[\]string, which an index can't hold: tag a string, number, bool, or time.Time field(?<hint> \(remove the search tag of Labels\))$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string          `search:"text"`
			Extra json.RawMessage `search:"filterable"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Extra is a jsontext.Value, which an index can't hold: tag a string, number, bool, or time.Time field(?<hint> \(remove the search tag of Extra\))$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string     `search:"text"`
			Wave  complex128 `search:"filterable"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Wave is a complex128, which an index can't hold: tag a string, number, bool, or time.Time field(?<hint> \(remove the search tag of Wave\))$`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string   `search:"text"`
			Place *uintptr `search:"sortable"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Place is a \*uintptr, which an index can't hold: tag a string, number, bool, or time.Time field(?<hint> \(remove the search tag of Place\))$`
	},
	// No field that the terms match.
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"filterable"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`
	},
	// Two fields of one name at one depth hide each other.
	func() laravel.Options {
		type Post struct {
			ID int64
			Titled
			Named
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`
	},
	// A field hides the one of its name in an embedded struct, before or after it.
	func() laravel.Options {
		type Post struct {
			ID int64
			Titled
			Title string
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string
			Titled
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`
	},
	// The tag of an embedded struct's field.
	func() laravel.Options {
		type Post struct {
			Base
			Body string `search:"text"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "text"\?\))$`
	},
	func() laravel.Options {
		type Post struct {
			ID int64
			*Wrong
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Note has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "text"\?\))$`
	},
	// The boot gives the errors of every tag.
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"txt"`
			Votes int64  `search:"text"`
		}
		return laravel.Options{Searchable: []any{Post{}}} // want `tags.Post.Title has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "text"\?\))$` `tags.Post.Votes is tagged to match text, but it's a int64: tag a string field`
	},
	// A model of another package.
	func() laravel.Options {
		return laravel.Options{
			Searchable: []any{
				models.Post{},
				models.Draft{}, // want `models.Draft.Title has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "text"\?\))$`
			},
		}
	},

	// These are right.
	func() laravel.Options {
		type Post struct {
			ID     string   `search:"filterable,sortable"`
			Title  *string  `search:" text , weight=3 "`
			Level  Level    `search:"fulltext,weight=+2,filterable"`
			Public bool     `search:"filterable,filterable"`
			Score  *float32 `search:"sortable"`
			Votes  uint8    `search:"sortable"`
			Rank   rune     `search:"sortable"`
			At     time.Time
			Sent   **time.Time            `search:"sortable"`
			Token  uuid.UUID              `search:"filterable"`
			Place  Point                  `search:"filterable"`
			Path   Path                   `search:"filterable"`
			Mark   encoding.TextMarshaler `search:"sortable"`
			Labels []string
		}
		return laravel.Options{Searchable: []any{Post{}}}
	},
	func() laravel.Options {
		type Post struct {
			Base
			Title string `search:"text"`
		}
		return laravel.Options{Searchable: []any{Post{}}}
	},
	func() laravel.Options {
		type Post struct {
			ID int64
			Outer
			*Named
		}
		return laravel.Options{Searchable: []any{Post{}}}
	},
	func() laravel.Options {
		type Post struct {
			ID    int64
			Title string `search:"text"`
			Place Wrong  `db:",embed"`
		}
		return laravel.Options{Searchable: []any{Post{}}}
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{models.Post{}, models.Ticket{}, models.Article{}}}
	},
	func() laravel.Options { return laravel.Options{} },
}
