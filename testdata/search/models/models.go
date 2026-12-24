// Package models holds searchable models that other packages list and search.
package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

// A User has posts.
type User struct {
	ID   int64
	Name string
}

// An Address is a part of a Post.
type Address struct {
	City string
}

// Stamps are the columns of a model's times.
type Stamps struct {
	CreatedAt time.Time `search:"filterable,sortable"`
	UpdatedAt time.Time
}

// A Post holds its tags itself.
type Post struct {
	ID       int64
	UserID   int64  `search:"filterable"`
	Title    string `search:"text,weight=3"`
	Slug     string `search:"prefix,filterable,sortable"`
	Views    int64
	Category string  `db:"kind" search:"sortable"`
	Address  Address `db:",embed"`
	User     *User   `model:"belongs_to"`
	Stamps
}

// RouteKeyName is read in the package that searches posts too.
func (Post) RouteKeyName() string { return "slug" }

// SearchIndexed keeps the posts that were read.
func (Post) SearchIndexed(q *model.Builder[Post]) *model.Builder[Post] {
	return q.Where("views", ">", 0)
}

// A Ticket has a key in a column of another name, and none for its times.
type Ticket struct {
	ID    string `db:"code"`
	Title string `search:"text"`
}

// A Dated has the time of its creation in a column of another name.
type Dated struct {
	ID      int64
	Title   string    `search:"text"`
	Created time.Time `search:"sortable"`
}

// An Article holds its tags in an ArticleDocument.
type Article struct {
	ID     int64
	UserID int64
	Title  string
}

// SearchDocument gives what the index holds of an article.
func (a Article) SearchDocument(context.Context) (ArticleDocument, error) {
	return ArticleDocument{Title: a.Title}, nil
}

// An ArticleDocument is what the index holds of an Article.
type ArticleDocument struct {
	Title  string `search:"text"`
	Author string `search:"filterable"`
	Words  int    `search:"sortable"`
	Notes  string
}

// A Draft has a wrong tag.
type Draft struct {
	ID    int64
	Title string `search:"txt"`
	Body  string `search:"text"`
	Views int64
}

// A Review has a SearchDocument that the framework doesn't take.
type Review struct {
	ID    int64
	Title string `search:"text"`
	Views int64
}

// SearchDocument takes no context.
func (r Review) SearchDocument() ArticleDocument { return ArticleDocument{Title: r.Title} }

// A Comment has no tag at all.
type Comment struct {
	ID   int64
	Body string
}
