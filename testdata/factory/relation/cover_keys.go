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
// of a join row, which Create panics on before Attach. The analyzer
// reports none of them. The oracle doesn't run it.
func KeysUnsure() {
	newOf[keyLocal]().HasWith("books", 1, books, pinned)
	newOf[keyForeign]().HasWith("tags", 1, tags, pinned)
	newOf[morphNone]().HasWith("image", 1, images, pinned)
	newOf[morphKind]().HasWith("posts", 1, posts, pinned)
	newOf[notImageable]().HasWith("image", 1, images, pinned)
	newOf[valuerKey]().HasWith("books", 1, books, pinned)
	newOf[uuidKey]().HasWith("books", 1, books, pinned)
	_, _ = userRoles.Attach("posts", 1).Create(ctx)
	_, _ = userRoles.AttachWith("posts", links).Create(ctx)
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
// Associated's read of the keys, in Relate's read of the model, and in
// joinOf's read of the model once Create has inserted the shop. The
// analyzer reports none of them. The oracle doesn't run it.
func TargetUnread() {
	newOf[shop]().For("owner", nil)
	newOf[shop]().Has("items", 1, newOf[noID]())
	_, _ = newOf[shop]().Attach("tags", 1).Create(ctx)
	_, _ = newOf[shop]().AttachWith("tags", links).Create(ctx)
}
