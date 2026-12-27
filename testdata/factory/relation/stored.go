package relation

import (
	"unsafe"

	"github.com/google/uuid"

	"go.laravel.com/factory"

	. "example.com/app/model/models"
)

// keyed holds an ID.
type keyed struct{ ID int64 }

// stamped gets its ID from an embedded struct.
type stamped struct {
	keyed
	UserID int64
	User   *User `model:"belongs_to"`
}

// pointed gets its ID through an embedded pointer.
type pointed struct{ *keyed }

// outer gets its ID from a struct in an embedded one.
type outer struct{ stamped }

// late's ID is its second field.
type late struct {
	UserID int64
	ID     int64
}

// The ID of each of these has a type whose zero isn't 0.
type (
	coded  struct{ ID string }
	unique struct{ ID uuid.UUID }
	opted  struct{ ID *int64 }
	boxed  struct{ ID any }
	bytes  struct{ ID []byte }
)

// named has the ID of the struct it embeds: reflect's FieldByName finds
// no methods, so it doesn't see labeled's.
type (
	labeled struct{}
	named   struct {
		labeled
		keyed
	}
)

func (labeled) ID() string { return "" }

// ownFactory is a factory too, by the methods it embeds, and holds an ID.
type ownFactory struct {
	*factory.Factory[User]
	ID int64
}

// userPointer is a pointer to a model, by another name.
type userPointer *User

type generic[T any] struct {
	ID    int64
	Value T
}

var (
	one    int64 = 1
	unset  User
	parent any = User{}
	many       = []User{{ID: 1}}
	anys       = []any{u}
)

func userAndName() (User, string) { return u, "user" }

func postsAndUser() (*factory.Factory[Post], User) { return posts, u }

