package example239

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	fixtures "example.com/app/auth/column"
)

type (
	Member   = fixtures.Member
	Accounts = fixtures.Accounts
)

type Team struct{ ID, OwnerID int64 }

type Signup struct{ Email, Password string }

type Account struct {
	ID       int64
	Email    string
	Password string `json:"-"`
}

func (a Account) AuthIdentifier() string    { return "" }
func (a Account) AuthPassword() string      { return a.Password }
func (a Account) AuthRememberToken() string { return "" }

func prepare(*Account) {}

type Join struct{ Email, Password string }

func (f *Join) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

type Imported struct{ PasswordHash string }

type Profile struct {
	ID             int64
	Name, Password string
}

func (p Profile) AuthIdentifier() string    { return "" }
func (p Profile) AuthPassword() string      { return p.Password }
func (p Profile) AuthRememberToken() string { return "" }

func find(*web.Request) *Profile { return nil }

func prepareProfile(*Profile) {}

func UpdateTeam(team *Team) auth.Ability[Member] {
	return func(_ context.Context, member *Member) error {
		return auth.Allow(member.ID == team.OwnerID)
	}
}

var (
	ctx    context.Context
	team   *Team
	member *Member
	login  string
	column string
	_      laravel.UserProvider
	_      auth.Users[Member] = Accounts{}
	_      = strconv.Itoa
	_      = sql.ErrNoRows
	_      = errors.Is
	_      *routing.Channels
	_      *web.Request
	_      model.Model
	_      = fmt.Sprint
	_      = hash.Check
	_      = strings.HasPrefix
	_      = social.GitHub
	_      = crypt.AES256CBC
	_      = os.Getenv
)

type Customer struct {
	ID       int64
	Password string
}

func (c *Customer) AuthIdentifier() string {
	return strconv.FormatInt(c.ID, 10)
}
func (c *Customer) AuthPassword() string      { return c.Password }
func (c *Customer) AuthRememberToken() string { return "" }

func _(r *web.Request, channel *routing.Channels) {
customer := r.User[Customer]()
_ = customer
}
