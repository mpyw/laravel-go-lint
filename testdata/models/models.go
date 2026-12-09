// Package models holds the models that the tests' calls use.
package models

import (
	"context"

	"go.laravel.com/db"
)

type User struct {
	ID          int64
	Name        string
	Email       string
	CountryID   int64
	Address     Address    `db:",embed"`
	Country     *Country   `model:"belongs_to"`
	Posts       []Post     `model:"has_many"`
	PostsCount  *int       `model:"count"`
	PostsVotes  *int64     `model:"sum=posts.votes"`
	Roles       []UserRole `model:"belongs_to_many"`
	Image       *Image     `model:"morph_one,name=imageable"`
	Comments    []Comment  `model:"has_many_through,through=posts.comments"`
	RolesExists bool       `model:"exists=roles"`
}

func (*User) isImageable() {}

type Address struct {
	Street string
	City   string
}

type Country struct {
	ID   int64
	Name string
}

type Post struct {
	ID            int64
	UserID        int64
	Title         string
	Votes         int64
	Options       string
	User          *User     `model:"belongs_to"`
	Comments      []Comment `model:"has_many"`
	CommentsCount *int      `model:"count"`
}

func (*Post) isImageable() {}

type Comment struct {
	ID     int64
	PostID int64
	Body   string
	Post   *Post `model:"belongs_to"`
}

type Role struct {
	ID   int64
	Name string
}

type Membership struct {
	Level string
}

// UserRole is a Role with its join row.
type UserRole struct {
	Role
	Join Membership `model:"join"`
}

// Imageable is what an Image belongs to.
type Imageable interface {
	isImageable()
}

type Image struct {
	ID            int64
	ImageableType string
	ImageableID   int64
	URL           string
	Imageable     Imageable `model:"morph_to"`
}

// Land names its own table.
type Land struct {
	ID   int64
	Name string
}

func (Land) TableName() string { return "lands" }

// NoID is a struct without an ID field.
type NoID struct {
	Name string
}

// Box is a generic model, whose reflect name is Box[int].
type Box[V any] struct {
	ID    int64
	Name  string
	Value V
}

// Base holds the key that Shadow's ID method hides from go/types, but not
// from reflect's FieldByName.
type Base struct {
	ID int64
}

type Shadow struct {
	Base
	Name string
}

func (Shadow) ID() int64 { return 0 }

// Widget has a TableName that isn't func() string, which the framework
// doesn't call.
type Widget struct {
	ID   int64
	Name string
}

type tableName string

func (Widget) TableName() tableName { return "gizmos" }

// Money is the struct that Order embeds as its total.
type Money struct {
	Amount   int64
	Currency string
}

// Order has a column that starts with total_ before the embed's.
type Order struct {
	ID         int64
	TotalCount int64
	Total      Money `db:",embed"`
}

// Inner is reached twice at one depth from Diamond, so reflect finds no ID
// in it, though db.Fields keeps one id column.
type Inner struct {
	ID int64
}

type Left struct{ Inner }

type Right struct{ Inner }

type Diamond struct {
	Left
	Right
	Name string
}

// Node embeds a pointer to itself, so the framework's embedsOf and
// db.Fields recurse until the stack overflows.
type Node struct {
	ID int64
	*Node
}

type Empty struct{}

// Bare embeds a struct with no columns, so the framework's message for a
// condition on it indexes past the end of them.
type Bare struct {
	ID    int64
	Extra Empty `db:",embed"`
}

// Hooked has a Creating method that isn't the framework's hook.
type Hooked struct {
	ID   int64
	Name string
}

func (*Hooked) Creating() {}

// Deleter has a Deleting method that isn't the framework's hook.
type Deleter struct {
	ID int64
}

func (Deleter) Deleting(context.Context, []byte) (int, error) { return 0, nil }

// GoodHooks has each of the framework's hooks.
type GoodHooks struct {
	ID   int64
	Name string
}

func (*GoodHooks) Creating(context.Context) error            { return nil }
func (*GoodHooks) Updating(context.Context, db.Values) error { return nil }
func (*GoodHooks) Deleting(context.Context) error            { return nil }

// Routed is found by its slug in a route.
type Routed struct {
	ID   int64
	Slug string
}

func (Routed) RouteKeyName() string { return "slug" }

// Misrouted names a route column it doesn't have.
type Misrouted struct {
	ID   int64
	Name string
}

func (Misrouted) RouteKeyName() string { return "slug" }

// Dup has two relationships named owner_id. The framework keeps the last,
// a morph_to, so a path can't go past owner_id.
type Dup struct {
	ID        int64
	OwnerType string    `db:"owner_id_type"`
	OwnerKey  int64     `db:"owner_id_id"`
	OwnerId   []Post    `model:"has_many"`
	OwnerID   Imageable `model:"morph_to"`
}

// BoxRole holds a join row whose model is an instance, whose table the
// framework names after Box[int], not Box.
type BoxRole struct {
	Box[int]
	Join Membership `model:"join"`
}

type Shelf struct {
	ID    int64
	Boxes []BoxRole `model:"belongs_to_many"`
}
