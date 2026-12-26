// Package handled holds the cases of handlers that read a parameter of their route. The oracle
// sends a request to each. The handler of one with a want gets an empty parameter, and answers
// with a 404, though its order is there. One without a want answers with a 200.
package handled

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/handled/aliased"
)

// An Order has the ID 1 and the slug first.
type Order struct {
	ID   int64
	Slug string
}

// An Article has the same, and is found by its slug.
type Article struct {
	ID   int64
	Slug string
}

// RouteKeyName names the column that FromRoute looks in, and not the parameter.
func (Article) RouteKeyName() string { return "slug" }

// A Team has the ID 1 too.
type Team struct{ ID int64 }

// A Case is the routes of an application, and the path of a request to it.
type Case struct {
	Get    string
	Routes func() laravel.Routes
	// At names the function that has the want, when that isn't Routes.
	At string
	// Body is the answer of a handler with a want that fails without a 404.
	Body string
}

// Cases each register the routes of one handler.
var Cases = []Case{
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Health: "/up", Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", byModel) // want `handled\.byModel always gets an empty "order" at example\.com/app/route/handled/handlers\.go:33, since its route GET /orders/\{id\} has only \{id\}: pass "id" to FromRoute$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "id")) })
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) })
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "id")) }) // want `the handler always gets an empty "id", since its route GET /orders/\{order\} has only \{order\}: pass "order" to FromRoute$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			orders := &Orders{}
			route.Get("/orders/{order}", orders.Show) // want `the Show method of handled\.Orders always gets an empty "id" at example\.com/app/route/handled/handlers\.go:100, since its route GET /orders/\{order\} has only \{order\}: pass "order" to FromRoute$`
		}}
	}},
	// It reads one parameter in two ways, so no one change is enough.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Match([]string{"get", "post"}, "/orders/{id}", twice) // want `handled\.twice always gets an empty "order" at example\.com/app/route/handled/handlers\.go:90, since its route GET\|POST /orders/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { return found(r.PathInt("id")) })
		}}
	}},
	{Get: "/shop/orders/1/lines", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Prefix("/shop").Group(func(route *routing.Router) {
				route.Prefix("/orders/{id}").Any("/lines", byNumber) // want `handled\.byNumber always gets an empty "order" at example\.com/app/route/handled/handlers\.go:37, since its route ANY /shop/orders/\{id\}/lines has only \{id\}: read "id"$`
			})
		}}
	}},
	// The segment holds an ID, and the handler looks for a slug.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", bySlug) // want `handled\.bySlug always gets an empty "slug" at example\.com/app/route/handled/handlers\.go:40, since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/orders/first", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order:slug}", func(r *web.Request) *web.Response { return found(model.FromRouteBy[Order](r, "slug", "slug")) }) // want `the handler always gets an empty "slug", since its route GET /orders/\{order:slug\} has only \{order\}: pass "order" to FromRouteBy$`
		}}
	}},
	{Get: "/orders/first", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order:slug}", func(r *web.Request) *web.Response { return found(model.FromRouteBy[Order](r, "order", "slug")) })
		}}
	}},
	// FromRoute finds the order by the field of the route.
	{Get: "/orders/first", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order:slug}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "id")) }) // want `the handler always gets an empty "id", since its route GET /orders/\{order:slug\} has only \{order\}: pass "order" to FromRoute$`
		}}
	}},
	{Get: "/orders/first", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order:slug}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "order")) })
		}}
	}},
	// The segment holds a slug, which isn't what the handler reads.
	{Get: "/orders/first", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order:slug}", byKey) // want `handled\.byKey always gets an empty "id" at example\.com/app/route/handled/handlers\.go:47, since its route GET /orders/\{order:slug\} has only \{order\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{orderId}", byValue) // want `handled\.byValue always gets an empty "order_id" at example\.com/app/route/handled/handlers\.go:43, since its route GET /orders/\{orderId\} has only \{orderId\}: read "orderId"$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{invoice}", byTypo) // want `handled\.byTypo always gets an empty "invocie" at example\.com/app/route/handled/handlers\.go:45, since its route GET /orders/\{invoice\} has only \{invoice\}: read "invoice"$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order}", func(r *web.Request) *web.Response { return filled(r.PathValue("orderId")) }) // want `the handler always gets an empty "orderId", since its route GET /orders/\{order\} has only \{order\}: read "order"$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{orderId}", func(r *web.Request) *web.Response { return filled(r.PathValue("order")) }) // want `the handler always gets an empty "order", since its route GET /orders/\{orderId\} has only \{orderId\}: read "orderId"$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{orderId}", func(r *web.Request) *web.Response { return filled(r.PathValue("orderId")) })
		}}
	}},
	// An article is found by its slug, and the route holds an ID.
	{Get: "/articles/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/articles/{id}", byArticle) // want `handled\.byArticle always gets an empty "article" at example\.com/app/route/handled/handlers\.go:49, since its route GET /articles/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/articles/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/articles/{article_id}", byArticleID) // want `handled\.byArticleID always gets an empty "article" at example\.com/app/route/handled/handlers\.go:52, since its route GET /articles/\{article_id\} has only \{article_id\}$`
		}}
	}},
	// The handler is on the wrong route. The ID is that of an order.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", byTeam) // want `handled\.byTeam always gets an empty "team" at example\.com/app/route/handled/handlers\.go:55, since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order}", func(r *web.Request) *web.Response { return filled(r.PathValue("id")) }) // want `the handler always gets an empty "id", since its route GET /orders/\{order\} has only \{order\}$`
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", byQuery) // want `handled\.byQuery always gets an empty "order" at example\.com/app/route/handled/handlers\.go:58, since its route GET /orders has no parameters$`
		}}
	}},
	{Get: "/teams/1/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/teams/{team}/orders/{id}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }) // want `the handler always gets an empty "order", since its route GET /teams/\{team\}/orders/\{id\} has only \{team\} and \{id\}$`
		}}
	}},
	{Get: "/teams/1/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/teams/{team}/orders/{id}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "id")) })
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", both) // want `handled\.both always gets an empty "order" at example\.com/app/route/handled/handlers\.go:80, since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", wizard) // want `handled\.wizard always gets an empty "step" at example\.com/app/route/handled/handlers\.go:64, since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	// Another handler may call find for a route that has the order.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", below) // want `handled\.below always gets an empty "order" at example\.com/app/route/handled/handlers\.go:111, since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", deeper) // want `handled\.deeper always gets an empty "order" at example\.com/app/route/handled/handlers\.go:111, since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", zero) // want `handled\.zero always gets an empty "order" at example\.com/app/route/handled/handlers\.go:141, since its route GET /orders/\{id\} has only \{id\}: pass "id" to FromRoute$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r, "purchase")) }) // want `the handler always gets an empty "purchase", since its route GET /orders/\{order\} has only \{order\}: pass "order" to FromRoute$`
		}}
	}},
	{Get: "/latest", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			latest := func(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }
			route.Get("/latest", latest)
		}}
	}},
	// Two routes, neither of which has the parameter.
	{Get: "/latest", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/latest", ofTwo) // want `handled\.ofTwo always gets an empty "order" at example\.com/app/route/handled/handlers\.go:597, since its routes GET /latest and GET /orders/\{id\} don't have it$`
			route.Get("/orders/{id}", ofTwo)
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", ofTwoIDs) // want `handled\.ofTwoIDs always gets an empty "order" at example\.com/app/route/handled/handlers\.go:599, since its routes GET /orders/\{id\} and GET /orders/\{id\}/lines don't have it: read "id"$`
			route.Get("/orders/{id}/lines", ofTwoIDs)
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", shared)
			route.Get("/orders/{order}", shared)
		}}
	}},
	// Resource names the parameter after itself.
	{Get: "/web-orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Resource("web-orders", routing.Resource{
				Index:   nil,
				Show:    func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }, // want `the handler always gets an empty "order", since its route GET /web-orders/\{web_order\} has only \{web_order\}$`
				Destroy: func(r *web.Request) *web.Response { return byRead(r.PathValue("web_order")) },
			})
		}}
	}},
	{Get: "/web-orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Resource("web-orders", routing.Resource{
				Show:      func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) },
				Parameter: "order",
			})
		}}
	}},
	{Get: "/web-orders/1/edit", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Resource("/web-orders/", routing.Resource{
				Edit:      func(r *web.Request) *web.Response { return found(r.PathInt("web_order")) }, // want `the handler always gets an empty "web_order", since its route GET /web-orders/\{order\}/edit has only \{order\}$`
				Parameter: "order",
			})
		}}
	}},
	{Get: "/web-orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Resource("web-orders", routing.Resource{
				Show:      func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) },
				Parameter: name,
			})
		}}
	}},
	{Get: "/cart", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Singleton("cart", routing.Singleton{
				Show: func(r *web.Request) *web.Response { return found(r.PathInt("cart")) }, // want `the handler always gets an empty "cart", since its route GET /cart has no parameters$`
			})
		}}
	}},
	{Get: "/cart", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			cart := routing.Singleton{Show: func(r *web.Request) *web.Response { return byRead(r.PathValue("cart")) }}
			route.Singleton("cart", cart)
		}}
	}},
	// The API has a prefix, which may have the parameter.
	{Get: "/api/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { return found(r.PathInt("order")) }) // want `the handler always gets an empty "order", since its route GET /api/orders/\{id\} has only \{id\}: read "id"$`
		}}
	}},
	{Get: "/v1/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{APIPrefix: "v1", API: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { return found(r.PathInt("order")) }) // want `the handler always gets an empty "order", since its route GET /v1/orders/\{id\} has only \{id\}: read "id"$`
		}}
	}},
	{Get: "/orders/1/lines", Routes: func() laravel.Routes {
		return laravel.Routes{APIPrefix: "/orders/{order}", API: func(route *routing.Router, _ *config.Config) {
			route.Get("/lines", func(r *web.Request) *web.Response { return found(r.PathInt("order")) })
		}}
	}},
	{Get: "/orders/1/lines", Routes: func() laravel.Routes {
		return laravel.Routes{APIPrefix: prefix, API: func(route *routing.Router, _ *config.Config) {
			route.Get("/lines", func(r *web.Request) *web.Response { return found(r.PathInt("order")) })
		}}
	}},
	// A domain has parameters too.
	{Get: "http://first.example.com/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Domain("{team}.example.com").Get("/orders", func(r *web.Request) *web.Response { return filled(r.PathValue("teams")) }) // want `the handler always gets an empty "teams", since its route GET \{team\}\.example\.com/orders has only \{team\}$`
		}}
	}},
	{Get: "http://first.example.com/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Domain("{team}.example.com").Get("/orders", func(r *web.Request) *web.Response { return filled(r.PathValue("team")) })
		}}
	}},
	// A function of the package registers the routes.
	{Get: "/shop/nested/1", At: "nested", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { Nested("shop", route.Prefix("/shop")) }}
	}},
	{Get: "/grouped/1", At: "grouped", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Group(Grouped) }}
	}},
	{Get: "/by/1/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { tenant(route.Prefix("/by/{order}")) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			ofTenants(route)
			route.Prefix("/by/{order}").Group(ofTenants)
		}}
	}},
	{Get: "/listed/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			listed(route.Prefix("/other"))
			for _, register := range []func(*routing.Router){listed} {
				register(route)
			}
		}}
	}},
	{Get: "/conditional/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, cfg *config.Config) {
			if cfg != nil {
				route.Get("/conditional/{id}", func(r *web.Request) *web.Response { return byRead(r.PathValue("order")) })
			}
		}}
	}},
	// A router that the function makes itself, whose handler answers for another route.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			own := routing.New()
			own.Get("/orders/{id}", func(r *web.Request) *web.Response { return found(r.PathInt("order")) }) // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}: read "id"$`
			handler, err := own.Handler()
			if err == nil {
				route.Get("/orders/{id}", handler)
			}
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			orders := &Orders{}
			route.Get("/orders/{id}", orders.Edit) // want `the Edit method of handled\.Orders always gets an empty "line" at example\.com/app/route/handled/handlers\.go:107, since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	// The handler reads the parameter of the route too, so it doesn't mean that one.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { _ = r.PathValue("id"); return found(r.PathInt("order")) }) // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	// Each route has another name for it.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", ofTwoNames) // want `handled\.ofTwoNames always gets an empty "order" at example\.com/app/route/handled/handlers\.go:601, since its routes GET /orders/\{id\} and GET /shop/\{orderId\} don't have it$`
			route.Get("/shop/{orderId}", ofTwoNames)
		}}
	}},
	// The segment holds a slug, and the name asks for an ID.
	{Get: "/orders/first", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{order:slug}", func(r *web.Request) *web.Response { return found(r.PathInt("order_id")) }) // want `the handler always gets an empty "order_id", since its route GET /orders/\{order:slug\} has only \{order\}$`
		}}
	}},
	// The segment holds an ID, and the call looks for a slug.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", func(r *web.Request) *web.Response { return found(model.FromRouteBy[Order](r, "order", "slug")) }) // want `the handler always gets an empty "order", since its route GET /orders/\{id\} has only \{id\}$`
		}}
	}},
	{Get: "/mixed", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			mixed(route)
			mixed(under(route))
		}}
	}},
	{Get: "http://first.example.com/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			domained(route.Domain("{order}.example.com"))
		}}
	}},
	// The handler reads the team too, so only the order is left.
	{Get: "/teams/1/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/teams/{team}/orders/{id}", inTeam) // want `handled\.inTeam always gets an empty "order" at example\.com/app/route/handled/handlers\.go:438, since its route GET /teams/\{team\}/orders/\{id\} has only \{team\} and \{id\}: pass "id" to FromRoute$`
		}}
	}},
	// A near name may be another word.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{border}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }) // want `the handler always gets an empty "order", since its route GET /orders/\{border\} has only \{border\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{post}", func(r *web.Request) *web.Response { return filled(r.PathValue("host")) }) // want `the handler always gets an empty "host", since its route GET /orders/\{post\} has only \{post\}$`
		}}
	}},
	{Get: "/articles/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/articles/{articles}", func(r *web.Request) *web.Response { return found(model.FromRoute[Article](r)) }) // want `the handler always gets an empty "article", since its route GET /articles/\{articles\} has only \{articles\}$`
		}}
	}},
	// The handler reads no line, so it may give the wrong thing.
	{Get: "/orders/1/lines/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}/lines/{line}", func(r *web.Request) *web.Response { return found(model.FromRoute[Order](r)) }) // want `the handler always gets an empty "order", since its route GET /orders/\{id\}/lines/\{line\} has only \{id\} and \{line\}$`
		}}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", zeroByValue) // want `handled\.zeroByValue always gets an empty "order" at example\.com/app/route/handled/handlers\.go:154, since its route GET /orders/\{id\} has only \{id\}: read "id"$`
		}}
	}},
	// The framework calls these where it registers them, and the program elsewhere too.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", wrapped)
			route.Get("/orders/{order}", logged(wrapped))
		}}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", called)
			route.Get("/orders/{order}", calling)
		}}
	}},
	// These do without the parameter.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", compared) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", comparedFirst) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", counted) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ored) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", switched) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", defaulted) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", succeeded) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", zeroed) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", optionally) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders", numbered)
		}}
	}},
	// Their function reads the parameter for some routes only.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders/{id}", eitherWay) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", leaving) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ofLazy) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ofBranching) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ofRanging) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ofCounting) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ofSelecting) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ofSwitching) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", ofLiteral) }}
	}},
	// The function that the handler calls serves routes with the parameter and without it.
	{Get: "/conversations", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/conversations", ofSidebar)
		}}
	}},
	{Get: "/props", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/props", ofProps)
		}}
	}},
	{Get: "/log", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/log", ofLog)
		}}
	}},
	{Get: "/missing", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/missing", ofMissing)
		}}
	}},
	{Get: "/swallowed", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/swallowed", ofSwallowed)
		}}
	}},
	{Get: "/blank", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/blank", ofBlank)
		}}
	}},
	{Get: "/dropped", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/dropped", dropped)
		}}
	}},
	{Get: "/told", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/told", ofTold)
		}}
	}},
	{Get: "/late", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/late", ofLate)
		}}
	}},
	{Get: "/given", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/given", ofGiven)
		}}
	}},
	{Get: "/branched", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/branched", ofBranched)
		}}
	}},
	{Get: "/parsed", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/parsed", ofParsed)
		}}
	}},
	{Get: "/bare", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/bare", ofBare)
			route.Get("/unread", ofUnread)
		}}
	}},
	// What they read isn't certain, or isn't a parameter of the route's request.
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", changed) }}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders/{id}", another) }}
	}},
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders/{id}", again) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", named) }}
	}},
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders", unnamed) }}
	}},
	// The package of the handler doesn't import the framework itself.
	{Get: "/orders/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", aliased.Show) // want `aliased\.Show always gets an empty "order" at example\.com/app/route/handled/aliased/aliased\.go:7, since its route GET /orders/\{id\} has only \{id\}: read "id"$`
		}}
	}},
}

var prefix = "/orders/{order}"
