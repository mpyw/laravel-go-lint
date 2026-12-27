// Package exposed is the cases of a response that holds a user's secrets.
package exposed

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
)

// A Case gives a response with a user. The request has a logged-in one.
type Case func(r *web.Request) *web.Response

// Resource is a user with more about them.
type Resource struct {
	models.User
	Role string `json:"role"`
}

// Shadowed hides the password of the user that it embeds.
type Shadowed struct {
	models.User
	Password      string `json:"password,omitempty"`
	RememberToken string `json:"remember_token,omitempty"`
}

// Dropped keeps the user that it embeds out of its JSON.
type Dropped struct {
	models.User `json:"-"`
}

// Wrapped is a response with a user in a field.
type Wrapped struct {
	Owner models.User `json:"owner"`
	Count int         `json:"count"`

	hidden models.User
	Kept   models.User `json:"-"`
}

type page struct {
	Title string       `json:"title"`
	User  *models.User `json:"user"`
}

func (page) Component() string { return "Profile" }

// Referred embeds a pointer to a user.
type Referred struct {
	*models.User
}

// Sent are the cases whose response holds the password hash and the remember token.
var Sent = []Case{single, created, value, direct, list, listed, mapped, paginated, items, resource, wrapped, held, literal, unkeyed, props, assigned, shared, rendered, wrappedProp, referred, copied, declared, checked, otherwise, looped, touched, inserted, pointed, nested, chained, twins, verified, registered, refined}

func single(r *web.Request) *web.Response {
	user := auth.User[models.User](r)

	return web.JSON(user) // want `^web\.JSON leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs$` `^web\.JSON leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs$`
}

func created(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(user) // want `web\.Created leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `web\.Created leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`
}

func value(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return web.JSON(*user) // want `web\.JSON leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `web\.JSON leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`
}

func direct(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]()) // want `web\.JSON leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `web\.JSON leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`
}

func list(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users) // want `models\.User\.Password` `models\.User\.RememberToken`
}

