// Package hidden holds the cases of the jobs and the workflows that hold a model with
// columns that JSON leaves out, such as a password.
package hidden

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/workflow"
)

// A User hides two of its columns.
type User struct {
	ID       int64
	Name     string
	Password string  `json:"-"`
	Token    *string `json:"-"`
	Posts    []Post  `json:",omitzero" model:"has_many"`
}

// A Post is of a user.
type Post struct {
	ID     int64
	UserID int64
}

// Hash gives the password.
func (u User) Hash() string { return u.Password }

// Keys are columns of an Account.
type Keys struct {
	Password string
	Token    *string
}

// An Account hides the columns of a struct that it embeds.
type Account struct {
	ID   int64
	Name string
	Keys `json:"-"`
}

// TableName names the table of the users.
func (Account) TableName() string { return "users" }

// Read are the passwords that the cases read.
var Read []string

func read(password string) { Read = append(Read, password) }

func greet(User) {}

func welcome(Account) {}

// A Case makes a job or a workflow with the user, whose place holds the wants.
type Case struct {
	Make  func(u User) any
	Place any
}

// Cases are the jobs and the workflows. Each reads the password of its user or saves it.
var Cases = []Case{
	{func(u User) any { return Rename{u} }, Rename.Handle},
	{func(u User) any { return &Verify{&u} }, (*Verify).Handle},
	{func(u User) any { return Copied{u} }, Copied.Handle},
	{func(u User) any { return Declared{&u} }, Declared.Handle},
	{func(u User) any { return Based{User: u} }, Based.Handle},
	{func(u User) any { return Counted{u} }, Counted.Handle},
	{func(u User) any { return Greeted{u} }, Greeted.Handle},
	{func(u User) any { return Hashed{u} }, Hashed.Handle},
	{func(u User) any { return Welcomed{Account{ID: u.ID, Name: u.Name}} }, Welcomed.Handle},
	{func(u User) any { return Elsewhere{u} }, Elsewhere.Handle},
	{func(u User) any { return Half{u} }, Half.Handle},
	{func(u User) any { return Loaded{u} }, Loaded.Handle},
	{func(u User) any { return Compared{u, u} }, Compared.Handle},
	{func(u User) any { return Followed{u} }, Followed.Handle},
	{func(u User) any { return Guarded{u} }, Guarded.Handle},
	{func(u User) any { return Onboard{u} }, Onboard.Handle},
	{func(u User) any { return Store{u} }, Store.Handle},

	{func(u User) any { return Tagged{u} }, Tagged.Handle},
	{func(u User) any { return Refreshed{u} }, Refreshed.Handle},
	{func(u User) any { return Filled{u} }, Filled.Handle},
	{func(u User) any { return Updated{u} }, Updated.Handle},
	{func(u User) any { return Found{u.ID} }, Found.Handle},
	{func(u User) any { return Rehashed{Hooked{ID: u.ID}} }, Rehashed.Handle},
	{func(u User) any { return &Wrapped{u} }, (*Wrapped).Handle},
	{func(u User) any { return Sharing{&u} }, Sharing.Handle},
}

// All are the types that the application knows.
var All = []any{
	Rename{}, &Verify{}, Copied{}, Declared{}, Based{}, Counted{}, Greeted{}, Hashed{}, Welcomed{}, Elsewhere{}, Half{}, Loaded{}, Compared{}, Followed{}, Guarded{}, Onboard{}, Store{},
	Tagged{}, Refreshed{}, Filled{}, Updated{}, Found{}, Rehashed{}, &Wrapped{}, Sharing{}, Failing{}, Done{},
}

// Rename saves its user.
type Rename struct{ User User }

// Handle runs the job.
func (j Rename) Handle(ctx context.Context) error {
	j.User.Name = "Ada"

	return model.Save(ctx, &j.User) // want `^model\.Save empties password and token in the row, since the queue stores User as JSON, without Password and Token \(json:"-"\): tag User with queue:"model", which reads the row again$`
}

// Verify reads the password of its user. It is a pointer.
type Verify struct{ User *User }

