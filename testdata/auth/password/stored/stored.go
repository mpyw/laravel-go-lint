// Package stored is the cases of a password that a model stores as a form gave it.
package stored

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
	"example.com/app/auth/password/requests"
)

// A Case stores a user from a request.
type Case func(r *web.Request) error

// Plain are the cases whose user has the password that the request sent.
var Plain = []Case{literal, literalPointer, direct, assigned, saved, bound, into, declared, trimmed, embedded, compared}

func literal(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Email: form.Email, Password: form.Password} // want `^models\.User\.Password is stored as the request sent it, since nothing hashes a password on a write: store what hash\.Make\(r, form\.Password\) returns$`

	return model.Create(r, &user)
}

func literalPointer(r *web.Request) error {
	form, err := r.Bind[requests.Register]()
	if err != nil {
		return err
	}
	user := &models.User{Email: form.Email, Password: (form.Password)} // want `models\.User\.Password is stored as the request sent it, .*store what hash\.Make\(r, form\.Password\) returns`
	if err := model.Create(r, user); err != nil {
		return err
	}

	// What takes the user after the write can't change what was stored.
	welcome(user)

	return nil
}

func welcome(*models.User) {}

func direct(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Email: form.Email, Password: form.Password}) // want `models\.User\.Password is stored as the request sent it`
}

func assigned(r *web.Request) error {
	var user models.User
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user.Email = form.Email
	user.Password = form.Password // want `models\.User\.Password is stored as the request sent it`

	return model.Create(r, &user)
}

func saved(r *web.Request) error {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return err
	}
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user.Password = form.Password // want `models\.User\.Password is stored as the request sent it`

	return model.Save(r, &user)
}

func bound(r *web.Request) error {
	var form requests.Register
	if err := r.BindInto(&form); err != nil {
		return err
	}
	var user = models.User{Email: form.Email, Password: form.Password} // want `models\.User\.Password is stored as the request sent it`

	return model.Create(r, &user)
}

func into(r *web.Request) error {
	form := new(requests.Register)
	if err := r.ValidateInto(form); err != nil {
		return err
	}
	user := models.Pointed{Password: &form.Password} // want `models\.Pointed\.Password is stored as the request sent it, .*store what hash\.Make\(r, form\.Password\) returns`

	return model.Create(r, &user)
}

func declared(r *web.Request) error {
	var form struct {
		Password *string `json:"password"`
	}
	if err := r.ValidateInto(&form); err != nil {
		return err
	}
	user := models.User{Password: *form.Password} // want `models\.User\.Password is stored as the request sent it, .*store what hash\.Make\(r, \*form\.Password\) returns`
	_ = user.Email

	return model.Create(r, &user)
}

func transaction(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return db.Transaction(r, func(ctx context.Context) error {
		return model.Create(ctx, &models.User{Password: form.Password}) // want `models\.User\.Password is stored as the request sent it, .*store what hash\.Make\(ctx, form\.Password\) returns`
	})
}

func trimmed(r *web.Request) error {
	form, err := r.Validate[requests.Trimmed]()
	if err != nil {
		return err
	}
	form.Email = "a@b.c"
	form.Normalize()

	return model.Create(r, &models.User{Email: form.Email, Password: form.Password}) // want `models\.User\.Password is stored as the request sent it`
}

func embedded(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var member models.Member
	member.Password = form.Password // want `models\.Member\.Password is stored as the request sent it`

	return model.Create(r, &member)
}

// Enclosed are cases like Plain whose write is in a function inside the case.
var Enclosed = []Case{transaction}

// Rehashed are the cases that store a hash.
var Rehashed = []Case{hashed, formAgain, modelAgain, setByCall, hooked, updated}

// Hashed are the cases that store a hash, or that the analyzer can't decide.
var Hashed = []Case{hashed, formAgain, modelAgain, setByCall, setByPointer, hooked, rehashed, typed, typedForm, constant, prefixed, plain, fromFunction, formMethod, formOutside, formReassigned, formGiven, updated, twice, notAForm, unwritten, addressed, helper, parenthesized, starred, ranged, addressOf, copied, replaced, constantValue, pointedAt, webFunction, otherStruct}

func hashed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	password, err := hash.Make(r, form.Password)
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Email: form.Email, Password: password})
}