// What only reads the users changes none.
func listed(r *web.Request) *web.Response {
	var users []models.User
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	names := make([]string, 0, len(users))
	for _, user := range users {
		names = append(names, user.Name)
	}
	first := users[0]
	first.Password = ""
	log(names, first, users[0].Password, users[0].Named())
	users[0].Name = "Taylor"

	return web.JSON(&users) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func log(...any) {}

func mapped(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"user": auth.User[models.User](r)}) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func paginated(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	log(users.Total())

	return web.JSON(users) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func items(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": users.Items()}) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func resource(r *web.Request) *web.Response {
	return web.JSON(Resource{User: *r.User[models.User](), Role: "admin"}) // want `exposed\.Resource\.Password` `exposed\.Resource\.RememberToken`
}

func wrapped(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return web.JSON([]*Wrapped{{Owner: *user, Count: 1}}) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func held(r *web.Request) *web.Response {
	response := Wrapped{Owner: *r.User[models.User]()}
	log([]int{1, 2}[response.Count])

	return web.JSON(response) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func literal(r *web.Request) *web.Response {
	return web.JSON(&Wrapped{Owner: *(r.User[models.User]()), Count: 1}) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func unkeyed(r *web.Request) *web.Response {
	return web.JSON(Resource{*r.User[models.User](), "admin"}) // want `exposed\.Resource\.Password` `exposed\.Resource\.RememberToken`
}

func props(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return inertia.Render("Profile", inertia.Props{"user": user}) // want `^the page leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `^the page leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`
}

func assigned(r *web.Request) *web.Response {
	data := inertia.Props{}
	data["user"] = r.User[models.User]() // want `the page leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `the page leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`

	return inertia.Render("Profile", data)
}

func shared(r *web.Request) *web.Response {
	inertia.Share(r, "user", r.User[models.User]()) // want `the page leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `the page leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`

	return inertia.Render("Profile")
}

func rendered(r *web.Request) *web.Response {
	return inertia.RenderPage(page{User: r.User[models.User]()}) // want `the page leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `the page leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`
}

func wrappedProp(r *web.Request) *web.Response {
	return inertia.Render("Profile", inertia.Props{"user": inertia.Always(r.User[models.User]())}) // want `the page leaks the password hash in models\.User\.Password, since JSON holds every exported field: send a struct with only the fields that the page needs` `the page leaks the remember token in models\.User\.RememberToken, since JSON holds every exported field: send a struct with only the fields that the page needs`
}

func referred(r *web.Request) *web.Response {
	return web.JSON(Referred{User: r.User[models.User]()}) // want `exposed\.Referred\.Password` `exposed\.Referred\.RememberToken`
}

// A copy that is emptied leaves the user as it is.
func copied(r *web.Request) *web.Response {
	user := r.User[models.User]()
	found := *user
	empty(found)

	return web.JSON(found) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func empty(user models.User) { user.Password = "" }

func declared(r *web.Request) *web.Response {
	var user, err = model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func checked(r *web.Request) *web.Response {
	if user := r.User[models.User](); user != nil {
		return web.JSON(user) // want `models\.User\.Password` `models\.User\.RememberToken`
	}

	return web.NoContent()
}

func otherwise(r *web.Request) *web.Response {
	if user, err := model.Find[models.User](r, 1); err != nil {
		return web.Fail(err)
	} else {
		return web.JSON(user) // want `models\.User\.Password` `models\.User\.RememberToken`
	}
}

func looped(r *web.Request) *web.Response {
	response := web.NoContent()
	for id := range 2 {
		user, err := model.Find[models.User](r, id)
		switch {
		case id == 0:
		case user.ID > 0:
			response = web.JSON(user) // want `models\.User\.Password` `models\.User\.RememberToken`
		}
		if err == nil && id == 0 {
			return web.Fail(err)
		}
	}

	return response
}

// The framework's functions and the methods that set another field leave the secrets.
func touched(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Refresh(r, &user); err != nil {
		return web.Fail(err)
	}
	user.Rename("Taylor")
	name := &user.Name
	*name = "Abigail"

	return web.JSON(user) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func inserted(r *web.Request) *web.Response {
	var hashed string
	hashed, err := hash.Make(r, "secret")
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: "Abigail", Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Created(user) // want `models\.User\.Password`
}

func pointed(r *web.Request) *web.Response {
	hashed, err := hash.From(r).Make("secret")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(models.Pointed{Password: (&hashed)}) // want `models\.Pointed\.Password`
}

func nested(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err == nil {
		if user.ID > 0 {
			return web.JSON(user) // want `models\.User\.Password` `models\.User\.RememberToken`
		}
	}

	return web.NoContent()
}

func chained(r *web.Request) *web.Response {
	hashed, err := hash.Make(r, "secret")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(models.Chained{Linked: &models.Linked{Credentials: &models.Credentials{Password: hashed}}}) // want `models\.Chained\.Password`
}

// Two users in one response have one report for each secret.
func twins(r *web.Request) *web.Response {
	hashed, err := hash.Make(r, "secret")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON([]models.User{{Password: hashed}, {Password: hashed}}) // want `models\.User\.Password`
}

// Clean are the cases whose response holds no secret.
var Clean = []Case{hidden, marshaled, shadowed, dropped, relation, unset, public, copiedOut, fromFunction, fromList, createdEmpty, nilField, filled, emptied, emptiedOne, emptiedPointer, forgotten, hiddenBy, selected, scrubbed, replaced, element, ranged, aliased, addressed, reassigned, failed, failedKept, failedFlag, failedPointer, failedChannel, countKept, countRange, absent, notFound, caseFailed, constant, emptyList, restricted, mappedPage, itemsEmptied, early, embeddedOut, columnless, concealed, veiled, replacedMethod, withoutPassword, withoutToken, askedToken, askedFields, askedLiteral, askedValue, askedHeld, askedReturned, askedInside, askedWithin, askedMethod, askedFunction, askedBefore, askedSwitch, askedLater, askedCopy, askedItem, askedItemToken, askedLoop, emptiedToken, unfilled, unfilledColumn, invitedHere, invitedThere, passed, scoped, grouped, narrowed, united, joined, within, parametered, fielded, counted, countedBefore, countedInside, countedField}

func hidden(r *web.Request) *web.Response {
	hidden, err := model.Find[models.Hidden](r, 1)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(hidden)
}

func marshaled(r *web.Request) *web.Response {
	marshaled, err := model.Find[models.Marshaled](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	log(web.JSON(marshaled))

	return web.JSON(models.Marshaled{User: *r.User[models.User]()})
}

func shadowed(r *web.Request) *web.Response {
	return web.JSON(Shadowed{User: *r.User[models.User]()})
}

func dropped(r *web.Request) *web.Response {
	return web.JSON(Dropped{User: *r.User[models.User]()})
}

func relation(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

func unset(*web.Request) *web.Response {
	return web.JSON(Wrapped{Owner: models.User{ID: 1, Name: "Taylor"}, hidden: models.User{}})
}

func public(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return web.JSON(user.Public())
}

func toPublic(user models.User) models.User { return user.Public() }

func copiedOut(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return web.JSON(toPublic(*user))
}

type repository struct{}

func (repository) Find(ctx context.Context, id int64) (models.User, error) {
	user, err := model.Find[models.User](ctx, id)

	return user.Public(), err
}

func (repository) List(ctx context.Context) ([]models.User, error) {
	return model.Query[models.User]().Select("id", "name").Get[models.User](ctx)
}

func fromFunction(r *web.Request) *web.Response {
	user, err := repository{}.Find(r, 1)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func fromList(r *web.Request) *web.Response {
	users, err := repository{}.List(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func createdEmpty(r *web.Request) *web.Response {
	user := models.User{Name: "Abigail"}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Created(user)
}

func nilField(*web.Request) *web.Response {
	return inertia.RenderPage(page{Title: "Home"})
}

func filled(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var shown []models.User
	for _, user := range users {
		shown = append(shown, user.Public())
	}

	return web.JSON(shown)
}

func emptied(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range users {
		users[i].Password, users[i].RememberToken = "", nil
	}

	return web.JSON(users)
}

func emptiedOne(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	(user.Password) = ""
	*(user.RememberToken) = ""

	return web.JSON(user)
}

func emptiedPointer(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	password, token := &user.Password, user.RememberToken
	*password, *token = "", ""

	return web.JSON(user)
}

func forgotten(r *web.Request) *web.Response {
	user := r.User[models.User]()
	user.Forget()
	user.RememberToken = nil

	return web.JSON(user)
}

func hiddenBy(r *web.Request) *web.Response {
	user := r.User[models.User]()
	user.Hide()

	return web.JSON(user)
}

func selected(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Select("id", "name").Get[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func scrub(user *models.User) { user.Password, user.RememberToken = "", nil }

func scrubbed(r *web.Request) *web.Response {
	user := r.User[models.User]()
	scrub(user)

	return web.JSON(user)
}

func scrubbedLogin(r *web.Request) *web.Response {
	scrub(r.User[models.User]())

	return web.JSON(r.User[models.User]())
}

func replaced(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	user = user.Public()

	return web.JSON(user)
}

func element(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range users {
		users[i] = users[i].Public()
	}

	return web.JSON(users)
}

func ranged(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i, shown := range publics(users) {
		scrub(&users[i])
		log(shown)
	}

	return web.JSON(users)
}

func publics(users []models.User) []models.User { return make([]models.User, len(users)) }

func aliased(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	all := users[:]
	for i := range all {
		scrub(&all[i])
	}

	return web.JSON(users)
}

func addressed(r *web.Request) *web.Response {
	found := *r.User[models.User]()
	scrub(&found)

	return web.JSON(found)
}

func reassigned(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	*(&user) = models.User{ID: 1}

	return web.JSON(user)
}

func failed(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 404)
	if err != nil {
		return web.JSON(user)
	}

	return web.NoContent()
}

func failedKept(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 404)
	failed := err != nil
	if failed {
		return web.JSON(user)
	}

	return web.NoContent()
}

func failedFlag(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 404)
	missing := false
	if err != nil {
		missing = true
	}
	if missing {
		return web.JSON(user)
	}

	return web.NoContent()
}

func failedPointer(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 404)
	var cause error
	at := &cause
	*at = err
	if cause != nil {
		return web.JSON(user)
	}

	return web.NoContent()
}

func failedChannel(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 404)
	causes := make(chan error, 1)
	causes <- err
	if cause := <-causes; cause != nil {
		return web.JSON(user)
	}

	return web.NoContent()
}

func countKept(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().WhereEq("id", 404).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var count = len(users)
	if count == 0 {
		return web.JSON(users)
	}

	return web.NoContent()
}

func countRange(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().WhereEq("id", 404).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	count := 0
	for i := range users {
		count = i + 1
	}
	if count == 0 {
		return web.JSON(users)
	}

	return web.NoContent()
}

func absent(r *web.Request) *web.Response {
	if user, err := model.Find[models.User](r, 404); err == nil {
		return web.NoContent()
	} else {
		return web.JSON(user)
	}
}

func notFound(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().WhereEq("id", 404).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(users) == 0 {
		return web.JSON(users)
	}

	return web.NoContent()
}

func caseFailed(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 404)
	switch {
	case err != nil:
		return web.JSON(user)
	}

	return web.NoContent()
}

func constant(*web.Request) *web.Response {
	return web.JSON(models.User{Password: "********"})
}

func emptyList(r *web.Request) *web.Response {
	var users []models.User
	if r.FormValue("all") != "" {
		users, _ = model.Query[models.User]().Get(r)
	}

	return web.JSON(users)
}

func restricted(r *web.Request) *web.Response {
	response := Wrapped{Owner: *r.User[models.User]()}
	response.Owner = models.User{ID: 1}

	return web.JSON(response)
}

func mappedPage(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users.Map(toPublic))
}

func itemsEmptied(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	all := users.Items()
	for i := range all {
		scrub(&all[i])
	}

	return web.JSON(users)
}

func early(r *web.Request) *web.Response {
	var user models.User
	response := web.JSON(user)
	user, err := model.Find[models.User](r, 1)
	log(user, err)

	return response
}

func embeddedOut(r *web.Request) *web.Response {
	member, err := model.Find[models.Member](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	member.Leave()

	return web.JSON(member)
}

func columnless(r *web.Request) *web.Response {
	user, err := model.Find[models.Columnless](r, 1)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// packaged isn't declared by a func.
var packaged Case = func(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return web.JSON(user)
}

// Unsure are the cases that the analyzer can't tell.
var Unsure = []Case{packaged, scrubbedLogin, unexported, token, plain, numbered, interfaced, parameter, linked, tree, escaped, methodValue, given, stored, printed, masked, rehashed, conditional, formed, spread, itself, typed, bound, compound, rangedOver, rangedField, rangedMap, throughMethod, throughMap, pointers, indexed, anonymous, failure, loggedIn, challenged, enclosing, unread}

func unexported(r *web.Request) *web.Response {
	user, _ := model.Find[models.Unexported](r, 1)

	return web.JSON(user)
}

func token(r *web.Request) *web.Response {
	user, _ := model.Find[models.Token](r, 1)

	return web.JSON(user)
}

func plain(r *web.Request) *web.Response {
	user, _ := model.Find[models.Plain](r, 1)

	return web.JSON(user)
}

func numbered(r *web.Request) *web.Response {
	user, _ := model.Find[models.Numbered](r, 1)

	return web.JSON(user)
}

func interfaced(r *web.Request) *web.Response {
	var value auth.Authenticatable = r.User[models.User]()
	log(value.AuthPassword())

	return web.JSON(value)
}

func parameter(r *web.Request) *web.Response { return answer(r.User[models.User]()) }

func answer(user *models.User) *web.Response { return web.JSON(user) }

func linked(r *web.Request) *web.Response {
	user, _ := model.Find[models.Linked](r, 1)

	return web.JSON(user)
}

func tree(r *web.Request) *web.Response {
	all := models.Tree{Owners: [2]models.User{*r.User[models.User]()}}
	all.Owners[0].Hide()

	return web.JSON(all)
}

func escaped(r *web.Request) *web.Response {
	user, _ := model.Find[models.User](r, 1)
	all := []*models.User{&user}
	scrub(all[0])

	return web.JSON(user)
}

func methodValue(r *web.Request) *web.Response {
	user, _ := model.Find[models.User](r, 1)
	hide := user.Hide
	hide()

	return web.JSON(user)
}

func given(r *web.Request) *web.Response {
	users, _ := model.Query[models.User]().Get(r)
	keep(users)

	return web.JSON(users)
}

func keep([]models.User) {}

func stored(r *web.Request) *web.Response {
	response := Referred{User: r.User[models.User]()}
	other := response
	scrub(other.User)

	return web.JSON(response)
}

func printed(r *web.Request) *web.Response {
	response := Referred{User: r.User[models.User]()}
	log(response.AuthIdentifier())

	return web.JSON(response)
}

func mask(string) string { return "***" }

func masked(r *web.Request) *web.Response {
	hashed, _ := hash.Make(r, "secret")
	hashed = mask(hashed)

	return web.JSON([]models.User{{Password: hashed}, {Password: mask(hashed)}})
}

func rehashed(r *web.Request) *web.Response {
	hashed, _ := hash.Make(r, "secret")
	target := &hashed
	*target = ""

	return web.JSON(models.User{Password: hashed})
}

func conditional(r *web.Request) *web.Response {
	var hashed string
	if r.FormValue("password") != "" {
		hashed, _ = hash.Make(r, r.FormValue("password"))
	}

	return web.JSON(models.User{Password: hashed})
}

var fixed string

func formed(*web.Request) *web.Response {
	return web.JSON(models.User{Password: fixed})
}

func spread(r *web.Request) *web.Response {
	users, _ := model.Query[models.User]().Get(r)
	users = append(users, models.User{})

	return web.JSON(users)
}

func itself(r *web.Request) *web.Response {
	user := r.User[models.User]()
	other := user
	user = other

	return web.JSON(user)
}

func typed(r *web.Request) *web.Response {
	users, _ := model.Query[models.User]().Get(r)
	for i := range users {
		change := func(user *models.User) { user.Password = "" }
		change(&(users[i]))
	}

	return web.JSON(users)
}

func bound(r *web.Request) *web.Response {
	user, _ := model.Find[models.User](r, 1)
	if err := r.BindInto(&user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func compound(r *web.Request) *web.Response {
	hashed, _ := hash.Make(r, "secret")
	hashed += "x"

	return web.JSON(models.User{Password: hashed})
}

func rangedOver(r *web.Request) *web.Response {
	user, _ := model.Find[models.User](r, 1)
	for _, user = range []models.User{{}} {
	}

	return web.JSON(user)
}

func rangedField(r *web.Request) *web.Response {
	user, _ := model.Find[models.User](r, 1)
	for _, user.Password = range []string{""} {
	}
	for _, *user.RememberToken = range []string{""} {
	}

	return web.JSON(user)
}

func rangedMap(r *web.Request) *web.Response {
	data := map[string]any{"user": *r.User[models.User]()}
	for _, value := range data {
		log(value)
	}

	return web.JSON(data)
}

func throughMap(r *web.Request) *web.Response {
	users, _ := model.Query[models.User]().Paginate(r, r.Page(10))
	log(users.Map(toPublic))

	return web.JSON(users)
}

func anonymous(r *web.Request) *web.Response {
	user, _ := model.Find[struct{ ID int64 }](r, 1)

	return web.JSON(user)
}

func throughMethod(r *web.Request) *web.Response {
	users, _ := model.Query[models.User]().Paginate(r, r.Page(10))
	total := users.Total
	log(total())

	return web.JSON(users)
}

func pointers(r *web.Request) *web.Response {
	user := r.User[models.User]()
	for _, each := range []*models.User{user} {
		scrub(each)
	}

	return web.JSON(user)
}

func indexed(r *web.Request) *web.Response {
	id, _ := hash.Make(r, "secret")
	users := map[string]models.User{}
	users[id] = models.User{}

	return web.JSON(users)
}

// hash.Check fails for an empty hash, and a condition on another field says nothing.
func verified(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	if !hash.Check("secret", user.Password) || user.Name == "Abigail" {
		return web.NoContent()
	}
	user.Greet()

	return web.JSON(user) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func concealed(r *web.Request) *web.Response {
	user := r.User[models.User]()
	user.Conceal()

	return web.JSON(user)
}

func veiled(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	user.Veil()

	return web.JSON(user)
}

// Profile has fields in the place of a method and of the secrets of its user.
type Profile struct {
	models.User
	AuthPassword  string  `json:"-"`
	Password      string  `json:"password,omitempty"`
	RememberToken *string `json:"remember_token,omitempty"`
}

func replacedMethod(r *web.Request) *web.Response {
	return web.JSON(Profile{User: *r.User[models.User]()})
}

// The next cases send only a user whose secret is empty, and the row 1 has one.
func withoutPassword(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, 1)
	if err != nil {
		return web.Fail(err)
	}
	if (user.Password) == "" && user.RememberToken == nil {
		return web.JSON(user)
	}

	return web.NoContent()
}

func withoutToken(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.RememberToken != nil || len(user.Password) > 0 {
		return web.NoContent()
	}

	return web.JSON(user)
}

func askedToken(r *web.Request) *web.Response {
	user := r.User[models.User]()
	password, token := user.Password, user.RememberToken
	if token != nil || password != "" {
		return web.NoContent()
	}

	return web.JSON(user)
}

func askedFields(r *web.Request) *web.Response {
	user := r.User[models.User]()
	kept := struct {
		password string
		token    *string
	}{user.Password, user.RememberToken}
	if kept.token != nil || kept.password != "" {
		return web.NoContent()
	}

	return web.JSON(user)
}

func askedLiteral(r *web.Request) *web.Response {
	user := r.User[models.User]()
	secret := func() string { return user.Password + user.AuthRememberToken() }
	if secret() != "" {
		return web.NoContent()
	}

	return web.JSON(user)
}

func askedValue(r *web.Request) *web.Response {
	user := r.User[models.User]()
	has := user.HasPassword
	if !has() {
		return web.JSON(user)
	}

	return web.NoContent()
}

func askedHeld(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	firsts := map[int]models.User{0: users[0]}
	if first, ok := firsts[0]; ok && first.HasPassword() {
		return web.NoContent()
	}

	return web.JSON(users)
}

func askedReturned(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if func() models.User { return users[0] }().HasPassword() {
		return web.NoContent()
	}

	return web.JSON(users)
}

func askedInside(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if (struct{ owner models.User }{owner: users[0]}).owner.HasPassword() {
		return web.NoContent()
	}

	return web.JSON(users)
}

func askedWithin(r *web.Request) *web.Response {
	user := r.User[models.User]()
	var page struct{ owners []*models.User }
	page.owners = []*models.User{user}
	if page.owners[0].HasPassword() {
		return web.NoContent()
	}

	return web.JSON(user)
}

func askedMethod(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if !user.HasPassword() {
		return web.JSON(user)
	}

	return web.NoContent()
}

func hasPassword(user models.User) bool { return user.Password != "" }

func askedFunction(r *web.Request) *web.Response {
	if user := r.User[models.User](); !hasPassword(*user) {
		return web.JSON(user)
	}

	return web.NoContent()
}

func askedBefore(r *web.Request) *web.Response {
	user := r.User[models.User]()
	kept, token := user.Password, user.AuthRememberToken()
	if kept != "" || token != "" {
		return web.NoContent()
	}

	return web.JSON(user)
}

func askedSwitch(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	switch users[0].Password[:0] + users[0].AuthRememberToken() {
	case "":
		return web.JSON(users)
	}

	return web.NoContent()
}

func askedLater(r *web.Request) *web.Response {
	response := Wrapped{Owner: *r.User[models.User]()}
	switch response.Owner.Password + response.Owner.AuthRememberToken() {
	case "":
		return web.JSON(response)
	}

	return web.NoContent()
}

type answered struct {
	User models.User `json:"user"`
	Err  error       `json:"-"`
}

// Go itself declares the method of an error, in no package.
func failure(r *web.Request) *web.Response {
	page := answered{User: *r.User[models.User]()}
	if page.Err != nil {
		log(page.Err.Error())
	}

	return web.JSON(page)
}

// A login changes who the logged-in user is.
func loggedIn(r *web.Request) *web.Response {
	if err := auth.Login(r, &models.User{ID: 1}, false); err != nil {
		return web.Fail(err)
	}

	return web.JSON(r.User[models.User]())
}

func challenged(r *web.Request) *web.Response {
	if err := auth.LoginWithTwoFactor(r, &models.User{ID: 1}, false); err != nil {
		return web.Fail(err)
	}

	return web.JSON(r.User[models.User]())
}

// A struct in the place of the user may have fields that hide its secrets.
func enclosing(r *web.Request) *web.Response {
	return web.JSON(struct {
		models.User
		AuthPassword int
	}{User: *r.User[models.User]()})
}

func askedCopy(r *web.Request) *web.Response {
	user := r.User[models.User]()
	var found models.User = *user
	if found.HasPassword() {
		return web.NoContent()
	}

	return web.JSON(user)
}

func askedItem(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if first := (users)[0]; first.Password != "" || first.RememberToken != nil {
		return web.NoContent()
	}

	return web.JSON(users)
}

func askedItemToken(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	first := users[0]
	password, token := first.Password, first.RememberToken
	if password != "" || token != nil {
		return web.NoContent()
	}

	return web.JSON(users)
}

func askedLoop(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, user := range users {
		if hasPassword(user) {
			return web.NoContent()
		}
	}

	return web.JSON(users)
}

// A copy of a user has the same token, behind a pointer.
func emptiedToken(r *web.Request) *web.Response {
	hidden := r.User[models.User]()
	hidden.Password = ""
	found := *hidden
	*found.RememberToken = ""

	return web.JSON(hidden)
}

// The rows may be those without a secret.
func unfilled(r *web.Request) *web.Response {
	query := model.Query[models.User]().WhereNull("remember_token")
	users, err := query.WhereEq("password", "").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func unfilledColumn(r *web.Request) *web.Response {
	column := "password"
	users, err := model.Query[models.User]().WhereEq(column, "").WhereNull("remember_token").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

// The names of columns that aren't given to a query say nothing.
func registered(r *web.Request) *web.Response {
	log(r.FormValue("password"))
	users, err := model.Query[models.User]().WhereEq("name", "").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users) // want `models\.User\.Password` `models\.User\.RememberToken`
}

// A query that only the framework has holds whole rows.
func refined(r *web.Request) *web.Response {
	query := model.Query[models.User]()
	query = query.When(true, func(q *model.Builder[models.User]) *model.Builder[models.User] { return q.Latest("id") })
	users, err := (query).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func unchosen() *model.Builder[models.User] {
	return model.Query[models.User]().WhereEq("password", "")
}

// A query of a function of the program may be filtered there.
func invitedHere(r *web.Request) *web.Response {
	users, err := unchosen().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func invitedThere(r *web.Request) *web.Response {
	users, err := models.Invited().Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func passed(r *web.Request) *web.Response {
	users, err := models.WithoutPassword(model.Query[models.User]()).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func scoped(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Scope(models.WithoutPassword).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func grouped(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
		return models.WithoutPassword(q)
	}).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func narrowed(r *web.Request) *web.Response {
	query := model.Query[models.User]()
	query = models.WithoutPassword(query)
	users, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func united(r *web.Request) *web.Response {
	users, err := models.Invited().Union(models.Invited()).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func joined(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().WhereEq("password", "").Union(models.Invited()).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func within(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
		return q.Scope(models.WithoutPassword)
	}).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func parametered(r *web.Request) *web.Response { return chosen(r, models.Invited()) }

func chosen(r *web.Request, query *model.Builder[models.User]) *web.Response {
	users, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func countedBefore(r *web.Request) *web.Response {
	query := model.Query[models.User]()
	name := blank(query)
	users, err := query.WhereEq("name", name).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func countedInside(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().When(true, func(q *model.Builder[models.User]) *model.Builder[models.User] {
		_ = blank(q)

		return q
	}).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func countedField(r *web.Request) *web.Response {
	query := model.Query[models.User]()
	held := search{query}
	*held.query = *held.query.WhereEq("password", "")
	users, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

type search struct{ query *model.Builder[models.User] }

func fielded(r *web.Request) *web.Response {
	users, err := search{models.Invited()}.query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

// A function of the program that gets a query may change what a pointer to it holds.
func counted(r *web.Request) *web.Response {
	query := model.Query[models.User]()
	users, err := query.WhereEq("password", blank(query)).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func blank(query *model.Builder[models.User]) string {
	*query = *query.WhereEq("password", "")

	return ""
}

// unread names the fields of the user that it embeds, some of which others may hide.
func unread(r *web.Request) *web.Response {
	user := auth.User[models.User](r)

	return web.JSON(Resource{ID: user.ID, Password: user.Password, Role: "admin"})
}
