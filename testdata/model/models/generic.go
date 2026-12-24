package models

import "context"

// GenericCreating has a method named as a hook, with a parameter of its type parameter.
type GenericCreating struct {
	ID   int64
	Name string
}

func (*GenericCreating) Creating[T any](T) {}

// GenericDeleting has one whose types can be told.
type GenericDeleting struct {
	ID   int64
	Name string
}

func (*GenericDeleting) Deleting[T any](context.Context) error { return nil }

// GenericNames has the methods that name a table and the column of a route, which the
// framework doesn't call. The route's isn't one of its columns.
type GenericNames struct {
	ID   int64
	Name string
}

func (GenericNames) TableName[T any]() string { return "others" }

func (GenericNames) RouteKeyName[T any]() string { return "slug" }
