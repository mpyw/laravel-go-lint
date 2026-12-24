// Package pattern checks the patterns of the broadcast channels that an application
// authorizes, such as "orders.{order}".
package pattern

import (
	"fmt"
	"go/ast"
	"go/constant"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/route/uri"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// registrations are the methods that take a pattern, as their first argument.
// TestRegistrationsAreTheFrameworks reads the framework's source for them.
var registrations = map[string]bool{
	"(*go.laravel.com/routing.Channels).Private":         true,
	"(*go.laravel.com/routing.Channels).Presence":        true,
	"(*go.laravel.com/routing.Channels).PrivateRequest":  true,
	"(*go.laravel.com/routing.Channels).PresenceRequest": true,
}

// Run reports each constant pattern that the framework panics on, in its words, when
// it registers the application's channels.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || !registrations[fn.FullName()] {
			return
		}
		pattern := entry.Args(pass.TypesInfo, call)[0]
		value := pass.TypesInfo.Types[pattern].Value
		if value == nil {
			return
		}
		if words := problem(constant.StringVal(value)); words != "" {
			pass.ReportRangef(pattern, "%s", words)
		}
	})
}

// problem returns the framework's words for a pattern that it can't read, or "". It
// is the loop of (*routing.Channels).add (routing/channels.go:146). A route's path has
// another parser, and shares only the names that a parameter can have.
func problem(pattern string) string {
	seen := map[string]bool{}
	for _, part := range strings.Split(pattern, ".") {
		name, isParameter := strings.CutPrefix(part, "{")
		if !isParameter {
			if !isChannelName(part) {
				return fmt.Sprintf("the broadcast channel %s isn't a channel name with {parameters}", pattern)
			}
			continue
		}
		name, closed := strings.CutSuffix(name, "}")
		if !closed || !uri.Nameable(name) || seen[name] {
			return fmt.Sprintf("the broadcast channel %s has an invalid or repeated parameter %s", pattern, part)
		}
		seen[name] = true
	}

	return ""
}

// isChannelName reports whether the framework takes name as that of a public channel
// (broadcast.Channel.Validate, broadcast/broadcast.go:140).
func isChannelName(name string) bool {
	return name != "" && len(name) <= 200 && !strings.ContainsFunc(name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && !strings.ContainsRune("_-=@,.;", r)
	})
}