// Stored are the cases of For and Recycle given a value that must be a
// model that exists. For checks it before it finds the relationship, so a
// wrong name beside it isn't reported.
var Stored = []func(){
	func() { posts.For(u) },
	func() { posts.For(&u) },
	func() { posts.For(User{ID: one}) },
	func() { posts.Recycle(u, &c, User{ID: 1}) },
	func() { posts.Recycle() },

	// A value whose type is neither a struct nor a pointer to one.
	func() { posts.For(u.ID) },                                // want `For takes a model or a factory, but was given a int64`
	func() { posts.For(u.ID, "usr") },                         // want `For takes a model or a factory, but was given a int64`
	func() { posts.For(1) },                                   // want `For takes a model or a factory, but was given a int`
	func() { posts.For(&one) },                                // want `For takes a model or a factory, but was given a \*int64`
	func() { posts.For(many) },                                // want `For takes a model or a factory, but was given a \[\]models\.User`
	func() { posts.For(func() User { return u }) },            // want `For takes a model or a factory, but was given a func\(\) models\.User`
	func() { userRoles.For(1, "user") },                       // want `For takes a model or a factory, but was given a int`
	func() { (*factory.Factory[Post]).For(posts, 1, "user") }, // want `For takes a model or a factory, but was given a int`
	func() { posts.Recycle(42) },                              // want `Recycle takes a model or a factory, but was given a int`
	func() { posts.Recycle("a") },                             // want `Recycle takes a model or a factory, but was given a string`
	func() { posts.Recycle(&many) },                           // want `Recycle takes a model or a factory, but was given a \*\[\]models\.User`
	func() { posts.Recycle([1]User{u}) },                      // want `Recycle takes a model or a factory, but was given a \[1\]models\.User`
	func() { posts.Recycle(u, 42, "a") },                      // want `Recycle takes a model or a factory, but was given a int` `Recycle takes a model or a factory, but was given a string`

	// A nil.
	func() { posts.For(nil, "user") },         // want `For takes a model or a factory, but was given a <nil>`
	func() { posts.Recycle(nil) },             // want `Recycle takes a model or a factory, but was given a <nil>`
	func() { posts.For((*User)(nil), "usr") }, // want `For takes a model or a factory, but was given a \*models\.User`
	func() { posts.For((*factory.Factory[User])(nil), "user") },

	// A model whose ID is left out, or a constant zero.
	func() { posts.For(User{}, "usr") },                 // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For(User{Name: "x"}) },               // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For(&User{ID: 0}, "usr") },           // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For((&(User{}))) },                   // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For(new(User), "usr") },              // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For(new(User{Name: "x"})) },          // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For(*new(User), "usr") },             // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For(userPointer(&User{}), "usr") },   // want `For takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.For(Comment{0, 1, "", nil}, "usr") }, // want `For takes a models\.Comment that exists, but its ID is zero: create it first`
	func() { posts.For(late{1, 0}, "user") },            // want `For takes a relation\.late that exists, but its ID is zero: create it first`
	func() { posts.Recycle(User{}) },                    // want `Recycle takes a models\.User that exists, but its ID is zero: create it first`
	func() { posts.Recycle(&Post{Title: "x"}) },         // want `Recycle takes a models\.Post that exists, but its ID is zero: create it first`
	func() { posts.For(coded{ID: ""}, "user") },         // want `For takes a relation\.coded that exists, but its ID is zero: create it first`
	func() { posts.For(unique{ID: uuid.UUID{}}) },       // want `For takes a relation\.unique that exists, but its ID is zero: create it first`
	func() { posts.For(opted{ID: nil}) },                // want `For takes a relation\.opted that exists, but its ID is zero: create it first`
	func() { posts.For(opted{ID: (*int64)(nil)}) },      // want `For takes a relation\.opted that exists, but its ID is zero: create it first`
	func() { posts.For(boxed{ID: nil}) },                // want `For takes a relation\.boxed that exists, but its ID is zero: create it first`

	// An ID of an embedded struct.
	func() { newOf[stamped]().For(stamped{}, "usr") },          // want `For takes a relation\.stamped that exists, but its ID is zero: create it first`
	func() { posts.For(stamped{UserID: 1}, "user") },           // want `For takes a relation\.stamped that exists, but its ID is zero: create it first`
	func() { posts.For(stamped{keyed: keyed{ID: 0}}) },         // want `For takes a relation\.stamped that exists, but its ID is zero: create it first`
	func() { posts.For(pointed{&keyed{}}) },                    // want `For takes a relation\.pointed that exists, but its ID is zero: create it first`
	func() { posts.For(named{}) },                              // want `For takes a relation\.named that exists, but its ID is zero: create it first`
	func() { posts.For(stamped{ID: 0}, "user") },               // want `For takes a relation\.stamped that exists, but its ID is zero: create it first`
	func() { posts.For(outer{ID: 0}, "user") },                 // want `For takes a relation\.outer that exists, but its ID is zero: create it first`
	func() { posts.For(stamped{ID: 1}, "user") },               // want `Post's user refers to a models\.User, but factory\.For was given a relation\.stamped`
	func() { posts.For(outer{ID: 1}, "user") },                 // want `Post's user refers to a models\.User, but factory\.For was given a relation\.outer`
	func() { posts.For(outer{keyed: keyed{ID: 1}}, "user") },   // want `Post's user refers to a models\.User, but factory\.For was given a relation\.outer`
	func() { posts.For(stamped{keyed: keyed{ID: 1}}, "user") }, // want `Post's user refers to a models\.User, but factory\.For was given a relation\.stamped`

	// A model that exists goes on to the relationship.
	func() { posts.For(User{ID: one}, "usr") },              // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { posts.For(User{ID: 1}, "usr") },                // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { posts.For(*&u, "usr") },                        // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { posts.For(userPointer(&u), "usr") },            // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { posts.For(func() User { return u }(), "usr") }, // want `Post has no relationship "usr": its relationships are user, comments(?<hint> \(did you mean "user"\?\))$`
	func() { posts.For(Comment{ID: 1}, "user") },            // want `Post's user refers to a models\.User, but factory\.For was given a models\.Comment`
	func() { posts.For(late{0, 1}, "user") },                // want `Post's user refers to a models\.User, but factory\.For was given a relation\.late`
	func() { posts.For(coded{ID: "a"}, "user") },            // want `Post's user refers to a models\.User, but factory\.For was given a relation\.coded`
	func() { posts.For(unique{ID: uuid.UUID{1}}, "user") },  // want `Post's user refers to a models\.User, but factory\.For was given a relation\.unique`
	func() { posts.For(boxed{ID: 0}, "user") },              // want `Post's user refers to a models\.User, but factory\.For was given a relation\.boxed`
	func() { posts.For(bytes{ID: []byte{}}, "user") },       // want `Post's user refers to a models\.User, but factory\.For was given a relation\.bytes`
	func() { posts.For(bytes{ID: []byte("")}, "user") },     // want `Post's user refers to a models\.User, but factory\.For was given a relation\.bytes`
	func() { posts.For(noID{}, "user") },                    // want `Post's user refers to a models\.User, but factory\.For was given a relation\.noID`

	// Recycle reads a slice's elements, and takes a factory as a struct
	// without an ID.
	func() { posts.Recycle(many) },
	func() { posts.Recycle([]int{}) },
	func() { posts.Recycle(anys...) },
	func() { posts.Recycle(nil...) },
	func() { posts.Recycle(users) },
	func() { posts.Recycle(noID{}) },
	// For takes a struct that embeds a factory as one, whatever its ID.
	func() { posts.For(ownFactory{Factory: users}, "user") },
	func() { posts.For(&ownFactory{Factory: users}, "user") },
	// One call gives every argument.
	func() { posts.For(userAndName()) },
	func() { (*factory.Factory[Post]).For(postsAndUser()) },
	// The framework panics in reflect's words on a nil embedded pointer.
	func() { posts.For(pointed{}, "usr") },
	func() { posts.For(pointed{keyed: nil}, "usr") },
}

// StoredUnsure holds calls on which modelValue panics, or may, for a
// reason that the source doesn't show in the call, or in words that the
// analyzer can't write. It reports none of them. The oracle doesn't run
// it.
func StoredUnsure[T any](value T, id int64) {
	posts.For(unset)
	posts.For(&unset)
	posts.For(User{ID: id})
	posts.For(parent)
	posts.For(parent, "usr")
	posts.For(value, "usr")
	posts.For([]T{value})
	posts.For(generic[T]{})
	posts.For(generic[struct{ X int }]{})
	type row struct {
		ID    int64
		Owner T
	}
	posts.For(row{})
	posts.Recycle(parent, value, unset)
	posts.Recycle([]User{{}})
	posts.Recycle([]any{1}...)
	posts.For((*User)(unsafe.Pointer(&struct{}{})))
}

// storedAs converts a type parameter's literal, whose fields the analyzer
// doesn't read, to a model. The oracle doesn't run it.
func storedAs[T ~struct{ ID int64 }]() {
	posts.For(keyed(T{}))
}
