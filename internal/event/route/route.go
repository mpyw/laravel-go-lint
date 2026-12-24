// Package route checks the routes of an on-demand notification: whether each is of
// the type that its channel takes.
package route

import (
	"go/ast"
	"go/constant"
	"go/types"
	"path"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/event/channel"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each route of a notification.Routes literal that isn't of the exact
// type that a built-in channel takes. The framework panics on it, with these words,
// once a notification has a message for that channel (notification/channel.go:73).
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		lit := n.(*ast.CompositeLit)
		if jobtype.Spell(pass.TypesInfo.TypeOf(lit)) != channel.Notification+".Routes" {
			return
		}
		for _, elt := range lit.Elts {
			entry := elt.(*ast.KeyValueExpr)
			key := pass.TypesInfo.Types[entry.Key].Value
			if key == nil {
				continue
			}
			for _, c := range append([]channel.Channel{channel.Mail}, channel.Listed...) {
				if constant.StringVal(key) != c.Name {
					continue
				}
				if words := refused(c, pass.TypesInfo.TypeOf(entry.Value)); words != "" {
					pass.Reportf(entry.Value.Pos(), "%s", words)
				}
			}
		}
	})
}

// refused returns the framework's words for a route of type t on c, or "" when c
// takes it, or when an interface hides its type, or a type parameter, for which
// TypeWords gives nothing. The type of a nil is one of its own, whose text is <nil>. A
// slack.Route has two fields for a text, so a hint names both.
func refused(c channel.Channel, t types.Type) string {
	if types.IsInterface(t) || jobtype.Spell(t) == c.Route {
		return ""
	}

	fix := ""
	if c.Name == "slack" && jobtype.Spell(t) == "string" {
		fix = "put a webhook's URL in slack.Route{Webhook: ...}, or a channel in slack.Route{Channel: ...}"
	}

	return hint.Add(schema.TypeWords("the %s route in notification.Routes is a %s, but the channel takes a %s", c.Name, t, path.Base(c.Route)), fix)
}