// Handle runs the job.
func (j *Verify) Handle(context.Context) error {
	if j.User == nil {
		return nil
	}
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\): tag User with queue:"model", which reads the row again$`

	return nil
}

// Copied saves a copy of its user.
type Copied struct{ User User }

// Handle runs the job.
func (j Copied) Handle(ctx context.Context) error {
	user := j.User
	user.Name = "Ada"

	return model.Save(ctx, &user) // want `^model\.Save empties password and token in the row, since the queue stores User as JSON, without Password and Token \(json:"-"\): tag User with queue:"model", which reads the row again$`
}

// Declared saves a copy that another declaration makes.
type Declared struct{ User *User }

// Handle runs the job.
func (j Declared) Handle(ctx context.Context) error {
	var user, again = *j.User, *j.User
	read(again.Password) // want `^again\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\): tag User with queue:"model", which reads the row again$`

	return model.Save(ctx, (&user))
}

// Base is embedded.
type Base struct{ Tenant int64 }

// Based can't have the tag, since it embeds a struct.
type Based struct {
	Base
	User User
}

// Handle runs the job.
func (j Based) Handle(context.Context) error {
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)$`

	return nil
}

// Counted reads the posts of its user, which the tag would leave out.
type Counted struct{ User User }

// Handle runs the job.
func (j Counted) Handle(context.Context) error {
	if len(j.User.Posts) == 0 {
		read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)$`
	}

	return nil
}

// Greeted gives its user to a function that may read the posts.
type Greeted struct{ User User }

// Handle runs the job.
func (j Greeted) Handle(context.Context) error {
	greet(j.User)
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)$`

	return nil
}

// Hashed calls a method of its user, and one of its own.
type Hashed struct{ User User }

// Handle runs the job.
func (j Hashed) Handle(context.Context) error {
	_, _ = j.User.Hash(), j.name()
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)$`

	return nil
}

func (j Hashed) name() string { return j.User.Name }

// Welcomed gives its account, which has no relationship, to a function.
type Welcomed struct{ Account Account }

// Handle runs the job.
func (j Welcomed) Handle(context.Context) error {
	welcome(j.Account)
	read(j.Account.Password) // want `^j\.Account\.Password is always empty here, since the queue stores Account as JSON, without Keys \(json:"-"\): tag Account with queue:"model", which reads the row again$`

	return nil
}

// Elsewhere may save its user in another database, which the tag doesn't read.
type Elsewhere struct{ User User }

// Handle runs the job.
func (j Elsewhere) Handle(ctx context.Context) error {
	if j.User.ID < 0 {
		ctx = db.Connection(ctx, "archive")
	}
	j.User.Name = "Ada"

	return model.Save(ctx, &j.User) // want `^model\.Save empties password and token in the row, since the queue stores User as JSON, without Password and Token \(json:"-"\)$`
}

// Half sets one of the two columns.
type Half struct{ User User }

// Handle runs the job.
func (j Half) Handle(ctx context.Context) error {
	j.User.Password = "new"

	return model.Save(ctx, &j.User) // want `^model\.Save empties token in the row, since the queue stores User as JSON, without Token \(json:"-"\): tag User with queue:"model", which reads the row again`
}

// Loaded loads the posts of its user, which changes no column.
type Loaded struct{ User User }

// Handle runs the job.
func (j Loaded) Handle(ctx context.Context) error {
	if err := model.Load(ctx, &j.User, "posts"); err != nil {
		return err
	}

	return model.Save(ctx, &j.User) // want `^model\.Save empties password and token in the row, since the queue stores User as JSON, without Password and Token \(json:"-"\)$`
}

// Compared holds one user at two times, which the tag would read as one.
type Compared struct{ Before, After User }

// Handle runs the job.
func (j Compared) Handle(context.Context) error {
	if j.Before.Name == j.After.Name {
		read(j.Before.Password) // want `^j\.Before\.Password is always empty here, since the queue stores Before as JSON, without Password \(json:"-"\)$`
	}

	return nil
}

// Followed reads the posts of its user in another method.
type Followed struct{ User User }

// Handle runs the job.
func (j Followed) Handle(context.Context) error {
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)$`

	return nil
}

// Failed is told of a failure.
func (j Followed) Failed(_ context.Context, err error) error {
	if len(j.User.Posts) == 0 {
		return nil
	}

	return err
}

