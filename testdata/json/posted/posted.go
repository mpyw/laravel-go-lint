// Package posted holds the cases of the JSON bodies of go.laravel.com/httpclient.
package posted

import (
	"net/http"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

// A Body is what a request sends.
type Body struct{ Wait time.Duration }

// A Plain is one that encodes.
type Plain struct{ Seconds int64 }

// URL is where the oracle's server answers.
var URL string

func send(r *web.Request, c *httpclient.Client) (*web.Response, error) {
	res, err := c.Post(r, URL)
	if err == nil && res.Status != http.StatusOK {
		err = res.EnsureSuccessful()
	}

	return nil, err
}

// Unsure are bodies that may be encoded.
func Unsure(value any) []*httpclient.Client {
	return []*httpclient.Client{httpclient.JSON(value), httpclient.JSON(nil)}
}

// Cases are what the oracle runs.
var Cases = []cases.Case{
	{Fails: "httpclient: the JSON body can't be encoded", Run: func(r *web.Request) (*web.Response, error) {
		return send(r, httpclient.JSON(Body{Wait: time.Second})) // want `every request with the JSON body posted\.Body fails, since encoding/json/v2 can't encode its field Wait of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "httpclient: the JSON body can't be encoded", Run: func(r *web.Request) (*web.Response, error) {
		return send(r, httpclient.AcceptJSON().JSON(map[string]any{"wait": time.Second})) // want `this request with the JSON body map\[string\]interface \{\} fails, since`
	}},
	{Run: func(r *web.Request) (*web.Response, error) { return send(r, httpclient.JSON(Plain{1})) }},
}
