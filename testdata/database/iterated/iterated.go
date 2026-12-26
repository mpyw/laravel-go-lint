// Package iterated holds loops over the iterators of queries, with and without the
// error that they give.
package iterated

import (
	"context"
	"iter"
	"reflect"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type post struct {
	ID       int64
	Title    string
	Comments []comment `model:"has_many"`
}

type comment struct {
	ID     int64
	PostID int64
}

type row struct{ Title string }

const dropped = 0

func posts() *model.Builder[post] { return model.Query[post]() }

func table() *db.Query { return db.Table("posts").OrderBy("id") }

// Cases drop the error of an iterator.
var Cases = []func(context.Context, func(string)) error{
	func(ctx context.Context, seen func(string)) error {
		for page := range posts().Chunk(ctx, 2) { // want `a failed query runs this loop one last time with a page that is empty or lacks its relationships, and then ends it as if it were done, since the loop drops the error of Chunk: write for page, err := range, and return err when it isn't nil`
			seen(describe(page))
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for page, _ := range posts().ChunkByID(ctx, 2) { // want `a failed query runs this loop one last time with a page that is empty or lacks its relationships, and then ends it as if it were done, since the loop drops the error of ChunkByID: write for page, err := range, and return err when it isn't nil`
			seen(describe(page))
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for page := range posts().ChunkByIDDesc(ctx, 2) { // want `a failed query runs this loop one last time with a page that is empty or lacks its relationships, and then ends it as if it were done, since the loop drops the error of ChunkByIDDesc: write for page, err := range, and return err when it isn't nil`
			seen(describe(page))
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for p := range posts().LazyByID(ctx, 2) { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of LazyByID: write for p, err := range, and return err when it isn't nil`
			seen(p.Title)
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for p := range posts().LazyByIDDesc(ctx, 2) { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of LazyByIDDesc: write for p, err := range, and return err when it isn't nil`
			seen(p.Title)
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for range posts().Cursor(ctx) { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of Cursor: write for _, err := range, and return err when it isn't nil`
			seen("one")
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for page := range table().Chunk[row](ctx, 2) { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of Chunk: write for page, err := range, and return err when it isn't nil`
			seen(title(page))
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for page := range table().ChunkByID[row](ctx, 2, "id") { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of ChunkByID: write for page, err := range, and return err when it isn't nil`
			seen(title(page))
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for r := range table().LazyByID[row](ctx, 2, "id") { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of LazyByID: write for r, err := range, and return err when it isn't nil`
			seen(r.Title)
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for r, _ := range table().Cursor[row](ctx) { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of Cursor: write for r, err := range, and return err when it isn't nil`
			seen(r.Title)
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for r := range db.Cursor[row](ctx, "select title from posts") { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of Cursor: write for r, err := range, and return err when it isn't nil`
			seen(r.Title)
		}

		return nil
	},
	// The loop can't declare the error, since it declares no variable.
	func(ctx context.Context, seen func(string)) error {
		var p post
		for p = range posts().LazyByID(ctx, 2) { // want `a failed query runs this loop one last time with an empty value, and then ends it as if it were done, since the loop drops the error of LazyByID: take the error as the second variable, and return it when it isn't nil`
			seen(p.Title)
		}

		return nil
	},
}

// Loaded give a page of real posts with the error of the query for their comments.
var Loaded = []func(context.Context, func(string)) error{
	func(ctx context.Context, seen func(string)) error {
		for page := range posts().With("comments").Chunk(ctx, 2) { // want `a failed query runs this loop one last time with a page that is empty or lacks its relationships, and then ends it as if it were done, since the loop drops the error of Chunk: write for page, err := range, and return err when it isn't nil`
			seen(describe(page))
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for page := range posts().With("comments").ChunkByID(ctx, 2) { // want `a failed query runs this loop one last time with a page that is empty or lacks its relationships, and then ends it as if it were done, since the loop drops the error of ChunkByID: write for page, err := range, and return err when it isn't nil`
			seen(describe(page))
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for page := range posts().With("comments").ChunkByIDDesc(ctx, 2) { // want `a failed query runs this loop one last time with a page that is empty or lacks its relationships, and then ends it as if it were done, since the loop drops the error of ChunkByIDDesc: write for page, err := range, and return err when it isn't nil`
			seen(describe(page))
		}

		return nil
	},
}

func describe(page []post) string {
	if len(page) == 0 {
		return ""
	}

	return page[0].Title
}

func title(rows []row) string {
	if len(rows) == 0 {
		return ""
	}

	return rows[0].Title
}

// Fixed take the error.
var Fixed = []func(context.Context, func(string)) error{
	func(ctx context.Context, seen func(string)) error {
		for p, err := range posts().LazyByID(ctx, 2) {
			if err != nil {
				return err
			}
			seen(p.Title)
		}

		return nil
	},
	func(ctx context.Context, seen func(string)) error {
		for _, err := range posts().Cursor(ctx) {
			if err != nil {
				return err
			}
			seen("one")
		}

		return nil
	},
}

func mine(context.Context) iter.Seq2[row, error] { return func(func(row, error) bool) {} }

type source struct{}

func (source) Cursor(context.Context) iter.Seq2[row, error] { return mine(context.Background()) }

// Unsure are right, or aren't read.
func Unsure(ctx context.Context, seen func(string)) {
	var p post
	var err error
	for p, err = range posts().LazyByID(ctx, 2) {
		if err == nil {
			seen(p.Title)
		}
	}
	for r := range mine(ctx) {
		seen(r.Title)
	}
	for r := range (source{}).Cursor(ctx) {
		seen(r.Title)
	}
	held := posts().Cursor(ctx)
	for r := range held {
		seen(r.Title)
	}
	for _, title := range slices.All([]string{"a"}) {
		seen(title)
	}
	for title := range slices.Values([]string{"a"}) {
		seen(title)
	}
	for i := range db.Fields(reflect.TypeFor[row]()) {
		seen(string(rune(i)))
	}
	for i := range 3 {
		seen(string(rune(i)))
	}
}
