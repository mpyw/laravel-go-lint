// Package stored is the cases of a password that a model stores as a form gave it.
package stored

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
	"example.com/app/auth/password/requests"
)

// A Case stores a user from a request.
type Case func(r *web.Request) error

// Plain are the cases whose user has the password that the request sent.
var Plain = []Case{literal, literalPointer, direct, assigned, saved, bound, into, declared, trimmed, embedded, compared, invited, edited, inline, inlineOptional, inlineOdd, based, repointed, checkedForm, fresh, elsewhere, unread, renamed}

func literal(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Email: form.Email, Password: form.Password} // want `^models\.User\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(r, form\.Password\) returns$`

	return model.Create(r, &user)
}

func literalPointer(r *web.Request) error {
	form, err := r.Bind[requests.Register]()
	if err != nil {
		return err
	}
	user := &models.User{Email: form.Email, Password: (form.Password)} // want `^models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone$`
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

	return model.Create(r, &models.User{Email: form.Email, Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(r, form\.Password\) returns`
}

func assigned(r *web.Request) error {
	var user models.User
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user.Email = form.Email
	user.Password = form.Password // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(r, form\.Password\) returns`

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
	user.Password = form.Password // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(r, form\.Password\) returns`

	return model.Save(r, &user)
}

func bound(r *web.Request) error {
	var form requests.Register
	if err := r.BindInto(&form); err != nil {
		return err
	}
	var user = models.User{Email: form.Email, Password: form.Password} // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`

	return model.Create(r, &user)
}

func into(r *web.Request) error {
	form := new(requests.Register)
	if err := r.ValidateInto(form); err != nil {
		return err
	}
	user := models.Pointed{Password: &form.Password} // want `models\.Pointed\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(r, form\.Password\) returns`

	return model.Create(r, &user)
}

func declared(r *web.Request) error {
	var form struct {
		Password *string `json:"password"`
	}
	if err := r.ValidateInto(&form); err != nil {
		return err
	}
	user := models.User{Password: *form.Password} // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
	_ = user.Email

	return model.Create(r, &user)
}

func transaction(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return db.Transaction(r, func(ctx context.Context) error {
		return model.Create(ctx, &models.User{Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(ctx, form\.Password\) returns`
	})
}

func trimmed(r *web.Request) error {
	form, err := r.Validate[requests.Trimmed]()
	if err != nil {
		return err
	}
	form.Email = "a@b.c"

	return model.Create(r, &models.User{Email: form.Email, Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
}

func embedded(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var member models.Member
	member.Password = form.Password // want `models\.Member\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(r, form\.Password\) returns`

	return model.Create(r, &member)
}

// A user without a password can't log in, but one with the hash of "" can.
func invited(r *web.Request) error {
	form, err := r.Validate[requests.Invite]()
	if err != nil {
		return err
	}
	user := models.User{Email: form.Email}
	if form.Password != nil && *form.Password != "" {
		user.Password = *form.Password // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone$`
	}

	return model.Create(r, &user)
}

func edited(r *web.Request) error {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return err
	}
	form, err := r.ValidateIn[requests.Edit]("edit")
	if err != nil {
		return err
	}
	if "" != (form.Password) {
		user.Password = form.Password // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
	}

	return model.Save(r, &user)
}

func inline(r *web.Request) error {
	var form struct {
		Password *string `json:"password"`
	}
	if err := r.ValidateInto(&form, rule.Field(&form.Password, rule.Required, rule.Min(8).Message("short"))); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: *form.Password}) // want `store what hash\.Make\(r, \*form\.Password\) returns`
}

// The rules of the call take the place of those of the form.
func inlineOptional(r *web.Request) error {
	var form requests.Register
	if err := r.ValidateIntoBag("invite", &form, rule.Field(&form.Email, rule.Required)); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
}

// Rules on a field of a field say nothing of the form's own.
func inlineOdd(r *web.Request) error {
	var form struct {
		Password string `json:"password"`
		Old      struct {
			Password string `json:"password"`
		} `json:"old"`
	}
	if err := r.ValidateInto(&form, rule.Field(&form.Old.Password, rule.Size(60))); err != nil {
		return hash.ErrTooLong
	}

	return model.Create(r, &models.User{Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
}

func based(r *web.Request) error {
	form, err := r.Bind[requests.Based]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Email: form.Email, Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
}

// The user is another one after it is assigned.
func repointed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := new(models.User)
	user = &models.User{Email: "a@example.com"}
	user.Password = form.Password // want `store what hash`

	return model.Create(r, user)
}

// Enclosed are cases like Plain whose write is in a function inside the case.
var Enclosed = []Case{transaction, outside}

// Rehashed are the cases that store a hash.
var Rehashed = []Case{hashed, formAgain, modelAgain, setByCall, hooked, updated, taken, aliased, copiedPointer, givenPointer, secondName, thirdName, namedForm, builtForm, loopedForm, parameterForm, returnedUser, loopedUser, concealed, selfRead, streamRead}

// Hashed are the cases that store a hash, or that the analyzer can't decide.
var Hashed = []Case{hashed, formAgain, modelAgain, setByCall, setByPointer, hooked, rehashed, typed, typedForm, constant, prefixed, plain, fromFunction, formMethod, formOutside, formReassigned, formGiven, updated, twice, notAForm, unwritten, addressed, helper, parenthesized, starred, ranged, addressOf, copied, replaced, constantValue, pointedAt, webFunction, otherStruct, named, tagged, rowOfAnother, importUsers, patterned, listed, built, unnamed, asked, looked, inlineUnknown, inlineSpread, inlineSize, inlinePointer, twiceRead, measured, updatedLater, updatedPointer, updatedKey, updatedMap, unboundForm, textRead}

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

// An Update of another column keeps the password as it was stored.
func renamed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password} // want `^models\.User\.Password is stored in plain text, since nothing hashes it on a write: store what hash\.Make\(r, form\.Password\) returns$`
	if err := model.Create(r, &user); err != nil {
		return err
	}

	return model.Update(r, &user, db.Values{"name": "Ann"})
}

// The key is one that only the run shows.
func updatedKey(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	if err := model.Create(r, &user); err != nil {
		return err
	}
	hashed, err := hash.Make(r, r.FormValue("password"))
	if err != nil {
		return err
	}
	column := strings.ToLower("PASSWORD")

	return model.Update(r, &user, db.Values{column: hashed})
}

// The values are made elsewhere.
func updatedMap(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	if err := model.Create(r, &user); err != nil {
		return err
	}
	hashed, err := hash.Make(r, r.FormValue("password"))
	if err != nil {
		return err
	}
	values := db.Values{"password": hashed}

	return model.Update(r, &user, values)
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

// taken hashes through a pointer that it takes before the password is there.
func taken(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var user models.User
	target := &user
	user.Password = form.Password
	if err := rehash(r, target); err != nil {
		return err
	}

	return model.Create(r, &user)
}

func aliased(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var base models.User
	user := &base
	user.Password = form.Password
	if err := rehash(r, &base); err != nil {
		return err
	}

	return model.Create(r, user)
}

func copiedPointer(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	base := &models.User{}
	user := base
	user.Password = form.Password
	if err := rehash(r, base); err != nil {
		return err
	}

	return model.Create(r, user)
}

func givenPointer(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	base := &models.User{}
	user := func() *models.User { return base }()
	user.Password = form.Password
	if err := rehash(r, base); err != nil {
		return err
	}

	return model.Create(r, user)
}

func named(r *web.Request) error {
	form, err := r.Validate[requests.Named]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.PasswordHash})
}

