// Package fetched holds the models that the cache holds, whose hidden columns JSON
// leaves out.
package fetched

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// A User hides its password.
type User struct {
	ID       int64
	Name     string
	Password string `json:"-"`
}

// A Profile hides nothing.
type Profile struct {
	ID   int64
	Name string
}

// TableName names the table of the users.
func (Profile) TableName() string { return "users" }

// A Hooked writes its password as it is saved.
type Hooked struct {
	ID       int64
	Name     string
	Password string `json:"-"`
}

// TableName names the table of the users.
func (Hooked) TableName() string { return "users" }

// Updating writes the password.
func (h *Hooked) Updating(_ context.Context, values db.Values) error {
	values["password"] = "hash"
	return nil
}

// Read are the passwords that the cases read.
var Read []string

func read(password string) { Read = append(Read, password) }

func greet(User)     {}
func change(u *User) { u.Password = "hash" }
func show(Profile)   {}

func find(ctx context.Context) (User, error) { return model.Find[User](ctx, 1) }

func pointer(ctx context.Context) (*User, error) {
	u, err := find(ctx)
	return &u, err
}

var forever = time.Hour

// Cases read the password of a model of the cache, or save it. Each case is called
// twice, so the second call finds the model in the cache.
var Cases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "a", time.Hour, find)
		if err != nil {
			return err
		}
		read(user.Password) // want `user\.Password is empty when user comes from the cache, since it is stored there as JSON, without Password \(json:"-"\): cache the ID, and find the model by it$`
		return nil
	},
	func(ctx context.Context) error {
		user, err := cache.Flexible(ctx, "b", time.Minute, forever, find)
		if err != nil {
			return err
		}
		user.Name = "other"
		return model.Save(ctx, &user) // want `model\.Save empties password in the row when user comes from the cache, since it is stored there as JSON, without Password \(json:"-"\): cache the ID, and find the model by it$`
	},
	func(ctx context.Context) error {
		user, err := cache.Use("memory").Remember(ctx, "c", time.Hour, pointer)
		if err != nil {
			return err
		}
		read(user.Password) // want `user\.Password is empty when user comes from the cache, since it is stored there as JSON, without Password \(json:"-"\): cache the ID, and find the model by it`
		return nil
	},
	func(ctx context.Context) error {
		if err := cache.Put(ctx, "d", User{ID: 1, Name: "one", Password: "hash"}, time.Hour); err != nil {
			return err
		}
		user, _, err := cache.Get[User](ctx, "d")
		if err != nil {
			return err
		}
		copied := user
		read(copied.Password) // want `copied\.Password is empty when user comes from the cache, since it is stored there as JSON, without Password \(json:"-"\): cache the ID, and find the model by it`
		return nil
	},
	func(ctx context.Context) error {
		if err := cache.Put(ctx, "e", User{ID: 1, Name: "one", Password: "hash"}, time.Hour); err != nil {
			return err
		}
		user, _, err := cache.From(ctx).Pull[*User](ctx, "e")
		if err != nil || user == nil {
			return err
		}
		return model.Save(ctx, user) // want `model\.Save empties password in the row when user comes from the cache, since it is stored there as JSON, without Password \(json:"-"\): cache the ID, and find the model by it`
	},
}

// Declared reads the password in a function of the package.
func Declared(ctx context.Context) error {
	user, err := cache.Remember(ctx, "p", time.Hour, find)
	if err != nil {
		return err
	}
	read(user.Password) // want `user\.Password is empty when user comes from the cache, since it is stored there as JSON, without Password \(json:"-"\): cache the ID, and find the model by it`
	return nil
}

// Right give the model whole, or need no hidden column of it.
var Right = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "f", time.Hour, find)
		if err != nil {
			return err
		}
		greet(user)
		return nil
	},
	// The password is set before it is saved.
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "g", time.Hour, find)
		if err != nil {
			return err
		}
		user.Password = "hash"
		if err := model.Save(ctx, &user); err != nil {
			return err
		}
		read(user.Password)
		return nil
	},
	// The model is read from the database again.
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "h", time.Hour, find)
		if err != nil {
			return err
		}
		user, err = model.Find[User](ctx, user.ID)
		if err != nil {
			return err
		}
		read(user.Password)
		return nil
	},
	// The cache holds nothing that lasts no time.
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "i", 0, find)
		if err != nil {
			return err
		}
		read(user.Password)
		return nil
	},
	// Other code may fill the model.
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "j", time.Hour, find)
		if err != nil {
			return err
		}
		change(&user)
		read(user.Password)
		return nil
	},
	// A model without a hidden column, and one whose hook sets it.
	func(ctx context.Context) error {
		profile, err := cache.Remember(ctx, "k", time.Hour, func(ctx context.Context) (Profile, error) {
			return model.Find[Profile](ctx, 1)
		})
		if err != nil {
			return err
		}
		show(profile)
		return model.Save(ctx, &profile)
	},
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "l", time.Hour, func(ctx context.Context) (Hooked, error) {
			return model.Find[Hooked](ctx, 1)
		})
		if err != nil {
			return err
		}
		return model.Save(ctx, &user)
	},
	// The value is no model.
	func(ctx context.Context) error {
		name, err := cache.Remember(ctx, "m", time.Hour, func(context.Context) (string, error) { return "one", nil })
		read(name)
		return err
	},
	// A function that a variable holds isn't one of the cache.
	func(ctx context.Context) error {
		remember := find
		user, err := remember(ctx)
		if err != nil {
			return err
		}
		read(user.Password)
		return nil
	},
	// The model is found by the ID that the cache holds.
	func(ctx context.Context) error {
		id, err := cache.Remember(ctx, "o", time.Hour, func(context.Context) (int64, error) { return 1, nil })
		if err != nil {
			return err
		}
		user, err := model.Find[User](ctx, id)
		if err != nil {
			return err
		}
		read(user.Password)
		return nil
	},
	// No variable holds the model.
	func(ctx context.Context) error {
		_, err := cache.Remember(ctx, "r", time.Hour, find)
		return err
	},
}

// Unsure lose the column too. The analyzer reads no variable that another statement
// declares, and nothing that comes after a save.
var Unsure = []func(ctx context.Context) error{
	// The variable is there already.
	func(ctx context.Context) error {
		var user User
		var err error
		user, err = cache.Remember(ctx, "n", time.Hour, find)
		if err != nil {
			return err
		}
		read(user.Password)
		return nil
	},
	// The name is there already.
	func(ctx context.Context) error {
		user := User{}
		user, err := cache.Remember(ctx, "s", time.Hour, find)
		read(user.Password)
		return err
	},
	// A copy of the row that was saved.
	func(ctx context.Context) error {
		user, err := cache.Remember(ctx, "q", time.Hour, func(ctx context.Context) (Hooked, error) {
			return model.Find[Hooked](ctx, 1)
		})
		if err != nil {
			return err
		}
		if err := model.Save(ctx, &user); err != nil {
			return err
		}
		saved := user
		read(saved.Password)
		return nil
	},
}
