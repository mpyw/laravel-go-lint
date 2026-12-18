package models

import "go.laravel.com/model"

// The models in this file embed the framework's base struct, model.Model.
// Its fields are unexported, so it adds no column and no relationship,
// however a model reaches it.

// Article embeds model.Model by value, as the framework asks.
type Article struct {
	model.Model
	ID     int64
	UserID int64
	Title  string
	User   *User `model:"belongs_to"`
}

// Draft embeds model.Model by pointer. The framework keeps no state in
// it, but reads the model all the same.
type Draft struct {
	*model.Model
	ID        int64
	ArticleID int64
	Article   *Article `model:"belongs_to"`
}

// Stamped is a user's own base struct, which embeds model.Model.
type Stamped struct {
	model.Model
	CreatedBy string
}

// Memo reaches model.Model through Stamped.
type Memo struct {
	Stamped
	ID   int64
	Body string
}

// Twice embeds model.Model beside Stamped, so it reaches model.Model twice.
type Twice struct {
	model.Model
	Stamped
	ID int64
}

// BaseJoin holds a join row, but model.Model is a third field.
type BaseJoin struct {
	model.Model
	Role
	Join Membership `model:"join"`
}
