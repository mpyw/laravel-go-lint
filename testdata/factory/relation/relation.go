// Package relation holds the cases of the factory methods that pass a
// relationship name to model functions, which modelrelation checks.
package relation

import (
	"context"

	"github.com/google/uuid"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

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

// Chapter is created by a case of AttachTo. Use makes its table.
type Chapter struct {
	ID     int64
	BookID int64
	Book   *Book `model:"belongs_to"`
}

// Thread has two relationships that a User fits.
type Thread struct {
	ID       int64
	AuthorID int64
	EditorID int64
	Author   *User  `model:"belongs_to"`
	Editor   *User  `model:"belongs_to"`
	Posts    []Post `model:"has_many,foreign_key=user_id"`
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
	for _, table := range []string{
		"CREATE TABLE authors (id INTEGER PRIMARY KEY, code TEXT NOT NULL)",
		"CREATE TABLE books (id INTEGER PRIMARY KEY, author_id INTEGER NOT NULL)",
		"CREATE TABLE chapters (id INTEGER PRIMARY KEY, book_id INTEGER NOT NULL)",
	} {
		if _, err := db.Exec(c, table); err != nil {
			panic(err)
		}
	}
}

// must makes an error of the framework's a panic, which the oracle sees.
func must[M any](_ M, err error) {
	if err != nil {
		panic("factory: " + err.Error())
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
	func() { posts.For(u, "comments") },                               // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to(?<hint> \(name "user" instead, which refers to a models\.User\))$`
	func() { posts.For(&u, "usr") },                                   // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { posts.For(c, "user") },                                   // want `Post's user refers to a models\.User, but factory\.For was given a models\.Comment`
	func() { posts.For(users, "comments") },                           // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to(?<hint> \(name "user" instead, which refers to a models\.User\))$`
	func() { posts.For(users, "usr") },                                // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { users.For(roles, "roles") },                              // want `factory\.For reads a foreign key of the User, but User's roles is a belongs_to_many relationship, not belongs_to or morph_to(?<hint> \(call Has instead: For creates a parent\))$`
	func() { posts.For(comments, "user") },                            // want `Post's user refers to a models\.User, but factory\.For was given a models\.Comment`
	func() { images.For(roles, "imageable") },                         // want `Image's imageable refers to a models\.Imageable, but factory\.For was given a models\.Role`
	func() { posts.For(users, "user", "user") },                       // want `pass at most one relationship name to factory\.For`
	func() { (*factory.Factory[Post]).For(posts, users, "comments") }, // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to(?<hint> \(name "user" instead, which refers to a models\.User\))$`
}

// Turned are the cases of a relationship that another method of a factory takes,
// each after the call with that method. For makes a parent, and Has children.
var Turned = []func(){
	func() { posts.Has(1, comments, "comments") },
	func() { posts.For(comments, "comments") },        // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to(?<hint> \(call Has instead: For creates a parent\))$`
	func() { posts.For(&comments, "comments") },       // want `For takes a model or a factory, but was given a \*\*factory\.Factory\[example\.com/app/model/models\.Comment\]`
	func() { posts.For(c, "comments") },               // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to$`
	func() { posts.For(userPointer(&u), "comments") }, // want `factory\.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to(?<hint> \(name "user" instead, which refers to a models\.User\))$`
	func() { users.For(comments, "comments") },        // want `factory\.For reads a foreign key of the User, but User's comments is a has_many_through relationship, not belongs_to or morph_to$`
	func() { newOf[Thread]().For(users, "author") },
	func() { newOf[Thread]().For(users, "posts") },   // want `factory\.For reads a foreign key of the Thread, but Thread's posts is a has_many relationship, not belongs_to or morph_to$`
	func() { newOf[keyLocal]().For(books, "books") }, // want `factory\.For reads a foreign key of the keyLocal, but keyLocal's books is a has_many relationship, not belongs_to or morph_to$`
	func() { newOf[shop]().Has(1, users, "owner") },  // want `Relate sets a foreign key that refers to the shop, but shop's owner is the shop's own foreign key: use Associate$`
	func() { images.For(users, "imageable") },
	func() { must(newOf[Chapter]().For(books, "book").Create(ctx)) },
	func() { _, _ = newOf[Chapter]().AttachTo("book", 1).Create(ctx) }, // want `AttachTo writes a join table, but Chapter's book is a belongs_to relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(call For instead, with the parent\))$`
	func() {
		must(authors.AfterCreating(func(ctx context.Context, a *Author) error {
			_, err := model.Query[Book]().WhereEq("id", 1).Update(ctx, db.Values{"author_id": a.ID})

			return err
		}).Create(ctx))
	},
}

// Team has an owner, members, and guests, who are all of one model.
type Team struct {
	ID      int64
	OwnerID int64
	Owner   *Member  `model:"belongs_to"`
	Members []Member `model:"has_many"`
	Guests  []Member `model:"belongs_to_many"`
}

type Member struct {
	ID     int64
	TeamID int64
}

// Unclear are the cases of a factory whose model fits the named relationship, or not, and
// another that the method takes, or none.
var Unclear = []func(){
	func() { newOf[Team]().For(newOf[Member](), "owner") },
	func() { newOf[Team]().Has(1, newOf[Member](), "members") },
	func() { newOf[Team]().For(newOf[Member](), "members") },             // want `factory\.For reads a foreign key of the Team, but Team's members is a has_many relationship, not belongs_to or morph_to$`
	func() { newOf[Team]().For(newOf[Member](), "guests") },              // want `factory\.For reads a foreign key of the Team, but Team's guests is a belongs_to_many relationship, not belongs_to or morph_to$`
	func() { newOf[Team]().Has(3, notes, "owner") },                      // want `Relate sets a foreign key that refers to the Team, but Team's owner is the Team's own foreign key: use Associate$`
	func() { newOf[Team]().Has(3, newOf[Member](), "owner") },            // want `Relate sets a foreign key that refers to the Team, but Team's owner is the Team's own foreign key: use Associate$`
	func() { newOf[Team]().HasWith(1, newOf[Member](), nil, "members") }, // want `AttachWith writes a join table, but Team's members is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
	func() { newOf[Chapter]().Has(1, tags, "book") },                     // want `Relate sets a foreign key that refers to the Chapter, but Chapter's book is the Chapter's own foreign key: use Associate$`
	func() { newOf[owned]().Has(1, newOf[noID](), "owner") },             // want `Relate sets a foreign key that refers to the owned, but owned's owner is the owned's own foreign key: use Associate$`
}

// owned belongs to a noID, which the framework can't read as a model.
type owned struct {
	ID      int64
	OwnerID int64
	Owner   *noID `model:"belongs_to"`
}

// Has are the cases of Has and HasOne, which find the relationship, then
// call model.Relate.
var Has = []func(){
	func() { users.Has(2, posts, "posts") },
	func() { users.HasOne(images, "image") },
	func() { users.Has(1, roles, "roles") },
	func() { users.Has(2, comments, "posts") },    // want `User's posts are models\.Post models, but Relate was given a models\.Comment(?<hint> \(give Has a factory of models\.Post, or name another relationship\))$`
	func() { users.Has(1, userRoles, "roles") },   // want `User's roles are models\.Role models, but Relate was given a models\.UserRole(?<hint> \(give Has a factory of models\.Role, or name another relationship\))$`
	func() { posts.Has(1, users, "user") },        // want `Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate(?<hint> \(call For instead, with the parent\))$`
	func() { images.HasOne(users, "imageable") },  // want `Relate sets a foreign key that refers to the Image, but Image's imageable is the Image's own foreign key: use Associate(?<hint> \(call For instead, with the parent\))$`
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
	func() { users.HasWith(1, posts, pinned, "posts") },       // want `AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(call Has instead: posts has no join table for the values of HasWith\))$`
	func() { users.HasWith(1, images, pinned, "image") },      // want `AttachWith writes a join table, but User's image is a morph_one relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(call Has instead: image has no join table for the values of HasWith\))$`
	func() { authors.HasWith(1, notes, pinned, "notes") },     // want `AttachWith writes a join table, but Author's notes is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(call Has instead: notes has no join table for the values of HasWith\))$`
	func() { racks.HasWith(1, books, pinned, "books") },       // want `AttachWith writes a join table, but Rack's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
	func() { vaults.HasWith(1, books, pinned, "books") },      // want `AttachWith writes a join table, but Vault's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
	func() { users.HasWith(1, comments, pinned, "posts") },    // want `User's posts are models\.Post models, but Relate was given a models\.Comment(?<hint> \(give HasWith a factory of models\.Post, or name another relationship\))$`
	func() { posts.HasWith(1, users, pinned, "user") },        // want `Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate(?<hint> \(call For instead, with the parent\))$`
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
	func() { authors.Attach(1) },         // want `pass a relationship name to factory\.AttachTo when using keys of type int(?<hint> \(call AttachTo: the relationship's name first, then the IDs\))$`
	func() { authors.AttachWith(links) }, // want `pass a relationship name to factory\.AttachWith when using keys of type int$`
	func() { authors.AttachWith(map[*Tag]db.Values{{ID: 1}: {}}) },
	func() { authors.Attach([]int{1}) },                  // want `pass a relationship name to factory\.AttachTo when using keys of type \[\]int$`
	func() { authors.AttachWith(links, "tagz") },         // want `Author has no relationship "tagz": its relationships are books, notes, tags(?<hint> \(did you mean "tags"\?\))$`
	func() { authors.AttachWith(links, "tags", "tags") }, // want `pass at most one relationship name to factory\.AttachWith`
	func() { _, _ = authors.AttachTo("tags", 1).Create(ctx) },
	func() { _, _ = authors.AttachWith(links, "tags").Create(ctx) },
	func() { _, _ = authors.Has(1, books, "books").AttachTo("tags", 1).Create(ctx) },
	func() { _, _ = authors.AttachTo("books", 1).Create(ctx) },       // want `AttachTo writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Book's author_id in AfterCreating instead\))$`
	func() { _, _ = authors.AttachWith(links, "books").Create(ctx) }, // want `AttachWith writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Book's author_id in AfterCreating instead\))$`
	func() { _, _ = authors.AttachTo("tagz", 1).Create(ctx) },        // want `Author has no relationship "tagz": its relationships are books, notes, tags(?<hint> \(did you mean "tags"\?\))$`
}

// Generic passes a factory of a type parameter, whose model the analyzer
// can't read. The oracle doesn't run it.
func Generic[M any](f *factory.Factory[M]) {
	f.For(users, "anything")
	users.Has(1, factory.New(func(*factory.Faker) M { return *new(M) }), "posts")
}
