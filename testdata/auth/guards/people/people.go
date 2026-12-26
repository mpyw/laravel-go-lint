// Package people has the user types of the cases of authconfig.
package people

// A User can be logged in.
type User struct {
	ID    int64
	Email string
}

func (User) AuthIdentifier() string    { return "1" }
func (User) AuthPassword() string      { return "" }
func (User) AuthRememberToken() string { return "" }

// An Admin can be logged in too.
type Admin struct {
	ID    int64
	Email string
}

func (Admin) AuthIdentifier() string    { return "1" }
func (Admin) AuthPassword() string      { return "" }
func (Admin) AuthRememberToken() string { return "" }
