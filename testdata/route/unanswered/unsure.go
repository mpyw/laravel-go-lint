package unanswered

import "go.laravel.com/routing"

var (
	values []string
	debug  bool
	prefix = "/admin"
)

// Unsure has constraints and fallbacks that may answer.
func Unsure(route, other *routing.Router) {
	route.Get("/a/{a}", ok).Where("a", routing.In(values...))
	none := routing.In
	route.Get("/b/{b}", ok).Where("b", none())
	route.Get("/c/{c}", ok).Where("c", anything())
	if debug {
		route.Fallback(created)
	} else {
		route.Fallback(accepted)
	}
	other.Prefix(prefix).Fallback(created)
	other.Fallback(accepted)
}

func anything() routing.Constraint { return routing.Number }

// Apart registers one fallback on each of two routers.
func Apart(web, api *routing.Router) {
	web.Fallback(created)
	api.Fallback(accepted)
}
