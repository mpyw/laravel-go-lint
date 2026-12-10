// Package relation holds the cases of the factory methods that pass a
// relationship name to model functions, which modelrelation checks.
package relation

import (
	"context"

	"github.com/google/uuid"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	. "example.com/app/model/models"
)

// Author is created by the cases of Attach and AttachWith, which the
// framework makes only once Create has inserted the model. Use makes its
// table.
type Author struct {
	ID    int64
	Code  string
	Books []Book `model:"has_many"`
	Notes []Note `model:"has_many,local_key=code,foreign_key=author_code"`
	Tags  []Tag  `model:"belongs_to_many"`
}

// Rack's books read a local key that a new Rack holds as nil, so
// Relate returns an error before it reads Book's rack_id, which Book
// lacks. HasWith drops the error and goes on to AttachWith.
type Rack struct {
	ID    int64
	Code  *string
	Books []Book `model:"has_many,local_key=code"`
}

// Vault's books read a uuid.UUID local key, whose Value returns its
// string, so a new Vault's key isn't null. Relate reads Book's author_id,
// which Book has, and returns, and HasWith goes on to AttachWith.
type Vault struct {
	ID    int64
	Code  uuid.UUID
	Books []Book `model:"has_many,local_key=code,foreign_key=author_id"`
}

type Book struct {
	ID       int64
	AuthorID int64
}

type Note struct {
	ID         int64
	AuthorCode string
}

type Tag struct {
	ID int64
}

var (
	ctx   = context.Background()
	u     = User{ID: 1}
	name  = "user"
	links = map[int]db.Values{1: {}}

	users     = factory.New(func(*factory.Faker) User { return User{} })
	posts     = factory.New(func(*factory.Faker) Post { return Post{} })
	comments  = factory.New(func(*factory.Faker) Comment { return Comment{} })
	images    = factory.New(func(*factory.Faker) Image { return Image{} })
	roles     = factory.New(func(*factory.Faker) Role { return Role{} })
	userRoles = factory.New(func(*factory.Faker) UserRole { return UserRole{} })
	authors   = factory.New(func(*factory.Faker) Author { return Author{Code: "a"} })
	racks     = factory.New(func(*factory.Faker) Rack { return Rack{} })
	vaults    = factory.New(func(*factory.Faker) Vault { return Vault{} })
	books     = factory.New(func(*factory.Faker) Book { return Book{} })
	notes     = factory.New(func(*factory.Faker) Note { return Note{} })
	tags      = factory.New(func(*factory.Faker) Tag { return Tag{} })
)

// Use makes the cases run on c, with a table for Author.
func Use(c context.Context) {
	ctx = c
	if _, err := db.Exec(c, "CREATE TABLE authors (id INTEGER PRIMARY KEY, code TEXT NOT NULL)"); err != nil {
		panic(err)
	}
}

func pinned(int) db.Values { return db.Values{"pinned": true} }

// For are the cases of For, which calls model.Associated.
var For = []func(){
	func() { posts.For("user", u) },
	func() { posts.For("user", users) },
	func() { comments.For("post", posts) },
	func() { images.For("imageable", u) },
	func() { posts.For(name, u) },
	func() { posts.For("comments", u) },                           // want `Associated reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to`
	func() { posts.For("usr", u) },                                // want `Post has no relationship "usr": its relationships are user, comments \(did you mean "user"\?\)`
	func() { users.For("roles", u) },                              // want `Associated reads a foreign key of the User, but User's roles is a belongs_to_many relationship, not belongs_to or morph_to`
	func() { (*factory.Factory[Post]).For(posts, "comments", u) }, // want `Associated reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to`
}

// Has are the cases of Has and HasOne, which call model.Relate.
var Has = []func(){
	func() { users.Has("posts", 2, posts) },
	func() { users.HasOne("image", images) },
	func() { users.Has("roles", 1, roles) },
	func() { users.Has("posts", 2, comments) },    // want `User's posts are models\.Post models, but Relate was given a models\.Comment`
	func() { users.Has("roles", 1, userRoles) },   // want `User's roles are models\.Role models, but Relate was given a models\.UserRole`
	func() { posts.Has("user", 1, users) },        // want `Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate`
	func() { images.HasOne("imageable", users) },  // want `Relate sets a foreign key that refers to the Image, but Image's imageable is the Image's own foreign key: use Associate`
	func() { users.Has("comments", 1, comments) }, // want `Relate writes through User's comments, but a through relationship only reads: write through Post's comments relationship instead`
	func() { users.HasOne("imag", images) },       // want `User has no relationship "imag": its relationships are country, posts, roles, image, comments \(did you mean "image"\?\)`
}

// HasWith are the cases of HasWith, which calls model.Relate, then
// model.AttachWith once Relate returns.
var HasWith = []func(){
	func() { users.HasWith("roles", 1, roles, pinned) },
	func() { users.HasWith("posts", 1, posts, pinned) },       // want `AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { users.HasWith("image", 1, images, pinned) },      // want `AttachWith writes a join table, but User's image is a morph_one relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { authors.HasWith("notes", 1, notes, pinned) },     // want `AttachWith writes a join table, but Author's notes is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { racks.HasWith("books", 1, books, pinned) },       // want `AttachWith writes a join table, but Rack's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { vaults.HasWith("books", 1, books, pinned) },      // want `AttachWith writes a join table, but Vault's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { users.HasWith("posts", 1, comments, pinned) },    // want `User's posts are models\.Post models, but Relate was given a models\.Comment`
	func() { posts.HasWith("user", 1, users, pinned) },        // want `Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate`
	func() { users.HasWith("comments", 1, comments, pinned) }, // want `Relate writes through User's comments, but a through relationship only reads: write through Post's comments relationship instead`
	func() { users.HasWith("postz", 1, posts, pinned) },       // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments \(did you mean "posts"\?\)`
}

// Attach are the cases of Attach and AttachWith, which call model.Attach
// and model.AttachWith when Create runs.
var Attach = []func(){
	func() { _, _ = authors.Attach("tags", 1).Create(ctx) },
	func() { _, _ = authors.AttachWith("tags", links).Create(ctx) },
	func() { _, _ = authors.Has("books", 1, books).Attach("tags", 1).Create(ctx) },
	func() { _, _ = authors.Attach("books", 1).Create(ctx) },         // want `Attach writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { _, _ = authors.AttachWith("books", links).Create(ctx) }, // want `AttachWith writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { _, _ = authors.Attach("tagz", 1).Create(ctx) },          // want `Author has no relationship "tagz": its relationships are books, notes, tags \(did you mean "tags"\?\)`
}

// Generic passes a factory of a type parameter, whose model the analyzer
// can't read. The oracle doesn't run it.
func Generic[M any](f *factory.Factory[M]) {
	f.For("anything", nil)
	users.Has("posts", 1, factory.New(func(*factory.Faker) M { return *new(M) }))
}
