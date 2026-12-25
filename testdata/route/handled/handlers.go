package handled

import (
	"cmp"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func found[T any](_ T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("found")
}

func second[T any](_ T, err error) error { return err }

// filled answers with a 404 when a value that was read is empty.
func filled(value string) *web.Response {
	if value == "" {
		return web.Abort(http.StatusNotFound)
	}

	return web.Text("filled")
}

func byModel(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }

func byID(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "id")) }

func byNumber(r *web.Request) *web.Response { return found(r.PathInt("order")) }

func bySlug(r *web.Request) *web.Response {
	return found(model.FromRouteBy[Order](r, "slug", "slug"))
}

func byValue(r *web.Request) *web.Response { return filled(r.PathValue("order_id")) }

func byTypo(r *web.Request) *web.Response { return filled(r.PathValue("oder")) }

func byKey(r *web.Request) *web.Response { return filled(r.PathValue("id")) }

func byArticle(r *web.Request) *web.Response { return found(model.FromRoute[Article](r)) }

func byArticleID(r *web.Request) *web.Response {
	return found(model.FromRoute[Article](r, "article"))
}

func byTeam(r *web.Request) *web.Response { return found(model.FromRoute[Team](r)) }

func byQuery(r *web.Request) *web.Response {
	return found(model.Query[Order]().WhereEq("slug", "first").FromRoute(r))
}

// A wizard reads one parameter in a branch, and one in a literal.
func wizard(r *web.Request) *web.Response {
	if r.Method == http.MethodGet {
		return func() *web.Response { return filled(r.PathValue("step")) }()
	}

	return nil
}

// both reads the parameter that its route has, and another.
func both(r *web.Request) *web.Response {
	if order, err := r.PathInt("id"); err != nil || order != 1 {
		return web.Text("no order")
	}

	return byModelOf(r)
}

func byModelOf(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "order")) }

// twice reads one parameter in two ways.
func twice(r *web.Request) *web.Response {
	_ = r.PathValue("order")

	return found(r.PathInt("order"))
}

// Orders holds handlers.
type Orders struct{ shown int }

// Show reads the name that the route gives the parameter in no case.
func (o *Orders) Show(r *web.Request) *web.Response {
	return found(model.FromRoute[Order](r, "id"))
}

// An Alias is another name of Orders, which a method may have.
type Alias = Orders

// Edit reads nothing that the route has.
func (*Alias) Edit(r *web.Request) *web.Response { return found(r.PathInt("line")) }

// find is what more than one handler may call.
func find(r model.Request) (Order, error) { return model.FromRoute[Order](r) }

func below(r *web.Request) *web.Response { return found(find(r)) }

// deeper gives its request to a function that does the same.
func deeper(r *web.Request) *web.Response { return found(checked(r, "orders")) }

func checked(r *web.Request, _ string) (Order, error) {
	if denied := deny(r); denied != nil {
		return Order{}, nil
	}
	order, err := find(r)
	if err != nil {
		return order, err
	}
	value, err := r.PathInt("order")
	order.ID = value

	return order, err
}

// deny refuses no request here.
func deny(*web.Request) *web.Response { return nil }

// zero compares a field of the order that it found.
func zero(r *web.Request) *web.Response {
	order, err := model.FromRoute[Order](r)
	if err != nil {
		return web.Fail(err)
	}
	if order.Slug == "" {
		return web.Text("no slug")
	}

	return web.Text(order.Slug)
}

// The handlers below do without the parameter, or may have it.

func compared(r *web.Request) *web.Response {
	order := r.PathValue("order")
	if order == "" {
		order = "all"
	}

	return web.Text(order)
}

func comparedFirst(r *web.Request) *web.Response {
	if "" != r.PathValue("order") {
		return web.Text("one")
	}

	return web.Text("all")
}

func counted(r *web.Request) *web.Response {
	if len(r.PathValue("order")) > 0 {
		return web.Text("one")
	}

	return web.Text("all")
}

func ored(r *web.Request) *web.Response {
	return web.Text(cmp.Or(r.PathValue("order"), "all"))
}

func switched(r *web.Request) *web.Response {
	switch r.PathValue("order") {
	case "":
		return web.Text("all")
	default:
		return web.Text("one")
	}
}

func defaulted(r *web.Request) *web.Response {
	var order, err = r.PathInt("order")
	if err != nil {
		order = 1
	}

	return web.Text(string(rune(order)))
}

func succeeded(r *web.Request) *web.Response {
	if order, err := model.FromRoute[Order](r); err == nil {
		return web.Text(order.Slug)
	}

	return web.Text("all")
}

func zeroed(r *web.Request) *web.Response {
	order, _ := r.PathInt("order")
	if order == 0 {
		return web.Text("all")
	}

	return web.Text("one")
}

func optionally(r *web.Request) *web.Response {
	if order, err := find(r); err == nil {
		return web.Text(order.Slug)
	}

	return web.Text("all")
}

// either reads the parameter that its route has.
func either(r *web.Request) (Order, error) {
	if r.RouteIs("shop.*") {
		return model.FromRoute[Order](r)
	}

	return model.FromRoute[Order](r, "id")
}

func eitherWay(r *web.Request) *web.Response { return found(either(r)) }

