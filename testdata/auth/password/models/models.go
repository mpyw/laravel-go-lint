// Package models holds the users that the cases log in.
package models

import (
	"context"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
)

// User is a user as the starter application has it.
type User struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Password      string  `json:"password"`
	RememberToken *string `json:"remember_token"`
}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// Hidden is a user whose secrets no response holds.
type Hidden struct {
	ID            int64   `json:"id"`
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
}

// TableName is that of the users.
func (Hidden) TableName() string { return "users" }

func (u Hidden) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u Hidden) AuthPassword() string   { return u.Password }

func (u Hidden) AuthRememberToken() string {
	if u.RememberToken != nil {
		return *u.RememberToken
	}

	return ""
}

// Pointed is a user with a password that may be NULL.
type Pointed struct {
	ID       int64   `json:"-"`
	Password *string `json:"password"`
}

func (u Pointed) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

func (u Pointed) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u Pointed) AuthRememberToken() string { return "" }

// Member embeds the columns that sign in.
type Member struct {
	Credentials
	Name string `json:"name"`
}

// Credentials are the columns that sign in.
type Credentials struct {
	ID       int64
	Password string
}

func (c Credentials) AuthIdentifier() string    { return strconv.FormatInt(c.ID, 10) }
func (c Credentials) AuthPassword() string      { return c.Password }
func (c Credentials) AuthRememberToken() string { return "" }

// Hooked hashes its password as it is created.
type Hooked struct {
	ID       int64
	Password string
}

func (u Hooked) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u Hooked) AuthPassword() string      { return u.Password }
func (u Hooked) AuthRememberToken() string { return "" }

func (u *Hooked) Creating(ctx context.Context) error {
	hashed, err := hash.Make(ctx, u.Password)
	u.Password = hashed

	return err
}

// Rehashed hashes its password as it is updated.
type Rehashed struct {
	ID       int64
	Password string
}

func (u Rehashed) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u Rehashed) AuthPassword() string      { return u.Password }
func (u Rehashed) AuthRememberToken() string { return "" }

func (u *Rehashed) Updating(context.Context, db.Values) error { return nil }

// Secret hashes in the Value of its own type.
type Secret string

// Typed keeps a password of a type of its own.
type Typed struct {
	ID       int64
	Password Secret
}

func (u Typed) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u Typed) AuthPassword() string      { return string(u.Password) }
func (u Typed) AuthRememberToken() string { return "" }

// Token signs in with a token, and has no password.
type Token struct {
	ID       int64  `json:"id"`
	Password string `json:"password"`
}

func (u Token) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u Token) AuthPassword() string      { return "" }
func (u Token) AuthRememberToken() string { return "" }

// Prefixed gives more than its field.
type Prefixed struct {
	ID       int64
	Password string
}

func (u Prefixed) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u Prefixed) AuthPassword() string      { return "$2a$" + u.Password }
func (u Prefixed) AuthRememberToken() string { return "" }

// Plain has a password, and is no user that auth logs in.
type Plain struct {
	ID       int64
	Password string
}

// Marshaled writes its own JSON.
type Marshaled struct{ User }

// TableName is that of the users.
func (Marshaled) TableName() string { return "users" }

func (Marshaled) MarshalJSON() ([]byte, error) { return []byte("{}"), nil }

// Unexported keeps its password out of its JSON.
type Unexported struct {
	model.Model
	password string
}

func (u Unexported) AuthIdentifier() string    { return "" }
func (u Unexported) AuthPassword() string      { return u.password }
func (u Unexported) AuthRememberToken() string { return "" }

// Post is a model with a relationship to its author.
type Post struct {
	ID       int64 `json:"id"`
	AuthorID int64 `json:"author_id"`
	Author   *User `json:"author" model:"belongs_to"`
}

// Linked embeds a pointer to the columns that sign in.
type Linked struct {
	*Credentials
}

// Chained embeds a pointer to a user that embeds one.
type Chained struct {
	*Linked
}

// Numbered has an ID that isn't a string.
type Numbered struct {
	Password string
}

func (u Numbered) AuthIdentifier() int       { return 0 }
func (u Numbered) AuthPassword() string      { return u.Password }
func (u Numbered) AuthRememberToken() string { return "" }

// Tree holds itself.
type Tree struct {
	Children []Tree
	Owners   [2]User
	ByName   map[string]User
}

// Forget empties the password of a user.
func (u *User) Forget() { u.Password = "" }

// Hide empties each secret of a user, one by another method.
func (u *User) Hide() {
	u.Forget()
	u.RememberToken = nil
}

// Public gives the user without its secrets.
func (u User) Public() User {
	u.Password, u.RememberToken = "", nil

	return u
}

// Named tells whether the user has a name.
func (u User) Named() bool { return u.Name != "" }

// Rename sets the name of a user.
func (u *User) Rename(name string) { u.Name = name }

// Leave empties the password of what a member embeds.
func (m *Member) Leave() { m.Credentials.Password = "" }

// Columnless has a password that no column holds.
type Columnless struct {
	ID       int64
	Password string `db:"-"`
}

// TableName is that of the users.
func (Columnless) TableName() string { return "users" }

func (u Columnless) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u Columnless) AuthPassword() string      { return u.Password }
func (u Columnless) AuthRememberToken() string { return "" }

// Ref is another name of a pointer to a user, which its methods take.
type Ref = *User

// Conceal empties each secret of a user.
func (u Ref) Conceal() { u.Password, u.RememberToken = "", nil }

// Veil empties them by another method.
func (u *User) Veil() { u.Conceal() }

// HasPassword tells whether the user may log in with one.
func (u User) HasPassword() bool { return u.Password != "" }

// Greet reads nothing of the user.
func (*User) Greet() {}

// Invited are the users who haven't chosen a password yet.
func Invited() *model.Builder[User] { return model.Query[User]().WhereEq("password", "") }

// WithoutPassword keeps the rows of q that have none.
func WithoutPassword(q *model.Builder[User]) *model.Builder[User] { return q.WhereEq("password", "") }
