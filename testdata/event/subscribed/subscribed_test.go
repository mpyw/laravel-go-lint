package subscribed

import (
	"net/http/httptest"
	"testing"

	"go.laravel.com"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/event/tenancy"
)

// A test may set a parameter, import a package that does, call a callback, and register channels itself. None of
// this hides a report, or gives one.
func TestBilled(t *testing.T) {
	r := &web.Request{Request: httptest.NewRequest("POST", "/", nil)}
	r.SetPathValue("id", "1")
	if ok, err := billed(r); !ok || err != nil {
		t.Errorf("the callback gives %t, %v", ok, err)
	}
	_ = tenancy.Tenant
	Orders(&routing.Channels{})
	_ = laravel.Routes{Channels: Orders}
	_ = laravel.Routes{Channels: func(channel *routing.Channels) {
		channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
	}}
}
