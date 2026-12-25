// Package pattern checks the patterns of the broadcast channels that an application
// authorizes, such as "orders.{order}".
package pattern

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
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

// A Registration is a call that authorizes a channel by a pattern.
type Registration struct {
	Pattern, Callback ast.Expr
	// Text is the pattern, when it is Constant.
	Text     string
	Constant bool
	// Private is false for a presence channel.
	Private bool
}

// Of reads call as a registration of a channel. It returns false for any other call,
// and for one that is given the results of another function.
func Of(info *types.Info, call *ast.CallExpr) (r Registration, ok bool) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || !registrations[fn.FullName()] {
		return r, false
	}
	args := entry.Args(info, call)
	if len(args) < 2 {
		return r, false
	}
	r = Registration{Pattern: args[0], Callback: args[1], Private: strings.HasPrefix(fn.Name(), "Private")}
	if value := info.Types[r.Pattern].Value; value != nil {
		r.Text, r.Constant = constant.StringVal(value), true
	}

	return r, true
}

// Receiver returns what a method is called on, or its type for a method expression's
// call.
func Receiver(call *ast.CallExpr) ast.Expr {
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(index.X)
	}

	return fun.(*ast.SelectorExpr).X
}

// Problem returns why the callback of a constant pattern never runs, or "": the
// framework's words for a pattern that it can't read, which stops the boot, or ours for
// one that no subscription reaches.
func (r Registration) Problem() string {
	if !r.Constant {
		return ""
	}
	if words := problem(r.Text); words != "" {
		return words
	}
	// (*routing.Channels).authorize refuses the name before it looks for a pattern
	// (routing/channels.go:206).
	if r.Private && strings.HasPrefix(r.Text, encrypted) {
		name := r.Text
		for strings.HasPrefix(name, encrypted) {
			name = strings.TrimPrefix(name, encrypted)
		}
		if problem(name) != "" {
			name = "otherwise"
		}

		return fmt.Sprintf("no one can subscribe to the private channel %s, since the framework refuses each name that starts with private-%s: name it %s here, in the event, and in the browser", r.Text, encrypted, name)
	}

	return ""
}

// encrypted starts the name of an encrypted channel, after private-.
const encrypted = "encrypted-"

// Run reports each constant pattern that the framework panics on, in its words, when
// it registers the application's channels, and each that no subscription reaches.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		if r, ok := Of(pass.TypesInfo, n.(*ast.CallExpr)); ok {
			if words := r.Problem(); words != "" {
				pass.ReportRangef(r.Pattern, "%s", words)
			}
		}
	})
}

// Parameters are the names of the parameters of a pattern that has no Problem.
func Parameters(pattern string) (names []string) {
	for _, part := range strings.Split(pattern, ".") {
		if name, ok := strings.CutPrefix(part, "{"); ok {
			names = append(names, strings.TrimSuffix(name, "}"))
		}
	}

	return names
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
				return hint.Add(fmt.Sprintf("the broadcast channel %s isn't a channel name with {parameters}", pattern), misread(pattern, part))
			}
			continue
		}
		name, closed := strings.CutSuffix(name, "}")
		if !closed || !uri.Nameable(name) || seen[name] {
			words := fmt.Sprintf("the broadcast channel %s has an invalid or repeated parameter %s", pattern, part)
			if field, by, ok := strings.Cut(name, ":"); ok && closed && uri.Nameable(field) && uri.Nameable(by) && !seen[field] {
				fix := "write {" + field + "}"
				// A type is no column.
				if types.Universe.Lookup(by) == nil && by != "integer" && by != "number" {
					fix += ", and find it by " + by + " in the callback"
				}

				return hint.Add(words, fix)
			}

			return hint.Add(words, misread(pattern, part))
		}
		seen[name] = true
	}

	return ""
}

// misread is the hint for a pattern that is written as something else, of which part is the
// first part that the framework can't read, or "" when the cause isn't known: a route's
// path, with slashes, or a parameter with something beside it.
func misread(pattern, part string) string {
	dotted := strings.ReplaceAll(strings.Trim(pattern, "/"), "/", ".")
	switch _, rest, ok := strings.Cut(part, "{"); {
	case !paired(pattern):
	case dotted != pattern && problem(dotted) == "":
		return "name it " + dotted + " here, in the event, and in the browser"
	case ok && strings.Contains(strings.TrimSuffix(rest, "}"), "}"), ok && !strings.HasPrefix(part, "{") && strings.Contains(rest, "}"):
		return "give each {parameter} a part of its own, between dots"
	}

	return ""
}

// paired reports whether each brace of pattern has its other one, and none is in others.
func paired(pattern string) bool {
	open := false
	for _, r := range pattern {
		if r == '{' && open || r == '}' && !open {
			return false
		}
		open = r == '{' || open && r != '}'
	}

	return !open
}

// isChannelName reports whether the framework takes name as that of a public channel
// (broadcast.Channel.Validate, broadcast/broadcast.go:140).
func isChannelName(name string) bool {
	return name != "" && len(name) <= 200 && !strings.ContainsFunc(name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && !strings.ContainsRune("_-=@,.;", r)
	})
}
