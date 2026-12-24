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
	c     = Comment{ID: 1}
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

// For are the cases of For, which finds the relationship, checks that
// it accepts the parent, then calls model.Associated.
var For = []func(){
	func() { posts.For(users, "user") },
	func() { comments.For(posts, "post") },
	func() { images.For(users, "imageable") },
	func() { posts.For(users, name) },
	// Without a name, the framework picks the relationship that accepts
	// the parent.
	func() { posts.For(users) },
	// For reads a model's ID before the relationship, and panics when it
	// is zero. The analyzer takes it to be set.
	func() { posts.For(u, "comments") },                               // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to`
	func() { posts.For(&u, "usr") },                                   // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { posts.For(c, "user") },                                   // want `Post's user refers to a models\.User, but factory\.For was given a models\.Comment`
	func() { posts.For(users, "comments") },                           // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to`
	func() { posts.For(users, "usr") },                                // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { users.For(roles, "roles") },                              // want `factory\.For reads a foreign key of the User, but User's roles is a belongs_to_many relationship, not belongs_to or morph_to`
	func() { posts.For(comments, "user") },                            // want `Post's user refers to a models\.User, but factory\.For was given a models\.Comment`
	func() { images.For(roles, "imageable") },                         // want `Image's imageable refers to a models\.Imageable, but factory\.For was given a models\.Role`
	func() { posts.For(users, "user", "user") },                       // want `pass at most one relationship name to factory\.For`
	func() { (*factory.Factory[Post]).For(posts, users, "comments") }, // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to`
}

// Has are the cases of Has and HasOne, which find the relationship, then
// call model.Relate.
var Has = []func(){
	func() { users.Has(2, posts, "posts") },
	func() { users.HasOne(images, "image") },
	func() { users.Has(1, roles, "roles") },
	func() { users.Has(2, comments, "posts") },    // want `User's posts are models\.Post models, but Relate was given a models\.Comment`
	func() { users.Has(1, userRoles, "roles") },   // want `User's roles are models\.Role models, but Relate was given a models\.UserRole`
	func() { posts.Has(1, users, "user") },        // want `Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate`
	func() { images.HasOne(users, "imageable") },  // want `Relate sets a foreign key that refers to the Image, but Image's imageable is the Image's own foreign key: use Associate`
	func() { users.Has(1, comments, "comments") }, // want `Relate writes through User's comments, but a through relationship only reads: write through Post's comments relationship instead`
	func() { users.HasOne(images, "imag") },       // want `User has no relationship "imag": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "image"\?\))$`
	// Without a name, the framework picks the relationship that holds the
	// children.
	func() { users.Has(2, posts) },
	func() { users.HasOne(images) },
	func() { users.Has(2, posts, "posts", "posts") },  // want `pass at most one relationship name to factory\.Has`
	func() { users.HasOne(images, "image", "image") }, // want `pass at most one relationship name to factory\.HasOne`
	// A factory of a join row finds the relationship in the model it
	// embeds before Associated or Relate refuses the join row. Role has
	// none.
	func() { userRoles.For(users, "user") },     // want `Role has no relationship "user": it has none, so tag a field such as model:"has_many"`
	func() { userRoles.Has(1, roles, "posts") }, // want `Role has no relationship "posts": it has none, so tag a field such as model:"has_many"`
	func() { userRoles.HasOne(roles, "posts") }, // want `Role has no relationship "posts": it has none, so tag a field such as model:"has_many"`
}

// HasWith are the cases of HasWith, which finds the relationship, then
// calls model.Relate, then model.AttachWith once Relate returns.
var HasWith = []func(){
	func() { users.HasWith(1, roles, pinned, "roles") },
	func() { users.HasWith(1, posts, pinned, "posts") },       // want `AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { users.HasWith(1, images, pinned, "image") },      // want `AttachWith writes a join table, but User's image is a morph_one relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { authors.HasWith(1, notes, pinned, "notes") },     // want `AttachWith writes a join table, but Author's notes is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { racks.HasWith(1, books, pinned, "books") },       // want `AttachWith writes a join table, but Rack's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { vaults.HasWith(1, books, pinned, "books") },      // want `AttachWith writes a join table, but Vault's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { users.HasWith(1, comments, pinned, "posts") },    // want `User's posts are models\.Post models, but Relate was given a models\.Comment`
	func() { posts.HasWith(1, users, pinned, "user") },        // want `Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate`
	func() { users.HasWith(1, comments, pinned, "comments") }, // want `Relate writes through User's comments, but a through relationship only reads: write through Post's comments relationship instead`
	func() { users.HasWith(1, posts, pinned, "postz") },       // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
	func() { users.HasWith(1, roles, pinned) },
	func() { users.HasWith(1, roles, pinned, "roles", "roles") }, // want `pass at most one relationship name to factory\.HasWith`
}

// Attach are the cases of Attach, AttachTo, and AttachWith. AttachTo and
// AttachWith call model.AttachTo and model.AttachWith when Create runs,
// and AttachWith first finds the relationship by its name. Attach infers
// the relationship from the type of the values it is given.
var Attach = []func(){
	func() { _, _ = authors.Attach(Tag{ID: 1}).Create(ctx) },
	func() { authors.Attach(1) },         // want `pass a relationship name to factory\.AttachTo when using keys of type int`
	func() { authors.AttachWith(links) }, // want `pass a relationship name to factory\.AttachWith when using keys of type int`
	func() { authors.AttachWith(map[*Tag]db.Values{{ID: 1}: {}}) },
	func() { authors.AttachWith(links, "tagz") },         // want `Author has no relationship "tagz": its relationships are books, notes, tags(?<hint> \(did you mean "tags"\?\))$`
	func() { authors.AttachWith(links, "tags", "tags") }, // want `pass at most one relationship name to factory\.AttachWith`
	func() { _, _ = authors.AttachTo("tags", 1).Create(ctx) },
	func() { _, _ = authors.AttachWith(links, "tags").Create(ctx) },
	func() { _, _ = authors.Has(1, books, "books").AttachTo("tags", 1).Create(ctx) },
	func() { _, _ = authors.AttachTo("books", 1).Create(ctx) },       // want `AttachTo writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { _, _ = authors.AttachWith(links, "books").Create(ctx) }, // want `AttachWith writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many`
	func() { _, _ = authors.AttachTo("tagz", 1).Create(ctx) },        // want `Author has no relationship "tagz": its relationships are books, notes, tags(?<hint> \(did you mean "tags"\?\))$`
}

// Generic passes a factory of a type parameter, whose model the analyzer
// can't read. The oracle doesn't run it.
func Generic[M any](f *factory.Factory[M]) {
	f.For(users, "anything")
	users.Has(1, factory.New(func(*factory.Faker) M { return *new(M) }), "posts")
}
