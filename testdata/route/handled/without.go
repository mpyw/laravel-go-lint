package handled

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type filter struct {
	Order string `json:"order"`
}

var last string

func orAll(order string) string { return cmp.Or(order, "all") }

func orElse(order func() string) string { return cmp.Or(order(), "all") }

func latest() string { return orAll(last) }

func required(_ *web.Request, order string) *web.Response { return filled(order) }

var lastPage int

var toLastPage = &lastPage

// lookup finds the order with the ID 1, by each of the texts that a handler makes of it.
func lookup(_ context.Context, order string) (string, error) {
	if !slices.Contains([]string{"1", "orders/1", "order:1", "order=1"}, order) {
		return "", &db.NotFoundError{}
	}

	return "first", nil
}

func exists(ctx context.Context, f *filter) error {
	_, err := lookup(ctx, f.Order)

	return err
}

// A slot is a place for a text.
type slot struct{ text *string }

func (s slot) fill() error {
	fill(s.text)

	return nil
}

func first(ctx context.Context) (*filter, error) { return &filter{Order: "1"}, ctx.Err() }

func give(ctx context.Context, f *filter, order string) error {
	f.Order = order

	return exists(ctx, f)
}

func fill(order *string) { *order = orAll(*order) }

// Without are handlers that do without the text that they read, since what is made of it, or of
// its error, gets to where a reader of the function has to look for it.
var Without = []Case{
	// It answers another way without the text.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				if r.PathValue("order") == "" {
					return web.Text("all")
				}
				return web.Text("one")
			})
		}}
	}},
	// The error's comparison is in a variable.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page, err := strconv.Atoi(r.PathValue("order"))
				bad := err != nil
				if bad {
					page = 1
				}
				return web.Text(strconv.Itoa(page))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				_, err := strconv.Atoi(r.PathValue("order"))
				bad := err != nil
				return web.JSON(bad)
			})
		}}
	}},
	// A field gets the text, and is set later.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				var f filter
				f.Order = r.PathValue("order")
				f.Order = cmp.Or(f.Order, "all")
				return filled(f.Order)
			})
		}}
	}},
	// A pointer does, and the variable is looked at.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := "all"
				p := &order
				*p = r.PathValue("order")
				if order == "" {
					order = "all"
				}
				return filled(order)
			})
		}}
	}},
	// The variable's address is given to a function.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := r.PathValue("order")
				fill(&order)
				return filled(order)
			})
		}}
	}},
	{Get: "/orders?order=all", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				f := filter{Order: r.PathValue("order")}
				if err := r.QueryInto(&f); err != nil {
					return web.Fail(err)
				}
				return filled(f.Order)
			})
		}}
	}},
	// A channel, a loop, and a goroutine get it.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				orders := make(chan string, 1)
				orders <- r.PathValue("order")
				return filled(cmp.Or(<-orders, "all"))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := ""
				for _, order = range []string{r.PathValue("order")} {
				}
				return filled(cmp.Or(order, "all"))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				go filled(r.PathValue("order"))
				return web.Text("all")
			})
		}}
	}},
	// A function of the application may have a value in its place.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				return filled(orAll(r.PathValue("order")))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				var or func(string) string = orAll
				return filled(or(r.PathValue("order")))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				return func(order string) *web.Response { return filled(orAll(order)) }(r.PathValue("order"))
			})
		}}
	}},
	// A function gives the number to a variable beside the text, or leaves it as it is.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page := 1
				_, _ = fmt.Sscan(r.PathValue("order"), &page)
				return web.Text(strconv.Itoa(page))
			})
		}}
	}},
	// A literal says whether there is an error.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page, err := strconv.Atoi(r.PathValue("order"))
				if func() bool { return err != nil }() {
					page = 1
				}
				return web.Text(strconv.Itoa(page))
			})
		}}
	}},
	// A literal gives the text, by a result with a name or to another function.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := func() (order string) { order = r.PathValue("order"); return }()
				return filled(cmp.Or(order, "all"))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				return filled(orElse(func() string { return r.PathValue("order") }))
			})
		}}
	}},
	// The text is a case for any other value.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				switch r.PathValue("order") {
				case "latest":
					return web.Text("one")
				default:
					return web.Text("all")
				}
			})
		}}
	}},
	// The number is compared with one, or is at least one.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				if order := r.PathValue("order"); len(order) < 1 {
					return web.Text("all")
				}
				return web.Text("one")
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page, _ := strconv.Atoi(r.PathValue("order"))
				return web.Text(strconv.Itoa(max(page, 1)))
			})
		}}
	}},
	// Another value is in place of it.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				title, ok := map[string]string{"latest": "The latest"}[r.PathValue("order")]
				if !ok {
					title = "all"
				}
				return filled(title)
			})
		}}
	}},
	// The error is looked at in another way.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page, err := strconv.Atoi(r.PathValue("order"))
				if errors.Is(err, strconv.ErrSyntax) {
					page = 1
				}
				return web.Text(strconv.Itoa(page))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				_, err := strconv.Atoi(r.PathValue("order"))
				if (err != nil) && len(r.Header["None"]) > 0 {
					return web.Fail(err)
				}
				return web.Text("all")
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				_, err := strconv.Atoi(r.PathValue("order"))
				if err != nil && err.Error() == "none" {
					return web.Fail(err)
				}
				return web.Text("all")
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				_, err := strconv.Atoi(r.PathValue("order"))
				wrong := []error{err}
				return web.JSON(len(wrong))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				_, err := strconv.Atoi(r.PathValue("order"))
				slog.Info("read", "wrong", err)
				return web.Text("all")
			})
		}}
	}},
	// It leaves only the loop for the error.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page := 1
				for range 1 {
					n, err := strconv.Atoi(r.PathValue("order"))
					if err != nil {
						break
					}
					page = n
				}
				return web.Text(strconv.Itoa(page))
			})
		}}
	}},
	// A variable of the package has it.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				last = r.PathValue("order")
				return filled(latest())
			})
		}}
	}},
	// A switch of its type has it.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				switch order := any(r.PathValue("order")).(type) {
				default:
					return web.JSON(order)
				}
			})
		}}
	}},
	// The text is added to another.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := "all"
				order += r.PathValue("order")
				return filled(order)
			})
		}}
	}},
	// A response that refuses is let go.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				if filled(r.PathValue("order")) == nil {
					return web.Text("one")
				}
				return web.Text("all")
			})
		}}
	}},
	// Input is bound to what the pointer points to.
	{Get: "/orders?order=all", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				f := &filter{Order: r.PathValue("order")}
				if err := r.QueryInto(f); err != nil {
					return web.Fail(err)
				}
				return filled(f.Order)
			})
		}}
	}},
	// The number goes to a variable by another name of it, to one of the package, and to a field.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page := 1
				p := &page
				_, _ = fmt.Sscan(r.PathValue("order"), p)
				return web.Text(strconv.Itoa(page))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				_, _ = fmt.Sscan(r.PathValue("order"), &lastPage)
				return web.Text(strconv.Itoa(lastPage))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				_, _ = fmt.Sscan(r.PathValue("order"), toLastPage)
				return web.Text(strconv.Itoa(lastPage))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				var page struct{ Number int }
				_, _ = fmt.Sscan(r.PathValue("order"), &page.Number)
				return web.Text(strconv.Itoa(page.Number))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				var p, other = toLastPage, 0
				_, _ = fmt.Sscan(r.PathValue("order"), p)
				return web.Text(strconv.Itoa(lastPage + other))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				for _, p := range []*int{toLastPage} {
					_, _ = fmt.Sscan(r.PathValue("order"), p)
				}
				return web.Text(strconv.Itoa(lastPage))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				p, _ := map[string]*int{"page": toLastPage}["page"]
				_, _ = fmt.Sscan(r.PathValue("order"), p)
				return web.Text(strconv.Itoa(lastPage))
			})
		}}
	}},
	// A struct holds the address of the variable.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := r.PathValue("order")
				if err := (slot{&order}).fill(); err != nil {
					return web.Fail(err)
				}
				return filled(order)
			})
		}}
	}},
	// The struct holds the address as a pointer of the same type.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := r.PathValue("order")
				if err := (slot{(*string)(&order)}).fill(); err != nil {
					return web.Fail(err)
				}
				return filled(order)
			})
		}}
	}},
	// The text of nothing is a dot.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order := path.Base(r.PathValue("order"))
				if order == "." {
					return web.Text("all")
				}
				return web.Text(order)
			})
		}}
	}},
	// The text is asked for where a method put it.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				query := url.Values{}
				query.Set("order", r.PathValue("order"))
				if query.Get("order") == "" {
					return web.Text("all")
				}
				return web.Text(query.Encode())
			})
		}}
	}},
	// It answers another way for one kind of error, and fails for the others.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order, err := lookup(r.Context(), r.PathValue("order"))
				if errors.Is(err, sql.ErrNoRows) {
					return web.Text("all")
				}
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order, err := lookup(r.Context(), r.PathValue("order"))
				if errors.Is(err, sql.ErrNoRows) {
					if order == "" {
						return web.Text("all")
					}
					return web.Fail(err)
				}
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order, err := lookup(r.Context(), r.PathValue("order"))
				all := web.Text("all")
				if errors.Is(err, sql.ErrNoRows) {
					return all
				}
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order, err := lookup(r.Context(), r.PathValue("order"))
				if errors.Is(err, sql.ErrNoRows) {
					return web.Text("all").WithStatus(http.StatusOK)
				}
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				order, err := lookup(r.Context(), r.PathValue("order"))
				none := errors.Is(err, sql.ErrNoRows)
				if err != nil && !none {
					return web.Fail(err)
				}
				return web.JSON(order)
			})
		}}
	}},
	// It fails for one kind of error, and goes on after the others.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page, err := strconv.Atoi(r.PathValue("order"))
				if errors.Is(err, strconv.ErrRange) {
					return web.Abort(http.StatusBadRequest)
				}
				return web.Text(strconv.Itoa(page))
			})
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", func(r *web.Request) *web.Response {
				page, err := strconv.Atoi(r.PathValue("order"))
				if errors.Is(err, strconv.ErrRange) {
					return web.Abort(http.StatusBadRequest)
				}
				size, err := strconv.Atoi("1")
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(strconv.Itoa(page + size))
			})
		}}
	}},
}