// refresh is a middleware that reads the row of a user.
func refresh(u *User) []queue.Middleware {
	return []queue.Middleware{func(ctx context.Context, next func(ctx context.Context) error) error {
		if err := model.Refresh(ctx, u); err != nil {
			return err
		}

		return next(ctx)
	}}
}

// Guarded has a middleware that fills a copy of its user.
type Guarded struct{ User User }

// Middleware gives it.
func (j Guarded) Middleware() []queue.Middleware { return refresh(&j.User) }

// Handle runs the job.
func (j Guarded) Handle(context.Context) error {
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)`

	return nil
}

// Wrapped is a pointer, whose middleware fills its user.
type Wrapped struct{ User User }

// Middleware gives it.
func (j *Wrapped) Middleware() []queue.Middleware { return refresh(&j.User) }

// Handle runs the job.
func (j *Wrapped) Handle(context.Context) error {
	read(j.User.Password)

	return nil
}

// Sharing has a pointer to its user, which its middleware fills.
type Sharing struct{ User *User }

// Middleware gives it.
func (j Sharing) Middleware() []queue.Middleware { return refresh(j.User) }

// Handle runs the job.
func (j Sharing) Handle(context.Context) error {
	read(j.User.Password)

	return nil
}

// Rehashed saves a user whose hook sets the password, which Save reads back.
type Rehashed struct{ User Hooked }

// Handle runs the job.
func (j Rehashed) Handle(ctx context.Context) error {
	if err := model.Save(ctx, &j.User); err != nil {
		return err
	}
	read(j.User.Password)

	return nil
}

// Onboard is a workflow.
type Onboard struct{ User User }

// Handle runs the workflow.
func (w Onboard) Handle(run *workflow.Run) error {
	read(w.User.Password) // want `^w\.User\.Password is always empty here, since the run stores User as JSON, without Password \(json:"-"\): give the workflow the ID of the User, and read the model in each step that needs it$`

	return nil
}

// Store is a workflow that saves what it was started with.
type Store struct{ User User }

// Handle runs the workflow.
func (w Store) Handle(run *workflow.Run) error {
	return model.Save(run, &w.User) // want `^model\.Save empties password and token in the row, since the run stores User as JSON, without Password and Token \(json:"-"\)$`
}

// Tagged is stored with the ID of its user.
type Tagged struct {
	User User `queue:"model"`
}

// Handle runs the job.
func (j Tagged) Handle(ctx context.Context) error {
	read(j.User.Password)

	return model.Save(ctx, &j.User)
}

// Refreshed reads the row of its user.
type Refreshed struct{ User User }

// Handle runs the job.
func (j Refreshed) Handle(ctx context.Context) error {
	if err := model.Refresh(ctx, &j.User); err != nil {
		return err
	}
	read(j.User.Password)

	return model.Save(ctx, &j.User)
}

// Filled sets both columns.
type Filled struct{ User User }

// Handle runs the job.
func (j Filled) Handle(ctx context.Context) error {
	token := "new"
	j.User.Password, j.User.Token = "new", &token
	read(j.User.Password)
	if err := model.Save(ctx, &j.User); err != nil {
		return err
	}
	read(j.User.Password)

	return nil
}

// Updated writes one column.
type Updated struct{ User User }

// Handle runs the job.
func (j Updated) Handle(ctx context.Context) error {
	return model.Update(ctx, &j.User, db.Values{"name": "Ada"})
}

// Found has the ID.
type Found struct{ UserID int64 }

// Handle runs the job.
func (j Found) Handle(ctx context.Context) error {
	user, err := model.Find[User](ctx, j.UserID)
	if err != nil {
		return err
	}
	read(user.Password)

	return model.Save(ctx, &user)
}

// Failing reads the password once it has failed.
type Failing struct{ User User }

// Handle runs the job.
func (Failing) Handle(context.Context) error { return queue.Fail(context.Canceled) }

// Failed is told of it.
func (j Failing) Failed(_ context.Context, _ error) error {
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\): tag User with queue:"model", which reads the row again`

	return nil
}

// Done runs when a batch has ended.
type Done struct{ User User }

// Finally runs the callback.
func (j Done) Finally(context.Context) error {
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\): tag User with queue:"model", which reads the row again`

	return nil
}
