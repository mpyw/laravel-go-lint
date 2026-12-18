package relation

import (
	"database/sql/driver"

	"github.com/google/uuid"

	"go.laravel.com/factory"

	. "example.com/app/model/models"
)

// keyLocal's books read a local key it has no field for.
type keyLocal struct {
	ID    int64
	Books []Book `model:"has_many,local_key=nope"`
}

// keyForeign's tags read a key_foreign_id that Tag has no field for.
type keyForeign struct {
	ID   int64
	Tags []Tag `model:"has_many"`
}

// morphNone's image names an inverse that Image doesn't have.
type morphNone struct {
	ID    int64
	Image *Image `model:"morph_one,name=nope"`
}

// morphKind's posts name Post's user, which isn't morph_to.
type morphKind struct {
	ID    int64
	Posts []Post `model:"morph_many,name=user"`
}

// notImageable's image is an Imageable's, which *notImageable isn't.
type notImageable struct {
	ID    int64
	Image *Image `model:"morph_one,name=imageable"`
}

// valuerKey's books read a local key whose type is a driver.Valuer: what
// keyValue finds in a new valuerKey is what Value returns, which the
// analyzer doesn't run. Book has no valuer_key_id.
type valuerKey struct {
	ID    int64
	Code  code
	Books []Book `model:"has_many,local_key=code"`
}

// uuidKey's books read a uuid.UUID local key, whose Value returns its
// string, so it is never null and Relate goes on to read uuid_key_id,
// which Book doesn't have. Vault in relation.go has the foreign key, so
// HasWith reaches AttachWith there, and is reported.
type uuidKey struct {
	ID    int64
	Code  uuid.UUID
	Books []Book `model:"has_many,local_key=code"`
}

type code struct{ s string }

func (c code) Value() (driver.Value, error) {
	if c.s == "" {
		return nil, nil
	}

	return c.s, nil
}

func newOf[M any]() *factory.Factory[M] {
	return factory.New(func(*factory.Faker) M { return *new(M) })
}

// KeysUnsure holds HasWiths on which Relate panics reading a key, after
// the checks the analyzer makes and before AttachWith's, one whose key
// rests on a driver.Valuer the analyzer doesn't run, one whose uuid.UUID
// key is set, and a factory
// of a join row, which Create panics on before AttachTo. The analyzer
// reports none of them. The oracle doesn't run it.
func KeysUnsure() {
	newOf[keyLocal]().HasWith(1, books, pinned, "books")
	newOf[keyForeign]().HasWith(1, tags, pinned, "tags")
	newOf[morphNone]().HasWith(1, images, pinned, "image")
	newOf[morphKind]().HasWith(1, posts, pinned, "posts")
	newOf[notImageable]().HasWith(1, images, pinned, "image")
	newOf[valuerKey]().HasWith(1, books, pinned, "books")
	newOf[uuidKey]().HasWith(1, books, pinned, "books")
	_, _ = userRoles.AttachTo("posts", 1).Create(ctx)
}

// noID has no ID, so the framework panics reading it as a model.
type noID struct{ Name string }

// shop's owner, items, and tags are noIDs.
type shop struct {
	ID      int64
	OwnerID int64
	Owner   *noID  `model:"belongs_to"`
	Items   []noID `model:"has_many"`
	Tags    []noID `model:"belongs_to_many"`
}

// TargetUnread holds calls whose relationship's model has a Problem,
// which the framework panics on past the checks the analyzer makes: in
// Associated's read of the keys, once factory.For has found the owner, in
// Relate's read of the model, and in joinOf's read of the model once
// Create has inserted the shop. The analyzer reports none of them. The
// oracle doesn't run it.
func TargetUnread() {
	newOf[shop]().For(noID{}, "owner")
	newOf[shop]().Has(1, newOf[noID](), "items")
	_, _ = newOf[shop]().AttachTo("tags", 1).Create(ctx)
	_, _ = newOf[shop]().AttachWith(links, "tags").Create(ctx)
}

// stamped gets its ID from an embedded struct.
type stamped struct {
	keyed
	UserID int64
	User   *User `model:"belongs_to"`
}

// keyed holds an ID.
type keyed struct{ ID int64 }

// late's ID is its second field.
type late struct {
	UserID int64
	ID     int64
}

// coded's ID is a string.
type coded struct{ ID string }

// ZeroParent passes For a literal model whose ID is zero, on which For's
// modelValue panics before it finds the relationship, so the analyzer
// reports neither the wrong names nor the wrong parents. A literal whose
// ID is set is checked. The oracle doesn't run it.
func ZeroParent(id int64, parent any) {
	posts.For(User{}, "usr")
	posts.For(&User{ID: 0}, "usr")
	posts.For(Comment{0, 1, "", nil}, "user")
	newOf[stamped]().For(stamped{}, "usr")
	posts.For(stamped{keyed: keyed{ID: 1}}, "user")
	posts.For(User{Name: "x"}, "usr")
	posts.For(coded{ID: ""}, "user")
	posts.For(late{1, 0}, "user")
	posts.For(parent, "usr")
	posts.For(User{ID: id}, "usr")    // want `Post has no relationship "usr": its relationships are user, comments \(did you mean "user"\?\)`
	posts.For(coded{ID: "a"}, "user") // want `Post's user refers to a models\.User, but factory\.For was given a relation\.coded`
	posts.For(late{0, 1}, "user")     // want `Post's user refers to a models\.User, but factory\.For was given a relation\.late`
	posts.For(User{ID: 1}, "usr")     // want `Post has no relationship "usr": its relationships are user, comments \(did you mean "user"\?\)`
	posts.For(Comment{ID: 1}, "user") // want `Post's user refers to a models\.User, but factory\.For was given a models\.Comment`
}