// Needing are handlers that need it, and look at it in more than one step.
var Needing = []Case{
	// It is made into another text, a list, and a struct.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order := strings.TrimSpace((r.PathValue("order")))
				orders := []string{order}
				return filled(filter{Order: orders[0][0:]}.Order)
			})
		}}
	}},
	// It is assigned over nothing, and once more.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				var order string
				order = r.PathValue("order")
				order = strings.ToLower(order)
				return filled(string([]byte(order)))
			})
		}}
	}},
	// The function leaves for the error, and for a number that is too small.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				var id, err = strconv.Atoi(r.PathValue("order"))
				if id < 1 || err != nil {
					slog.Info("wrong", "error", err)
					return web.Abort(http.StatusNotFound)
				}
				_, err = strconv.Atoi("1")
				return web.Text(strconv.Itoa(id))
			})
		}}
	}},
	// It leaves for a response.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				if res := filled(r.PathValue("order")); res != nil {
					return res
				}
				return web.Text("all")
			})
		}}
	}},
	// A function gets the request beside it.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				return required(r, r.PathValue("order"))
			})
		}}
	}},
	// It compares the text with another.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				if order := r.PathValue("order"); !(order == "first") {
					return web.Abort(http.StatusNotFound)
				}
				return web.Text("first")
			})
		}}
	}},
	// It logs the text too, before it needs it and in the branch for the error.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				id := r.PathValue("order")
				slog.Info("show", "id", id)
				order, err := lookup(r.Context(), id)
				if err != nil {
					slog.Error("show", "id", id, "error", err)
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				id := r.PathValue("order")
				log.Printf("show %s", id)
				return filled(id)
			})
		}}
	}},
	// It makes a longer text of it.
	{Get: "/orders/1", Body: "Order ", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				return web.Text(fmt.Sprintf("Order %s", r.PathValue("order")))
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := lookup(r.Context(), fmt.Sprintf("order:%s", r.PathValue("order")))
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := lookup(r.Context(), path.Join("orders", r.PathValue("order")))
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := lookup(r.Context(), filepath.ToSlash(filepath.Join("orders", r.PathValue("order"))))
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				return filled(url.PathEscape(r.PathValue("order")))
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				query := url.Values{}
				query.Set("order", r.PathValue("order"))
				order, err := lookup(r.Context(), query.Encode())
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	// It gives a function a struct with the text, which it doesn't read again.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				if err := exists(r.Context(), &filter{Order: r.PathValue("order")}); err != nil {
					return web.Fail(err)
				}
				return web.Text("done")
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				f := &filter{Order: r.PathValue("order")}
				if err := exists(r.Context(), f); err != nil {
					return web.Fail(err)
				}
				return web.Text("done")
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				f := filter{Order: r.PathValue("order")}
				if err := exists(r.Context(), &f); err != nil {
					return web.Fail(err)
				}
				return web.Text("done")
			})
		}}
	}},
	// Nor does it read what it found with another function again.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				f, err := first(r.Context())
				if err != nil {
					return web.Fail(err)
				}
				if err := give(r.Context(), f, r.PathValue("order")); err != nil {
					return web.Fail(err)
				}
				return web.Text("done")
			})
		}}
	}},
	// A model that is stored keeps the text.
	{Get: "/orders/1", Body: "Order ", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order := &Order{Slug: r.PathValue("order")}
				if err := model.Create(r.Context(), order); err != nil {
					return web.Fail(err)
				}
				return web.Text("Order " + order.Slug)
			})
		}}
	}},
	// A function of the framework gives the error of the one that it is given.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := db.TransactionValue(r.Context(), func(ctx context.Context) (string, error) {
					return lookup(ctx, r.PathValue("order"))
				})
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	// It logs the error of the kind that it has a failure for.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := lookup(r.Context(), r.PathValue("order"))
				if db.IsNotFound(err) {
					slog.Info("no order", "error", err)
					return web.Abort(http.StatusNotFound)
				}
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	// It has a failure of its own for one kind of error.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := lookup(r.Context(), r.PathValue("order"))
				if db.IsNotFound(err) {
					slog.Info("no order")
					return web.Abort(http.StatusNotFound)
				}
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := lookup(r.Context(), r.PathValue("order"))
				if (errors.Is(err, sql.ErrNoRows)) || order == "none" {
					return web.JSON("none").WithStatus(http.StatusNotFound)
				} else if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := lookup(r.Context(), r.PathValue("order"))
				switch {
				case errors.Is(err, sql.ErrNoRows):
					return web.Fail(err)
				case err != nil:
					return web.Abort(http.StatusInternalServerError)
				case order == "none":
					return web.Text("none")
				}
				return web.Text(order)
			})
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				order, err := func() (string, error) {
					order, err := lookup(r.Context(), r.PathValue("order"))
					if errors.Is(err, sql.ErrNoRows) {
						return "", fmt.Errorf("no order: %w", err)
					}
					if err != nil {
						return "", err
					}
					return order, nil
				}()
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(order)
			})
		}}
	}},
	// Its cases are conditions.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
				switch id := r.PathValue("order"); {
				case id == "first":
					return web.Text("first")
				default:
					return web.Abort(http.StatusNotFound)
				}
			})
		}}
	}},
}
