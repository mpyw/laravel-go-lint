// Package models holds the models that the tests' calls use.
package models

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
