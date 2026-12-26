package hidden

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// Unlisted is one that nothing says is a job.
type Unlisted struct{ User User }

// Handle runs the job.
func (j Unlisted) Handle(context.Context) error {
	read(j.User.Password)

	return nil
}

// An Embedder has the Handle method of a job in it.
type Embedder struct{ Unlisted }

// A Borrowed has that of a job of another package.
type Borrowed struct {
	shared.Import
	User User
}

// A Nameless names no receiver, and a Blank one that nothing can read.
type (
	Nameless struct{ User User }
	Blank    struct{ User User }
)

// Handle runs the job.
func (Nameless) Handle(context.Context) error { return nil }

// Handle runs the job.
func (_ Blank) Handle(context.Context) error { return nil }

// Misfit has a Handle method that the queue can't call.
type Misfit struct{ User User }

// Handle does nothing for the queue.
func (j Misfit) Handle() { read(j.User.Password) }

// Unkeyed has an ID that is no column.
type (
	Unkeyed struct{ User Loose }
	Loose   struct {
		ID       int64  `db:"-"`
		Password string `json:"-"`
	}
)

// Handle runs the job.
func (j Unkeyed) Handle(context.Context) error {
	read(j.User.Password)

	return nil
}

// Own encodes itself.
type Own struct{ User User }

// MarshalJSON writes nothing of the user.
func (Own) MarshalJSON() ([]byte, error) { return []byte("{}"), nil }

// Handle runs the job.
func (j Own) Handle(context.Context) error {
	read(j.User.Password)

	return nil
}

// Refused can't be encoded, which has a report where it is dispatched.
type Refused struct {
	User User
	Wait time.Duration
}

// Handle runs the job.
func (j Refused) Handle(context.Context) error {
	read(j.User.Password)

	return nil
}

// Number is no struct.
type Number int

// Handle runs the job.
func (Number) Handle(context.Context) error { return nil }

// Text encodes itself.
type Text struct {
	ID       int64
	Password string `json:"-"`
}

// MarshalJSON writes the password.
func (t Text) MarshalJSON() ([]byte, error) { return []byte(`"` + t.Password + `"`), nil }

// UnmarshalJSON reads it.
func (t *Text) UnmarshalJSON(b []byte) error { t.Password = string(b); return nil }

// Plain is no model.
type Plain struct {
	Password string `json:"-"`
}

// Fields has fields that hold no model as JSON.
type Fields struct {
	Unexported Plain
	Hidden     User `json:"-"`
	user       User
	Text       Text
	Plain      Plain
	Names      []string
}

// Handle runs the job.
func (j Fields) Handle(context.Context) error {
	read(j.Hidden.Password)
	read(j.user.Password)
	read(j.Text.Password)
	read(j.Plain.Password)

	return nil
}

// These may be filled by other code.
type (
	Given     struct{ User User }
	Shared    struct{ User *User }
	Whole     struct{ User User }
	Pointing  struct{ User User }
	Method    struct{ User User }
	Job       struct{ User User }
	Kept      struct{ User *User }
	Called    struct{ User *User }
	Replaced  struct{ User User }
	Assigned  struct{ User *User }
	Scanned   struct{ User User }
	Range     struct{ User User }
	Copies    struct{ User User }
	Again     struct{ User User }
	Converted struct{ User User }
	Made      struct{ User User }
	Member    struct{ User Member2 }
)

func fill(u *User) {}

func (u *User) fill() {}

func (j *Job) fill() {}

func (j Called) fill() {}

// Handle runs the job.
func (j Given) Handle(context.Context) error {
	fill(&j.User)
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Shared) Handle(context.Context) error {
	fill(j.User)
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Whole) Handle(context.Context) error {
	j = Whole{}
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Pointing) Handle(context.Context) error {
	user := &j.User
	fill(user)
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Method) Handle(context.Context) error {
	j.User.fill()
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Job) Handle(context.Context) error {
	j.fill()
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Kept) Handle(context.Context) error {
	user := j.User
	fill(user)
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Called) Handle(context.Context) error {
	j.fill()
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Replaced) Handle(context.Context) error {
	j.User = User{}
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Assigned) Handle(context.Context) error {
	*j.User = User{}
	read(j.User.Password)

	return nil
}

