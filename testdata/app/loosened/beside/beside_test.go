package beside

import (
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

// A test may take a middleware out, and read the option.
func TestStacks(t *testing.T) {
	var options laravel.Options
	options.Middleware = func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
	}
	strip := func(m *laravel.Middleware) { m.Remove(middleware.ValidateCSRFToken{}) }
	t.Log(options.Middleware == nil, strip == nil)
}
