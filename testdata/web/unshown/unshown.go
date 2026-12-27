// Package unshown holds responses with a new access token. The oracle looks for the text of
// the token in each.
package unshown

import (
	"context"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// Member is the owner of the tokens.
type Member struct{ ID int64 }

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

var member = &Member{ID: 1}

// Cases are the responses.
var Cases = []web.Handler{
	func(r *web.Request) *web.Response {
		token, err := auth.CreateToken(r, member, "phone")
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(token) // want `^web\.JSON never shows the text of the new token, since the JSON of auth\.NewAccessToken leaves it out: send its PlainText\(\)$`
	},
	func(r *web.Request) *web.Response {
		token, err := auth.CreateToken(r, member, "phone", auth.WithScopes("read"))
		if err != nil {
			return web.Fail(err)
		}
		slog.InfoContext(r.Context(), "made", "id", token.Token.ID)
		return web.Created(map[string]any{ // want `^web\.Created never shows the text of the new token, since the JSON of auth\.NewAccessToken leaves it out: send its PlainText\(\)$`
			"token": token,
			"again": token,
		})
	},
	func(r *web.Request) *web.Response {
		token, err := auth.CreateToken(r, member, "phone")
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(*token).WithStatus(201) // want `^web\.JSON never shows the text of the new token, since the JSON of auth\.NewAccessToken leaves it out: send its PlainText\(\)$`
	},
	// What the report asks for.
	func(r *web.Request) *web.Response {
		token, err := auth.CreateToken(r, member, "phone")
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]string{"token": token.PlainText()})
	},
	// The text is beside the token.
	func(r *web.Request) *web.Response {
		token, err := auth.CreateToken(r, member, "phone")
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(token).WithHeader("X-Token", token.PlainText())
	},
	func(r *web.Request) *web.Response {
		token, err := auth.CreateToken(r, member, "phone")
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"token": token, "text": token.PlainText()})
	},
}

type body struct{ Token *auth.NewAccessToken }

func mail(context.Context, *auth.NewAccessToken) {}

func note(any) {}

// Unsure are silent: the text may get to the user in another way.
func Unsure(r *web.Request, fields map[string]any, answer func(any) *web.Response) []*web.Response {
	mailed, _ := auth.CreateToken(r, member, "phone")
	mail(r, mailed)
	noted, _ := auth.CreateToken(r, member, "phone")
	note(noted)
	noted2, _ := auth.CreateToken(r, member, "phone")
	note(map[string]any{"token": noted2})
	given, _ := auth.CreateToken(r, member, "phone")
	fields["token"] = given
	held, _ := auth.CreateToken(r, member, "phone")
	kept, _ := auth.CreateToken(r, member, "phone")
	text := func() string { return kept.PlainText() }
	value, _ := auth.CreateToken(r, member, "phone")
	copied := *value
	looped, _ := auth.CreateToken(r, member, "phone")
	own := map[string]any{"token": looped}
	own["own"] = own
	note(own)
	sent, _ := auth.CreateToken(r, member, "phone")
	answer(sent)
	posted, _ := auth.CreateToken(r, member, "phone")
	func(v *auth.NewAccessToken) { _ = v.PlainText() }(posted)
	found, _ := fields["token"].(*auth.NewAccessToken)

	return []*web.Response{
		web.JSON(mailed), web.JSON(noted), web.JSON(given), web.JSON(body{held}), web.JSON(kept).WithHeader("X", text()),
		web.JSON(copied).WithHeader("X", copied.PlainText()), web.JSON(own), web.JSON(noted2),
		web.JSON(sent), web.JSON(posted), web.JSON(found),
	}
}