func tagged(r *web.Request) error {
	form, err := r.Validate[requests.Tagged]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func rowOfAnother(r *web.Request) error {
	form, err := r.Validate[requests.ImportedUser]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func importUsers(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func patterned(r *web.Request) error {
	form, err := r.Validate[requests.Pattern]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func listed(r *web.Request) error {
	form, err := r.Validate[requests.Listed]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func built(r *web.Request) error {
	form, err := r.Validate[requests.Built]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func unnamed(r *web.Request) error {
	form, err := r.Validate[requests.Unnamed]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func asked(r *web.Request) error {
	form, err := r.Bind[requests.Trimmed]()
	if err != nil {
		return err
	}
	if !strings.HasPrefix(form.Password, "$2") {
		return hash.ErrTooLong
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func looked(r *web.Request) error {
	form, err := r.Bind[requests.Trimmed]()
	if err != nil {
		return err
	}
	if !isHash(form) {
		return hash.ErrTooLong
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func isHash(form requests.Trimmed) bool { return len(form.Password) == 60 }

var rules []validation.FieldRules

func inlineSpread(r *web.Request) error {
	var form requests.Trimmed
	if err := r.ValidateInto(&form, rules...); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func inlineUnknown(r *web.Request) error {
	var form requests.Trimmed
	var given []validation.Rule
	if err := r.ValidateInto(&form, rule.Field(&form.Password, given...)); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func inlineSize(r *web.Request) error {
	var form requests.Trimmed
	if err := r.ValidateInto(&form, rule.Field(&form.Password, rule.Size(60), given())); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func given() validation.Rule { return rule.Required }

func inlinePointer(r *web.Request) error {
	form := new(requests.Trimmed)
	password, first := &form.Password, []string{""}
	if err := r.ValidateInto(form, rule.Field(password, rule.Size(60)), rule.Field(&first[0])); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

// A form that is read twice may miss a required field.
func twiceRead(r *web.Request) error {
	var form requests.Trimmed
	if err := r.ValidateInto(&form); err != nil {
		return err
	}
	if err := r.BindInto(&form); err != nil {
		return err
	}
	if form.Password > "a" {
		return nil
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func measured(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	if form.Password == "changeme" {
		return hash.ErrTooLong
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func updatedLater(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	if err := model.Create(r, &user); err != nil {
		return err
	}
	hashed, err := hash.Make(r, r.FormValue("password"))
	if err != nil {
		return err
	}

	return model.Update(r, &user, db.Values{"password": hashed})
}

func updatedPointer(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password}
	if err := model.Create(r, &user); err != nil {
		return err
	}
	stored := &user
	hashed, err := hash.Make(r, r.FormValue("password"))
	if err != nil {
		return err
	}

	return model.Update(r, stored, db.Values{"password": hashed})
}

// Laravel asks Authorize before it reads the input, which then takes the place of the hash.
func checkedForm(r *web.Request) error {
	form, err := r.Validate[requests.Checked]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Email: "a@example.com", Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
}

// A form that only one name has is as good as a plain one.
func fresh(r *web.Request) error {
	form := &requests.Register{}
	if err := r.ValidateInto(form); err != nil {
		return err
	}
	password := models.User{Password: form.Password} // want `store what hash\.Make\(r, form\.Password\) returns$`

	return model.Create(r.Context(), &password)
}

// The report names no context when none that it knows has a name here.
func elsewhere(r *web.Request) error {
	var form requests.Register
	if err := r.WithContext(r.Context()).ValidateInto(&form); err != nil {
		return err
	}

	return model.Create(r.Context(), &models.User{Password: form.Password}) // want `: hash form\.Password with hash\.Make, and store what that returns$`
}

// The context of the transaction has no name where the password is set.
func outside(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := models.User{Password: form.Password} // want `store what hash\.Make\(r, form\.Password\) returns$`

	return db.Transaction(r, func(ctx context.Context) error { return model.Create(ctx, &user) })
}

// The next cases read the form by one name, and hash its password by another.
func secondName(r *web.Request) error {
	var form requests.Register
	p := &form
	if err := r.ValidateInto(p); err != nil {
		return err
	}
	var err error
	if form.Password, err = hash.Make(r, form.Password); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: p.Password})
}

func thirdName(r *web.Request) error {
	first := &requests.Register{}
	var second, err = first, error(nil)
	if err := r.ValidateInto(second); err != nil {
		return err
	}
	if first.Password, err = hash.Make(r, first.Password); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: second.Password})
}

type registerForm = *requests.Register

func namedForm(r *web.Request) error {
	var form requests.Register
	var p registerForm = &form
	if err := r.ValidateInto(p); err != nil {
		return err
	}
	if err := hashForm(r, &form); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: p.Password})
}

func same[T any](value T) (T, error) { return value, nil }

func builtForm(r *web.Request) error {
	var form requests.Register
	var p, err = same(&form)
	if err != nil {
		return err
	}
	if err := r.ValidateInto(p); err != nil {
		return err
	}
	if err := hashForm(r, &form); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: p.Password})
}

func loopedForm(r *web.Request) error {
	var form requests.Register
	for _, p := range []*requests.Register{&form} {
		if err := r.ValidateInto(p); err != nil {
			return err
		}
		if err := hashForm(r, &form); err != nil {
			return err
		}
		if err := model.Create(r, &models.User{Password: p.Password}); err != nil {
			return err
		}
	}

	return nil
}

func parameterForm(r *web.Request) error {
	var form requests.Register
	read := func(p *requests.Register) error {
		if err := r.ValidateInto(p); err != nil {
			return err
		}
		if err := hashForm(r, &form); err != nil {
			return err
		}

		return model.Create(r, &models.User{Password: p.Password})
	}

	return read(&form)
}

// The next cases do the same with the user.
func returnedUser(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var user models.User
	p, err := same(&user)
	if err != nil {
		return err
	}
	p.Password = form.Password
	if err := rehash(r, &user); err != nil {
		return err
	}

	return model.Create(r, p)
}

func loopedUser(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	var user models.User
	for _, p := range []*models.User{&user} {
		p.Password = form.Password
		if err := rehash(r, &user); err != nil {
			return err
		}
		if err := model.Create(r, p); err != nil {
			return err
		}
	}

	return nil
}

// account is a user whose methods take another name of the pointer.
type account struct {
	models.User
}

// TableName is that of the users.
func (account) TableName() string { return "users" }

type accountRef = *account

func (a accountRef) secure(ctx context.Context) (err error) {
	a.Password, err = hash.Make(ctx, a.Password)

	return err
}

func concealed(r *web.Request) error {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return err
	}
	user := account{User: models.User{Email: form.Email}}
	user.Password = form.Password
	if err := user.secure(r); err != nil {
		return err
	}

	return model.Create(r, &user)
}

// A form that a switch gives a name.
func unboundForm(r *web.Request) error {
	var value any = &requests.Register{}
	switch form := value.(type) {
	case *requests.Register:
		if err := r.ValidateInto(form); err != nil {
			return err
		}

		return model.Create(r, &models.User{Password: form.Password})
	}

	return nil
}

// The form's own methods hash while encoding/json/v2 decodes it.
func selfRead(r *web.Request) error {
	form, err := r.JSON[requests.Selfmade]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

func streamRead(r *web.Request) error {
	var form requests.Streamed
	if err := r.JSONInto(&form); err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

// The body is a string here, so the case doesn't run.
func textRead(r *web.Request) error {
	form, err := r.JSON[requests.Texted]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password})
}

// Bind decodes field by field, and never calls UnmarshalJSON.
func unread(r *web.Request) error {
	form, err := r.Bind[requests.Selfmade]()
	if err != nil {
		return err
	}

	return model.Create(r, &models.User{Password: form.Password}) // want `models\.User\.Password is stored in plain text, since nothing hashes it on a write: store hash\.Make of the password when the request has one, and else leave the field alone`
}