func scan(*string) {}

// Handle runs the job.
func (j Scanned) Handle(ctx context.Context) error {
	scan(&j.User.Password)
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Range) Handle(context.Context) error {
	for _, j.User.Password = range []string{"a"} {
		read(j.User.Password)
	}

	return nil
}

// Handle runs the job.
func (j Copies) Handle(context.Context) error {
	user := j.User
	fill(&user)
	read(user.Password)

	return nil
}

// Handle runs the job.
func (j Again) Handle(context.Context) error {
	var user User
	user = j.User
	read(user.Password)

	return nil
}

// Handle runs the job.
func (j Converted) Handle(ctx context.Context) error {
	type pointer *User
	_ = pointer(&j.User)
	read(j.User.Password)

	return nil
}

// Handle runs the job.
func (j Made) Handle(ctx context.Context) error {
	j.User.Password = "a"
	user := j.User
	read(user.Password)

	return nil
}

// Profile holds more columns in a struct of its own, and Lock a value of its own type.
type (
	Profile struct {
		Secret string
		Count  int
		Codes  [2]string
		Lock   Lock
	}
	Lock struct{ Open bool }
	// Member2 hides the columns of its profile.
	Member2 struct {
		ID      int64
		Profile `json:"-"`
		Extra   Profile `db:",embed" json:"-"`
	}
)

// Set opens the lock.
func (l *Lock) Set() { l.Open = true }

// String gives nothing.
func (Lock) String() string { return "" }

// Handle runs the job.
func (j Member) Handle(context.Context) error {
	j.User.Profile = Profile{}
	j.User.Extra.Codes[0] = "a"
	j.User.Extra.Lock.Set()
	j.User.Extra.Secret += "a"
	(j.User).Extra.Count++
	read(j.User.Secret + j.User.Extra.Codes[0] + j.User.Extra.Secret)

	return nil
}

// Opened sets a column with a method of it.
type Opened struct{ User Member2 }

// Handle runs the job.
func (j Opened) Handle(context.Context) error {
	j.User.Extra.Lock.Set()
	read(j.User.Extra.Lock.String())

	return nil
}

// Coded reads parts of columns.
type Coded struct{ User Member2 }

// Handle runs the job.
func (j Coded) Handle(context.Context) error {
	codes := map[string]string{}
	read(codes[j.User.Extra.Secret]) // want `^j\.User\.Extra\.Secret is always empty here, since the queue stores User as JSON, without Extra \(json:"-"\): tag User with queue:"model", which reads the row again`
	read(j.User.Extra.Lock.String() + j.User.Codes[0])

	return nil
}

// Linked has a model whose hidden columns are in a struct that a pointer embeds.
type (
	Linked struct{ User Pointed }

	Pointed struct {
		ID    int64
		*Keys `json:"-"`
	}
)