// early leaves before the read where the route has no order.
func early(r *web.Request) (Order, error) {
	if !r.RouteIs("shop.*") {
		return Order{}, nil
	}

	return model.FromRoute[Order](r)
}

func leaving(r *web.Request) *web.Response { return found(early(r)) }

// The functions below read a parameter in code that may not run.

// lazy does in the right side of an operator.
func lazy(r *web.Request) error {
	if r.RouteIs("shop.*") && filled(r.PathValue("order")) == nil {
		return nil
	}

	return nil
}

func ofLazy(r *web.Request) *web.Response { return found(0, lazy(r)) }

// branching does in a branch.
func branching(r *web.Request) error {
	if r.RouteIs("shop.*") {
		_ = r.PathValue("order")
	}

	return nil
}

func ofBranching(r *web.Request) *web.Response { return found(0, branching(r)) }

// ranging does in a loop.
func ranging(r *web.Request) error {
	for range r.Header["None"] {
		_ = r.PathValue("order")
	}

	return nil
}

func ofRanging(r *web.Request) *web.Response { return found(0, ranging(r)) }

// counting does in a loop with a counter.
func counting(r *web.Request) error {
	for i := 0; i < 0; i++ {
		_ = r.PathValue("order")
	}

	return nil
}

func ofCounting(r *web.Request) *web.Response { return found(0, counting(r)) }

// selecting does in a select.
func selecting(r *web.Request) error {
	select {
	case <-r.Done():
		_ = r.PathValue("order")
	default:
	}

	return nil
}

func ofSelecting(r *web.Request) *web.Response { return found(0, selecting(r)) }

// switching does in a switch.
func switching(r *web.Request) error {
	switch {
	case r.RouteIs("shop.*"):
		_ = r.PathValue("order")
	}

	return nil
}

func ofSwitching(r *web.Request) *web.Response { return found(0, switching(r)) }

// deferring does in a literal.
func deferring(r *web.Request) error {
	_ = func() string { return r.PathValue("order") }

	return nil
}

func ofDeferring(r *web.Request) *web.Response { return found(0, deferring(r)) }

// changed reads another request.
func changed(r *web.Request) *web.Response {
	r = other
	if r == nil {
		return web.Text("none")
	}

	return byKeyOf(r)
}

var other *web.Request

func byKeyOf(r *web.Request) *web.Response { return filled(r.PathValue("order")) }

// another reads a request that it isn't given.
func another(r *web.Request) *web.Response {
	if other != nil {
		return filled(other.PathValue("order") + r.PathValue("id"))
	}

	return web.Text("none")
}

// again calls itself.
func again(r *web.Request) *web.Response {
	if r.PathValue("id") == "2" {
		return again(r)
	}

	return found(r.PathInt("id"))
}

// named reads a parameter whose name isn't certain.
func named(r *web.Request) *web.Response { return web.Text(r.PathValue(name) + "read") }

var name = "order"

// unnamed can't read its request.
func unnamed(*web.Request) *web.Response { return web.Text("unnamed") }

// shared is the handler of two routes, and wrapped is given to another function.
func shared(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }

// ofTwo and the two below are the handlers of two routes without the parameter.
func ofTwo(r *web.Request) *web.Response { return filled(r.PathValue("order")) }

func ofTwoIDs(r *web.Request) *web.Response { return found(r.PathInt("order")) }

func ofTwoNames(r *web.Request) *web.Response { return found(r.PathInt("order")) }

func byRead(value string) *web.Response { return web.Text("read " + value) }

func wrapped(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }

func logged(handler web.Handler) web.Handler {
	return func(r *web.Request) *web.Response { return handler(r) }
}

// called is a handler that another one calls.
func called(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }

func calling(r *web.Request) *web.Response { return called(r) }

// Nested registers the routes of the router that it is given.
func Nested(_ string, route *routing.Router) { route.Get("/nested/{id}", byNested) } // want `handled\.byNested always gets an empty "order" at example\.com/app/route/handled/handlers\.go:385, since its route GET /shop/nested/\{id\} has only \{id\}$`

// Grouped does too, for Group.
func Grouped(route *routing.Router) { route.Get("/grouped/{id}", inGroup) } // want `handled\.inGroup always gets an empty "order" at example\.com/app/route/handled/handlers\.go:383, since its route GET /grouped/\{id\} has only \{id\}$`

func inGroup(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }

func byNested(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }

func tenant(route *routing.Router) { route.Get("/orders", ofTenant) }

func ofTenant(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }

func ofTenants(route *routing.Router) { route.Get("/orders", inTenants) }

func inTenants(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }

func listed(route *routing.Router) { route.Get("/listed/{id}", inList) }

func inList(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }

func recursive(route *routing.Router) {
	route.Get("/{id}", inRecursion)
	if other != nil {
		return
	}
	recursive(route)
}

func inRecursion(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }

// mixed is given two routers, and it can't be told what under adds to one.
func mixed(route *routing.Router) { route.Get("/mixed", inMix) }

func under(route *routing.Router) *routing.Router { return route.Prefix("/by/{order}") }

func inMix(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }

func domained(route *routing.Router) { route.Get("/orders", inDomain) }

func inDomain(r *web.Request) *web.Response { return filled(r.PathValue("order")) }
