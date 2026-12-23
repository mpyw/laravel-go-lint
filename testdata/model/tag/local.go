package tag

import "go.laravel.com/model"

// Locals are the cases of a model declared in a function, whose name is as any
// other's.
var Locals = []func(){
	func() {
		type kind struct{ ID int64 }
		type post struct {
			ID   int64
			Kind *kind `model:"has_many"` // want `post\.Kind is a has_many relationship, so it's a slice of models, but it's a \*tag\.kind`
		}
		model.Query[post]()
	},
	func() {
		type post struct {
			ID     int64
			Owners []Owner `model:"has_many"`
		}
		model.Query[post]()
	},
}

// LocalUnsure declares a model whose name the framework's messages hold with
// T's type in brackets, as in post[int].
func LocalUnsure[T any]() {
	type post struct {
		ID    int64
		Owner *Owner `model:"has_many"`
	}
	model.Query[post]()
}

// Holder is an interface that a morph_to relationship may hold.
type Holder[T any] interface{ isImageable() }

// HolderUnsure declares models whose mistake names a struct literal in a type
// argument, which reflect prints in a way of its own.
func HolderUnsure() {
	type picture struct {
		ID         int64
		HolderType string
		HolderID   int64
		Holder     Holder[struct{ X int }] `model:"morph_to"`
	}
	type album struct {
		ID       int64
		Pictures []picture `model:"morph_many,name=holder"`
	}
	model.Related[picture](&album{ID: 1}, "pictures")
}