// Handle runs the job.
func (j Linked) Handle(context.Context) error {
	if j.User.Keys != nil {
		read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Keys \(json:"-"\): tag User with queue:"model", which reads the row again`
	}

	return nil
}

// These have hidden columns that Save doesn't empty.
type (
	Stamped struct {
		ID        int64
		Name      string
		CreatedAt time.Time  `json:"-"`
		UpdatedAt time.Time  `json:"-"`
		DeletedAt *time.Time `json:"-"`
	}
	Keyless struct {
		ID       int64  `json:"-"`
		Password string `json:"-"`
	}
	Hooked struct {
		ID       int64
		Password string `json:"-"`
	}
	Stamps struct {
		Stamped Stamped
		Keyless Keyless
		Hooked  Hooked
	}
)

// TableName names the table of the users.
func (Hooked) TableName() string { return "users" }

// Updating sets the password.
func (h *Hooked) Updating(_ context.Context, values db.Values) error {
	values["password"] = "new"

	return nil
}

// Handle runs the job.
func (j Stamps) Handle(ctx context.Context) error {
	if err := model.Save(ctx, &j.Stamped); err != nil {
		return err
	}
	if err := model.Save(ctx, &j.Keyless); err != nil {
		return err
	}

	return model.Save(ctx, &j.Hooked)
}

// Touched reads the times that Save reads back, in the model and in a copy of it.
type Touched struct{ Doc Stamped }

// Handle runs the job.
func (j Touched) Handle(ctx context.Context) error {
	if err := model.Save(ctx, &j.Doc); err != nil {
		return err
	}
	doc := j.Doc
	read(j.Doc.UpdatedAt.String() + doc.CreatedAt.String())

	return model.Save(ctx, &j.Doc)
}

// Early reads one before it saves.
type Early struct{ Doc Stamped }

// Handle runs the job.
func (j Early) Handle(ctx context.Context) error {
	read(j.Doc.UpdatedAt.String()) // want `^j\.Doc\.UpdatedAt is always empty here, since the queue stores Doc as JSON, without UpdatedAt \(json:"-"\): tag Doc with queue:"model", which reads the row again`

	return model.Save(ctx, &j.Doc)
}

// Helper has a method of its own that is named as a callback's.
type Helper struct{ User User }

// Handle runs the job.
func (j Helper) Handle(ctx context.Context) error {
	if err := model.Refresh(ctx, &j.User); err != nil {
		return err
	}

	return j.Finally(ctx)
}

// Finally reads the row's password.
func (j Helper) Finally(context.Context) error {
	read(j.User.Password)

	return nil
}

// Elsewhere2 uses another connection in a method that isn't the one with the report.
type Elsewhere2 struct{ User User }

// Handle runs the job.
func (j Elsewhere2) Handle(context.Context) error {
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)$`

	return nil
}

// Failed is told of a failure.
func (Elsewhere2) Failed(ctx context.Context, _ error) error {
	return model.Delete(db.Connection(ctx, "archive"), &User{ID: 1})
}

// Moved is a workflow with one user at two times.
type Moved struct {
	Before User
	Others []User
}

// Handle runs the workflow.
func (w Moved) Handle(*workflow.Run) error {
	read(w.Before.Password) // want `^w\.Before\.Password is always empty here, since the run stores Before as JSON, without Password \(json:"-"\)$`

	return nil
}

// Several has models in a slice, and a copy of itself.
type Several struct{ Users []User }

// Handle runs the job.
func (j Several) Handle(context.Context) error {
	for _, user := range j.Users {
		read(user.Password)
	}

	return nil
}

// Whole2 gives itself to a function, which gets a copy.
type Whole2 struct{ User User }

func job(Whole2) {}

// Handle runs the job.
func (j Whole2) Handle(context.Context) error {
	job(j)
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\)$`

	return nil
}

// A Generic holds no value of its type parameter.
type Generic[T any] struct{ User User }

// Handle runs the job.
func (j Generic[T]) Handle(context.Context) error {
	read(j.User.Password) // want `^j\.User\.Password is always empty here, since the queue stores User as JSON, without Password \(json:"-"\): tag User with queue:"model", which reads the row again`

	return nil
}

// Uncertain are the jobs that have no report, but for a few.
var Uncertain = []any{
	Misfit{}, Unkeyed{}, Embedder{}, Borrowed{}, Nameless{}, Blank{}, Own{}, Refused{}, Number(0), Fields{}, Given{}, Shared{}, Whole{}, Pointing{}, Method{}, Job{}, Kept{}, Called{},
	Replaced{}, Assigned{}, Scanned{}, Range{}, Copies{}, Again{}, Converted{}, Made{}, Member{}, Opened{}, Touched{}, Early{}, Helper{}, Elsewhere2{}, Moved{}, Coded{}, Linked{}, Stamps{}, Several{}, Whole2{}, Generic[int]{},
	shared.Import{}, User{}, 1, Rename{},
}
