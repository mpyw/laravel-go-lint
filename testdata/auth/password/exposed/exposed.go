// Package exposed is the cases of a response that holds a user's secrets.
package exposed

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
)

// A Case gives a response with a user.
type Case func(r *web.Request, user *models.User) *web.Response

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
}

type page struct {
	User models.User `json:"user"`
}

func (page) Component() string { return "Profile" }

// Referred embeds a pointer to a user.
type Referred struct {
	*models.User
}

// packaged isn't declared by a func.
var packaged Case = func(_ *web.Request, user *models.User) *web.Response {
	return inertia.Render("Profile", inertia.Props{"user": *user}) // want `the page sends the password hash` `the page sends the remember token`
}

func referred(r *web.Request, user *models.User) *web.Response {
	return web.JSON(Referred{User: user}) // want `exposed\.Referred\.Password` `exposed\.Referred\.RememberToken`
}

func linked(_ *web.Request, user *models.User) *web.Response {
	member := models.Linked{Credentials: &models.Credentials{Password: user.Password}}

	return web.JSON(member) // want `models\.Linked\.Password`
}

func tree(_ *web.Request, user *models.User) *web.Response {
	all := models.Tree{Owners: [2]models.User{*user}}

	return web.JSON(all) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func pointers(r *web.Request, user *models.User) *web.Response {
	return web.JSON([]*Wrapped{{Owner: *user}}) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func element(r *web.Request, user *models.User) *web.Response {
	users := []models.User{*user}
	log(len(users), *user, user.Name, user)

	return web.JSON(&users[0]) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func log(...any) {}

func field(r *web.Request, user *models.User) *web.Response {
	response := Wrapped{Owner: *user}
	log(int64(response.Count))

	return web.JSON(response.Owner) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func chained(_ *web.Request, user *models.User) *web.Response {
	member := models.Chained{Linked: &models.Linked{Credentials: &models.Credentials{Password: user.Password}}}

	return web.JSON(member) // want `models\.Chained\.Password`
}

// Sent are the cases whose response holds the password hash and the remember token.
var Sent = []Case{single, created, value, list, mapped, paginated, resource, wrapped, literal, props, assigned, shared, rendered, wrappedProp, referred, linked, tree, pointers, element, field, chained, packaged, copiedValue}

func single(r *web.Request, user *models.User) *web.Response {
	return web.JSON(user) // want `^web\.JSON sends the password hash in models\.User\.Password, since JSON keeps every exported field: tag it json:"-"$` `^web\.JSON sends the remember token in models\.User\.RememberToken, since JSON keeps every exported field: tag it json:"-"$`
}

func created(r *web.Request, user *models.User) *web.Response {
	return web.Created(user) // want `web\.Created sends the password hash` `web\.Created sends the remember token`
}

func value(r *web.Request, user *models.User) *web.Response {
	return web.JSON(*user) // want `web\.JSON sends the password hash` `web\.JSON sends the remember token`
}

func list(r *web.Request, user *models.User) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func mapped(r *web.Request, user *models.User) *web.Response {
	return web.JSON(map[string]any{"user": user}) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func paginated(r *web.Request, user *models.User) *web.Response {
	users, err := model.Query[models.User]().Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func resource(r *web.Request, user *models.User) *web.Response {
	return web.JSON(Resource{User: *user}) // want `exposed\.Resource\.Password` `exposed\.Resource\.RememberToken`
}

func wrapped(r *web.Request, user *models.User) *web.Response {
	var response Wrapped
	response.Owner = *user

	return web.JSON(response) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func literal(r *web.Request, user *models.User) *web.Response {
	return web.JSON(&Wrapped{Owner: *user, Count: 1}) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func props(r *web.Request, user *models.User) *web.Response {
	return inertia.Render("Profile", inertia.Props{"user": user}) // want `^the page sends the password hash in models\.User\.Password` `^the page sends the remember token`
}

func assigned(r *web.Request, user *models.User) *web.Response {
	data := inertia.Props{}
	data["user"] = user // want `the page sends the password hash` `the page sends the remember token`

	return inertia.Render("Profile", data)
}

func shared(r *web.Request, user *models.User) *web.Response {
	inertia.Share(r, "user", user) // want `the page sends the password hash` `the page sends the remember token`

	return inertia.Render("Profile")
}

func rendered(r *web.Request, user *models.User) *web.Response {
	return inertia.RenderPage(page{User: *user}) // want `the page sends the password hash` `the page sends the remember token`
}

func wrappedProp(r *web.Request, user *models.User) *web.Response {
	return inertia.Render("Profile", inertia.Props{"user": inertia.Always(user)}) // want `the page sends the password hash` `the page sends the remember token`
}

// Silent are the cases without a secret in the response, or that the analyzer can't
// decide.
var Silent = []Case{hidden, marshaled, unexported, token, plain, unknown, interfaced, shadowed, dropped, relation, emptied, forgotten, selected, scrubbed, unset, redirected, numbered, starred, addressed, marshaledList, looped}

func hidden(r *web.Request, _ *models.User) *web.Response {
	return web.JSON(models.Hidden{Password: "x"})
}

func marshaled(r *web.Request, user *models.User) *web.Response {
	return web.JSON(models.Marshaled{User: *user})
}

func unexported(r *web.Request, _ *models.User) *web.Response {
	var u models.Unexported

	return web.JSON(u)
}

func token(r *web.Request, _ *models.User) *web.Response {
	var u models.Token

	return web.JSON(u)
}

func plain(r *web.Request, _ *models.User) *web.Response {
	var u models.Plain

	return web.JSON(u)
}

func unknown(r *web.Request, user *models.User) *web.Response {
	var value any = user

	return web.JSON(value)
}

func interfaced(r *web.Request, user *models.User) *web.Response {
	var value auth.Authenticatable = user

	return web.JSON(value)
}

func shadowed(r *web.Request, user *models.User) *web.Response {
	return web.JSON(Shadowed{User: *user})
}

func dropped(r *web.Request, user *models.User) *web.Response {
	return web.JSON(Dropped{User: *user})
}

func relation(r *web.Request, _ *models.User) *web.Response {
	posts, err := model.Query[models.Post]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

func emptied(r *web.Request, user *models.User) *web.Response {
	users := []models.User{*user}
	for i := range users {
		users[i].Password, users[i].RememberToken = "", nil
	}

	return web.JSON(users)
}

func forgotten(r *web.Request, user *models.User) *web.Response {
	user.Forget()
	user.RememberToken = nil

	return web.JSON(user)
}

func selected(r *web.Request, _ *models.User) *web.Response {
	users, err := model.Query[models.User]().Select("id", "name").Get[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	_ = db.Raw

	return web.JSON(users)
}

func scrubbed(r *web.Request, user *models.User) *web.Response {
	scrub(user)

	return web.JSON(user)
}

func scrub(user *models.User) { user.Password, user.RememberToken = "", nil }

func unset(r *web.Request, _ *models.User) *web.Response {
	return web.JSON(models.User{ID: 1, Name: "Taylor"})
}

func numbered(r *web.Request, _ *models.User) *web.Response {
	return web.JSON(models.Numbered{Password: "x"})
}

func starred(r *web.Request, _ *models.User) *web.Response {
	var user models.Pointed
	*user.Password = ""

	return web.JSON(user)
}

func addressed(r *web.Request, user *models.User) *web.Response {
	found := *user
	refresh(&found)

	return web.JSON(found)
}

func refresh(*models.User) {}

func marshaledList(r *web.Request, _ *models.User) *web.Response {
	var all []models.Marshaled

	return web.JSON(all)
}

func copiedValue(r *web.Request, user *models.User) *web.Response {
	found := *user
	log(found)

	return web.JSON(found) // want `models\.User\.Password` `models\.User\.RememberToken`
}

func redirected(r *web.Request, user *models.User) *web.Response {
	return web.Redirect("/users/" + user.AuthIdentifier())
}

// Loop is a pointer to itself.
type Loop *Loop

func looped(_ *web.Request, _ *models.User) *web.Response {
	var loop Loop

	return web.JSON(loop)
}
