package example406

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

func fillTitles(ctx context.Context) error {
	for post, err := range model.Query[Post]().
		LazyByID(ctx, 100) {
		if err != nil {
			return err
		}
		if err := retitle(ctx, post); err != nil {
			return err
		}
	}
	return nil
}

var All = []db.Migration{
	{
		Name: "2026_11_11_080000_fill_titles",
		Run:  fillTitles,
	},
}