func formAgain(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	form.Password, err = hash.Make(r, form.Password)
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func modelAgain(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	user.Password, err = hash.Make(r, user.Password)
	if err != nil {
		return err
	}

	return model.Create(r, &user)
}

func setByCall(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	if err := rehash(r, &user); err != nil {
		return err
	}

	return model.Create(r, &user)
}

func setByPointer(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := &models.User{Password: form.Password}
	user.Forget()

	return model.Create(r, user)
}

func rehash(ctx context.Context, user *models.User) error {
	hashed, err := hash.Make(ctx, user.Password)
	user.Password = hashed

	return err
}

func hooked(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.Hooked{Password: form.Password})
}

func rehashed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.Rehashed{Password: form.Password})
}

func typed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.Typed{Password: models.Secret(form.Password)})
}

func typedForm(r *web.Request) error {
	form, err := r.Bind[struct {
		Password models.Secret `json:"password"`
	}]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.Typed{Password: form.Password})
}

func constant(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.Token{Password: form.Password})
}

func prefixed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.Prefixed{Password: form.Password})
}

func plain(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.Plain{Password: form.Password})
}

func fromFunction(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return err
	}
	password := hashed

	return model.Create(r, &models.User{Password: password})
}

func formMethod(r *web.Request) error {
	form, err := r.Validate[requests.Hashing]()
	if err != nil {
		return err
	}
	form.Hash()

	return model.Create(r, &models.User{Password: form.Password})
}

func formOutside(r *web.Request) error {
	form, err := r.Validate[requests.Outside]()
	if err != nil {
		return err
	}
	form.Prepare()

	return model.Create(r, &models.User{Password: form.Password})
}

func formReassigned(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	form = requests.Register{Password: "$2a$hash"}

	return model.Create(r, &models.User{Password: form.Password})
}

func formGiven(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	if err := hashForm(r, &form); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func hashForm(ctx context.Context, form *requests.Register) error {
	hashed, err := hash.Make(ctx, form.Password)
	form.Password = hashed

	return err
}

func updated(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	if err := model.Create(r, &user); err != nil {
		return err
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return err
	}

	return model.Update(r, &user, db.Values{"password": hashed})
}

func twice(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	user = models.User{Email: form.Email}

	return model.Create(r, &user)
}

func notAForm(r *web.Request) error {
	form := requests.Register{Password: "$2a$hash"}

	return model.Create(r, &models.User{Password: form.Password})
}

func unwritten(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	other := models.User{Password: form.Password}
	_ = other

	return model.Create(r, &models.User{Email: form.Email})
}

func addressed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var user models.User
	target := &user.Password
	*target = form.Password

	return model.Create(r, &user)
}

func helper(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := newUser(form)

	return model.Create(r, user)
}

func newUser(form requests.Register) *models.User { return &models.User{Email: form.Email} }

func parenthesized(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	(form.Password) = "$2a$hash"

	return model.Create(r, &models.User{Password: form.Password})
}

type nullable struct {
	Password *string `json:"password"`
}

func starred(r *web.Request) error {
	var form nullable
	if err := r.ValidateInto(&form); err != nil {
		return err
	}
	*(form.Password) = "$2a$hash"

	return model.Create(r, &models.Pointed{Password: form.Password})
}

func ranged(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	for _, form.Password = range []string{"$2a$hash"} {
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func addressOf(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	password := &form.Password
	*password = "$2a$hash"

	return model.Create(r, &models.User{Password: form.Password})
}

func compared(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var user *models.User = &models.User{}
	user.Password = form.Password // want `models\.User\.Password is stored`
	if form.Password == "" || user == nil {
		return nil
	}

	return model.Create(r, user)
}

func copied(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := &models.User{Password: form.Password}
	other := user
	other.Password = "$2a$hash"

	return model.Create(r, user)
}

func replaced(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := &models.User{Password: form.Password}
	*user = models.User{Email: form.Email}

	return model.Create(r, user)
}

func constantValue(r *web.Request) error {
	if _, err := r.Validate[requests.Register](); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: "$2a$hash"})
}

func pointedAt(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var user models.Pointed
	user.Password = &form.Email
	*user.Password = form.Password

	return model.Create(r, &user)
}

func webFunction(r *web.Request) error {
	_ = web.Text("")
	_ = r.Is("admin")
	var user models.User
	user.Password = r.FormValue("password")

	return model.Create(r, &user)
}

func otherStruct(r *web.Request) error {
	if _, err := r.Validate[requests.Register](); err != nil {
		return err
	}
	var form requests.Register
	if _, err := r.Validate[requests.Trimmed](); err != nil {
		return err
	}
	defaults := requests.Register{Password: "$2a$hash"}
	user := models.User{Password: defaults.Password}
	user.Email = form.Email

	return model.Create(r, &user)
}
