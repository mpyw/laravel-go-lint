// Package models holds the models of the application.
package models

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
)

// User logs in by its handle, and has no column email or id.
type User struct {
	ID            int64  `db:"user_id" json:"id"`
	Handle        string `json:"handle"`
	Password      string `json:"-"`
	RememberToken string `json:"-"`
}

// AuthIdentifier is the key.
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

// AuthPassword is the hash.
func (u User) AuthPassword() string { return u.Password }

// AuthRememberToken is the token.
func (u User) AuthRememberToken() string { return u.RememberToken }

// Users finds users where auth.ModelUsers reads a column that they lack.
type Users struct{ auth.ModelUsers[User] }

// FindByEmail finds nobody, since no address is stored.
func (Users) FindByEmail(context.Context, string) (*User, error) { return nil, nil }

// UpdateRememberToken keeps nothing.
func (Users) UpdateRememberToken(context.Context, *User, string) error { return nil }
