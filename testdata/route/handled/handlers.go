package handled

import (
	"cmp"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"go.laravel.com/db"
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

func byTypo(r *web.Request) *web.Response { return filled(r.PathValue("invocie")) }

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

func byModelOf(r *web.Request) *web.Response {
	order, err := model.FromRoute[Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(order.Slug)
}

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
func find(r model.Request) (Order, error) {
	order, err := model.FromRoute[Order](r)

	return order, err
}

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
	if order.ID, err = r.PathInt("order"); err != nil || order.ID < 1 {
		return Order{}, err
	}

	return order, nil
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

// zeroByValue does too, for one that it found by a text.
func zeroByValue(r *web.Request) *web.Response {
	order, err := model.Query[Order]().WhereEq("id", r.PathValue("order")).First(r)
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
	var order, err = strconv.Atoi(r.PathValue("order"))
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

func numbered(r *web.Request) *web.Response {
	if order, err := strconv.Atoi(r.PathValue("order")); err == nil {
		return web.Text(strconv.Itoa(order))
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

// The functions below may serve a route without the parameter: what they read is only a text,
// or they do something else with the error than to fail with it.

// sidebar marks the conversation that is open, on every page of them.
func sidebar(r *web.Request) []bool {
	open := r.PathValue("conversation")

	return []bool{open == "1", open == "2"}
}

func ofSidebar(r *web.Request) *web.Response { return web.JSON(sidebar(r)) }

func props(r *web.Request) map[string]any { return map[string]any{"team": r.PathValue("team")} }

func ofProps(r *web.Request) *web.Response { return web.JSON(props(r)) }

func logs(r *web.Request) { slog.Info("seen", "team", r.PathValue("team")) }

func ofLog(r *web.Request) *web.Response {
	logs(r)

	return web.Text("logged")
}

// missing gives nil for a team that isn't there.
func missing(r *web.Request) (*Team, error) {
	team, err := model.FromRoute[Team](r)
	var none *db.NotFoundError
	if errors.As(err, &none) {
		return nil, nil
	}

	return &team, err
}

func ofMissing(r *web.Request) *web.Response { return found(missing(r)) }

// swallowed gives nil for each error.
func swallowed(r *web.Request) (*Team, error) {
	team, err := model.FromRoute[Team](r)
	if err != nil {
		return nil, nil
	}

	return &team, nil
}

func ofSwallowed(r *web.Request) *web.Response { return found(swallowed(r)) }

func blank(r *web.Request) int64 {
	id, _ := r.PathInt("team")

	return id
}

func ofBlank(r *web.Request) *web.Response { return web.JSON(blank(r)) }

// dropped is a handler that drops the error itself.
func dropped(r *web.Request) *web.Response {
	team, _ := model.FromRoute[Team](r)

	return web.JSON(team)
}

// told tells whether the team is there.
func told(r *web.Request) (Team, bool) {
	team, err := model.FromRoute[Team](r)

	return team, !errors.Is(err, errOther)
}

var errOther = errors.New("other")

func ofTold(r *web.Request) *web.Response {
	team, ok := told(r)

	return web.JSON([]any{team, ok})
}

// late does something before it looks at the error.
func late(r *web.Request) (Team, error) {
	team, err := model.FromRoute[Team](r)
	team.ID++
	err = errors.Join(nil)

	return team, err
}

func ofLate(r *web.Request) *web.Response { return found(late(r)) }

// given gives the error to another function.
func given(r *web.Request) *web.Response { return orNone(model.FromRoute[Team](r)) }

func orNone(team Team, err error) *web.Response {
	if err != nil {
		return web.Text("none")
	}

	return web.JSON(team)
}

func ofGiven(r *web.Request) *web.Response {
	res := given(r)

	return res
}

// branched looks at the kind of the error before it leaves.
func branched(r *web.Request) (Team, error) {
	team, err := model.FromRoute[Team](r)
	if err != nil {
		if errors.As(err, new(*db.NotFoundError)) {
			return team, nil
		}

		return team, err
	}

	return team, nil
}

func ofBranched(r *web.Request) *web.Response { return found(branched(r)) }

// parsed tells its caller whether there was a number, and gives it no error.
func parsed(r *web.Request) (int64, bool) {
	id, err := r.PathInt("team")

	return id, err == nil
}

func ofParsed(r *web.Request) *web.Response {
	id, ok := parsed(r)

	return web.JSON([]any{id, ok})
}

// bare leaves without an error, and does nothing for one that it only sees.
func bare(r *web.Request) {
	if _, err := r.PathInt("team"); err != nil {
		return
	}
	if _, err := r.PathInt("team"); err != nil {
	}
	_, err := r.PathInt("team")
	_ = err
	_, _ = r.PathInt("team")
}

func ofBare(r *web.Request) *web.Response {
	bare(r)

	return web.Text("bare")
}

// unread leaves without saying what it has.
func unread(r *web.Request) (id int64, err error) {
	id, err = r.PathInt("team")
	return
}

func ofUnread(r *web.Request) *web.Response { return found(unread(r)) }

// inTeam looks for the order of a team.
func inTeam(r *web.Request) *web.Response {
	team, err := r.PathInt("team")
	if err != nil {
		return web.Fail(err)
	}

	return found(model.Query[Order]().Where("id", ">=", team).FromRoute(r))
}

// The two functions below call each other.
func ping(r *web.Request) (Order, error) {
	if order, err := pong(r); err != nil {
		return order, err
	}

	return find(r)
}

func pong(r *web.Request) (Order, error) {
	if r == other {
		return ping(r)
	}

	return find(r)
}

// The functions below read a parameter in code that may not run.

// branching does in a branch.
func branching(r *web.Request) error {
	if r.RouteIs("shop.*") {
		if _, err := r.PathInt("order"); err != nil {
			return err
		}
	}

	return nil
}

func ofBranching(r *web.Request) *web.Response { return found(0, branching(r)) }

// ranging does in a loop.
func ranging(r *web.Request) error {
	for range r.Header["None"] {
		if _, err := r.PathInt("order"); err != nil {
			return err
		}
	}

	return nil
}

func ofRanging(r *web.Request) *web.Response { return found(0, ranging(r)) }

// counting does in a loop with a counter.
func counting(r *web.Request) error {
	for i := 0; i < 0; i++ {
		if _, err := r.PathInt("order"); err != nil {
			return err
		}
	}

	return nil
}

func ofCounting(r *web.Request) *web.Response { return found(0, counting(r)) }

// selecting does in a select.
func selecting(r *web.Request) error {
	select {
	case <-r.Done():
		if _, err := r.PathInt("order"); err != nil {
			return err
		}
	default:
	}

	return nil
}

func ofSelecting(r *web.Request) *web.Response { return found(0, selecting(r)) }

// switching does in a switch.
func switching(r *web.Request) error {
	switch {
	case r.RouteIs("shop.*"):
		if _, err := r.PathInt("order"); err != nil {
			return err
		}
	}

	return nil
}

func ofSwitching(r *web.Request) *web.Response { return found(0, switching(r)) }

// literal does in a literal.
func literal(r *web.Request) error {
	_ = func() (Order, error) { return model.FromRoute[Order](r) }

	return nil
}

func ofLiteral(r *web.Request) *web.Response { return found(0, literal(r)) }

func ordered(r *web.Request) error {
	_, err := model.FromRoute[Order](r)

	return err
}

// lazy calls in the right side of an operator, so that its caller gets no error,
// and the call may not run.
func lazy(r *web.Request) error {
	if r.RouteIs("shop.*") && ordered(r) != nil {
		return nil
	}

	return nil
}

func ofLazy(r *web.Request) *web.Response { return found(0, lazy(r)) }

// changed reads another request.
func changed(r *web.Request) *web.Response {
	r = other
	if r == nil {
		return web.Text("none")
	}

	return filled(r.PathValue("order"))
}

var other *web.Request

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

var _ = ping

// Nested registers the routes of the router that it is given.
func Nested(_ string, route *routing.Router) { route.Get("/nested/{id}", byNested) } // want `handled\.byNested always gets an empty "order" at example\.com/app/route/handled/handlers\.go:626, since its route GET /shop/nested/\{id\} has only \{id\}$`

// Grouped does too, for Group.
func Grouped(route *routing.Router) { route.Get("/grouped/{id}", inGroup) } // want `handled\.inGroup always gets an empty "order" at example\.com/app/route/handled/handlers\.go:624, since its route GET /grouped/\{id\} has only \{id\}$`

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
