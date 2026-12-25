// Package builder reports the calls whose result is dropped of the functions
// and methods of go.laravel.com that return a changed copy, such as
// route.Middleware(auth.Authenticate{}) or log.With(ctx, "tenant", id) as a
// statement of its own. The framework says nothing, and no route gets the
// middleware, and no log line the tenant.
package builder

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// The owners of the builders, as types.Func.FullName writes them.
const (
	router      = "(*go.laravel.com/routing.Router)."
	throttle    = "(go.laravel.com/middleware.Throttle)."
	requirement = "(go.laravel.com/middleware.FeatureRequirement[S, V])."
	handler     = "(go.laravel.com/web.Handler)."
	request     = "(*go.laravel.com/web.Request)."
	web         = "go.laravel.com/web."
	view        = "go.laravel.com/view."
	auth        = "go.laravel.com/auth."
	broadcast   = "go.laravel.com/broadcast."
	db          = "go.laravel.com/db."
	log         = "go.laravel.com/log."
	social      = "go.laravel.com/auth/social."
)

// builders are the exported functions and methods of routing, middleware,
// web, and view that return a changed copy of their receiver, or of their
// first argument, and do nothing else, with what each returns, and those of
// every package that do so with a context.
// TestBuildersAreTheFrameworks and TestBuildersDoNothingElse hold them to the
// framework's source.
var builders = map[string]string{
	router + "Domain":         "router",
	router + "JSON":           "router",
	router + "Limits":         "router",
	router + "Middleware":     "router",
	router + "Name":           "router",
	router + "Precognitive":   "router",
	router + "Prefix":         "router",
	router + "Timeout":        "router",
	router + "Where":          "router",
	router + "WithHead":       "router",
	router + "Without":        "router",
	throttle + "Globally":     "throttle",
	throttle + "WithBucket":   "throttle",
	throttle + "WithKey":      "throttle",
	throttle + "WithLimits":   "throttle",
	requirement + "For":       "requirement",
	requirement + "Otherwise": "requirement",
	handler + "Through":       "handler",
	handler + "Within":        "handler",
	request + "WithContext":   "request",
	request + "WithHTTP":      "request",
	web + "Capture":           "request",
	web + "LogHandler":        "handler",
	view + "Share":            "request",

	auth + "WithUser":                  "context",
	broadcast + "ExceptSocket":         "context",
	broadcast + "ToOthers":             "context",
	broadcast + "WithRequestSocket":    "context",
	db + "Concurrent":                  "context",
	db + "Outside":                     "context",
	db + "TrackWrites":                 "context",
	log + "With":                       "context",
	log + "WithHidden":                 "context",
	log + "Without":                    "context",
	log + "WithoutHidden":              "context",
	social + "Fake":                    "context",
	social + "FakeDenied":              "context",
	"go.laravel.com/event.Muted":       "context",
	"go.laravel.com/factory.WithFaker": "context",
	"go.laravel.com/head.NewContext":   "context",
	"go.laravel.com/search.Muted":      "context",
	"go.laravel.com/vite.WithCSPNonce": "context",
	"(*go.laravel.com.App).Context":    "context",
	"(*go.laravel.com/db.DB).Context":  "context",
}

// refusing are those that panic for more than a nil, and otherwise do nothing else
// either, such as Connection for a name that isn't configured. Code may call one to
// check that it doesn't, and says so with _ =, which has no report.
var refusing = map[string]string{
	db + "Connection": "context",
	db + "Writer":     "context",
}

// Run reports each call of a builder in a statement that drops its result.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	statements := []ast.Node{(*ast.ExprStmt)(nil), (*ast.AssignStmt)(nil), (*ast.GoStmt)(nil), (*ast.DeferStmt)(nil)}
	in.Preorder(statements, func(n ast.Node) {
		for _, e := range dropped(n) {
			call, ok := ast.Unparen(e).(*ast.CallExpr)
			if !ok {
				continue
			}
			fn := typeutil.StaticCallee(pass.TypesInfo, call)
			if fn == nil {
				continue
			}
			returned, ok := builders[fn.FullName()]
			if _, assigned := n.(*ast.AssignStmt); !ok && !assigned {
				returned, ok = refusing[fn.FullName()]
			}
			if ok {
				pass.ReportRangef(call, "%s returns a new %s and leaves the old one as it was, so this call has no effect: use the %[2]s it returns", fn.Name(), returned)
			}
		}
	})
}

// dropped are the expressions of a statement whose values it drops.
func dropped(n ast.Node) []ast.Expr {
	switch n := n.(type) {
	case *ast.ExprStmt:
		return []ast.Expr{n.X}
	case *ast.GoStmt:
		return []ast.Expr{n.Call}
	case *ast.DeferStmt:
		return []ast.Expr{n.Call}
	}
	// One call that gives several values isn't a builder's, which gives one,
	// so only the first of the names is read then.
	assign := n.(*ast.AssignStmt)
	var out []ast.Expr
	for i, value := range assign.Rhs {
		if id, ok := assign.Lhs[i].(*ast.Ident); ok && id.Name == "_" {
			out = append(out, value)
		}
	}

	return out
}
