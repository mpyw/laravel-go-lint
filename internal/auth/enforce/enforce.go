// Package enforce reports the checks of who may do what whose outcome the code drops,
// so that they refuse nobody: auth.Authorize as a statement of its own, the error of
// auth.Can taken for a denial, and a web.Fail that isn't returned.
package enforce

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// An outcome is how a function says that someone may not go on.
type outcome int

const (
	// denies gives an error, which is the denial.
	denies outcome = iota
	// verifies gives one error, which has no status, so web.Fail would answer with a 500.
	verifies
	// answers gives a bool, and an error only when the check itself fails.
	answers
	// finds gives a user, which is nil for a refusal, and an error only when the check itself
	// fails.
	finds
	// holds gives a bool alone.
	holds
	// responds makes the response that refuses, and does nothing else.
	responds
	// redirects makes a response that may be a refusal or not, and does nothing else.
	redirects
	// refuses makes the error that refuses, and does nothing else.
	refuses
)

// A check is a function that says who may go on, or makes a refusal.
type check struct {
	name    string
	outcome outcome
	// hint is what gives the denial as an error, for one that answers, and what gives no user,
	// for one that finds one.
	hint string
}

const response = "*go.laravel.com/web.Response"

// checks are the functions whose outcome is all that they are called for, and those of a
// password or a code, which do nothing for a wrong one. auth.LoginWithTwoFactor differs from
// auth.Login in its refusal alone.
//
// auth.Check isn't here: code calls it to panic on a route without a guard. Neither are
// hash.Check and Hasher.CheckLogin: code calls them for an unknown user too, so that a
// login takes as long as for a known one, and drops the answer.
var checks = map[string]check{
	"go.laravel.com/auth.Authorize":                   {"auth.Authorize", denies, ""},
	"go.laravel.com/auth.AuthorizeFor":                {"auth.AuthorizeFor", denies, ""},
	"go.laravel.com/auth.Authenticated":               {"auth.Authenticated", denies, ""},
	"go.laravel.com/auth.Allow":                       {"auth.Allow", denies, ""},
	"go.laravel.com/auth.ConfirmPassword":             {"auth.ConfirmPassword", denies, ""},
	"go.laravel.com/auth.LogoutOtherDevices":          {"auth.LogoutOtherDevices", denies, ""},
	"go.laravel.com/auth.LoginWithTwoFactor":          {"auth.LoginWithTwoFactor", denies, ""},
	"go.laravel.com/auth.CompleteTwoFactorChallenge":  {"auth.CompleteTwoFactorChallenge", denies, ""},
	"go.laravel.com/auth.ConfirmTwoFactor":            {"auth.ConfirmTwoFactor", denies, ""},
	"go.laravel.com/auth.VerifyTwoFactor":             {"auth.VerifyTwoFactor", denies, ""},
	"go.laravel.com/urls.Verify":                      {"urls.Verify", verifies, ""},
	"(*go.laravel.com/urls.Generator).Verify":         {"Generator.Verify", verifies, ""},
	"go.laravel.com/auth.Can":                         {"auth.Can", answers, "auth.Authorize"},
	"go.laravel.com/auth.Allows":                      {"auth.Allows", answers, "auth.AuthorizeFor"},
	"(go.laravel.com/auth.Ability[U]).Allowed":        {"Ability.Allowed", answers, "auth.Authorize with the ability"},
	"(go.laravel.com/auth.GuestAbility[U]).Allowed":   {"GuestAbility.Allowed", answers, "auth.Authorize with the ability"},
	"go.laravel.com/auth.Validate":                    {"auth.Validate", finds, "a wrong password"},
	"go.laravel.com/auth.ValidateResetToken":          {"auth.ValidateResetToken", finds, "a wrong or expired token"},
	"go.laravel.com/auth.CheckPassword":               {"auth.CheckPassword", holds, ""},
	"go.laravel.com/auth.TokenCan":                    {"auth.TokenCan", holds, ""},
	"go.laravel.com/auth.TokenCanFor":                 {"auth.TokenCanFor", holds, ""},
	"(go.laravel.com/auth.PersonalAccessToken).Can":   {"PersonalAccessToken.Can", holds, ""},
	"(*go.laravel.com/web.Request).HasValidSignature": {"Request.HasValidSignature", holds, ""},
	"go.laravel.com/web.Fail":                         {"web.Fail", responds, ""},
	"go.laravel.com/web.Abort":                        {"web.Abort", responds, ""},
	"go.laravel.com/web.Abortf":                       {"web.Abortf", responds, ""},
	"go.laravel.com/web.Invalid":                      {"web.Invalid", responds, ""},
	"go.laravel.com/web.InvalidErrors":                {"web.InvalidErrors", responds, ""},
	"go.laravel.com/web.Redirect":                     {"web.Redirect", redirects, ""},
	"go.laravel.com/web.RedirectRoute":                {"web.RedirectRoute", redirects, ""},
	"go.laravel.com/web.Back":                         {"web.Back", redirects, ""},
	"go.laravel.com/web.Errorf":                       {"web.Errorf", refuses, ""},
	"go.laravel.com/auth.Deny":                        {"auth.Deny", refuses, ""},
	"go.laravel.com/auth.DenyAsNotFound":              {"auth.DenyAsNotFound", refuses, ""},
	"go.laravel.com/auth.DenyWithStatus":              {"auth.DenyWithStatus", refuses, ""},
}

// Reads says whether authresult reads the function called name, as types.Func.FullName
// writes it. No other analyzer reports its dropped results.
func Reads(name string) bool {
	_, ok := checks[name]

	return ok
}

// Run reports each call of a check whose outcome its statement drops. It reads no test,
// which may call one only to see it panic.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	statements := []ast.Node{(*ast.ExprStmt)(nil), (*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.GoStmt)(nil), (*ast.DeferStmt)(nil)}
	tests := testfile.Of(pass)
	in.WithStack(statements, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || tests.Has(n.Pos()) {
			return push
		}
		at := around(pass.TypesInfo, stack)
		if at == nowhere {
			return true
		}
		for _, d := range dropsOf(n) {
			call, ok := ast.Unparen(d.value).(*ast.CallExpr)
			if !ok {
				continue
			}
			c, ok := checkOf(pass.TypesInfo, call)
			switch {
			case !ok, c.name == "auth.ConfirmPassword" && loggedIn(pass.TypesInfo, stack):
			case d.whole:
				pass.ReportRangef(call, "%s %s", c.name, c.dropped(at))
			case c.outcome == answers:
				pass.ReportRangef(call, "%s refuses nobody here, since it returns false, not an error, for a user who may not: call %s, and stop when it returns an error", c.name, c.hint)
			case c.outcome == finds:
				// The code already has a place for the error, whatever the function returns.
				pass.ReportRangef(call, "%s %s", c.name, c.dropped(plain))
			}
		}

		return true
	})
}

// loggedIn reports whether the innermost function of stack calls auth.Attempt before the last
// node, in no branch that rules that node out, and keeps the error. That has checked the
// password of the user whom it logs in, so auth.ConfirmPassword then only notes the time. How
// the code writes the password or the check of the error isn't read, since each other way to
// write them would bring a false report.
func loggedIn(info *types.Info, stack []ast.Node) bool {
	within := stack[len(stack)-1]
	end := within.Pos()
	for _, n := range stack {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			within = n
		}
	}
	found := false
	ast.Inspect(within, func(n ast.Node) bool {
		if n == nil || n.Pos() >= end || slices.ContainsFunc(stack, func(around ast.Node) bool { return apart(around, n, end) }) {
			return false
		}
		if s, ok := n.(ast.Stmt); ok {
			// A login whose error is dropped lets a wrong password go on.
			for _, d := range dropsOf(s) {
				if call, ok := ast.Unparen(d.value).(*ast.CallExpr); ok && isLogin(typeutil.StaticCallee(info, call)) {
					return false
				}
			}
		}
		if id, ok := n.(*ast.Ident); ok {
			fn, _ := info.Uses[id].(*types.Func)
			found = found || isLogin(fn)
		}

		return !found
	})

	return found
}

// apart reports whether n is in a branch of the statement around, and what is at end is in a
// later one, so that only one of the two runs. What decides between the branches, such as the
// condition of a case, runs before both.
func apart(around, n ast.Node, end token.Pos) bool {
	switch around := around.(type) {
	case *ast.IfStmt:
		return n == around.Body && n.End() <= end
	case *ast.BlockStmt:
		for _, branch := range around.List {
			var body []ast.Stmt
			switch branch := branch.(type) {
			case *ast.CaseClause:
				body = branch.Body
			case *ast.CommClause:
				body = branch.Body
			}
			if s, ok := n.(ast.Stmt); ok && branch.End() <= end && slices.Contains(body, s) {
				return true
			}
		}
	}

	return false
}

func isLogin(fn *types.Func) bool {
	return fn != nil && (typename.Function(fn) == "go.laravel.com/auth.Attempt" || typename.Function(fn) == "go.laravel.com/auth.AttemptThrottled")
}

// checkOf is the check that call runs. A method of a response that returns one only changes
// what is sent, so web.Back().WithInput() refuses as web.Back() does.
func checkOf(info *types.Info, call *ast.CallExpr) (check, bool) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return check{}, false
	}
	if c, ok := checks[fn.Origin().FullName()]; ok {
		return c, true
	}
	if !strings.HasPrefix(fn.FullName(), "("+response+").") || !typename.Is(info.TypeOf(call), response) {
		return check{}, false
	}
	// In a method expression, what is before the dot is a type.
	if inner, ok := ast.Unparen(ast.Unparen(call.Fun).(*ast.SelectorExpr).X).(*ast.CallExpr); ok {
		return checkOf(info, inner)
	}

	return check{}, false
}

// A drop is a value that a statement drops: the whole of it, or its first result alone.
type drop struct {
	value ast.Expr
	whole bool
}

// dropsOf are the values that the statement n drops.
func dropsOf(n ast.Node) []drop {
	var names, values []ast.Expr
	switch n := n.(type) {
	case *ast.ExprStmt:
		return []drop{{n.X, true}}
	case *ast.GoStmt:
		return []drop{{n.Call, true}}
	case *ast.DeferStmt:
		return []drop{{n.Call, true}}
	case *ast.AssignStmt:
		names, values = n.Lhs, n.Rhs
	case *ast.ValueSpec:
		for _, name := range n.Names {
			names = append(names, name)
		}
		values = n.Values
	}
	var out []drop
	for i, value := range values {
		if !isBlank(names[i]) {
			continue
		}
		// Else one call gives a result to each name. No check gives more than two.
		out = append(out, drop{value, len(values) == len(names) || isBlank(names[1])})
	}

	return out
}

func isBlank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)

	return ok && id.Name == "_"
}

// A place is what the code around a call can do with a refusal.
type place int

const (
	// nowhere is outside each function.
	nowhere place = iota
	// handler is in a function that returns a *web.Response.
	handler
	// failing is in one that returns an error, last.
	failing
	// plain is in a declared function that returns neither.
	plain
	// inner is in a function literal that returns neither. A return there doesn't stop the
	// function around it.
	inner
	// later is a call that go or defer runs.
	later
)

// around is the place of the last node of stack.
func around(info *types.Info, stack []ast.Node) place {
	at := nowhere
	for _, n := range stack {
		switch n := n.(type) {
		case *ast.FuncLit:
			at = placeIn(info.TypeOf(n).(*types.Signature), inner)
		case *ast.FuncDecl:
			at = placeIn(info.Defs[n.Name].Type().(*types.Signature), plain)
		}
	}
	switch stack[len(stack)-1].(type) {
	case *ast.GoStmt, *ast.DeferStmt:
		return later
	}

	return at
}

// placeIn is the place in a function of type sig, or other when that returns no refusal.
func placeIn(sig *types.Signature, other place) place {
	n := sig.Results().Len()
	if n == 0 {
		return other
	}
	switch typename.Of(sig.Results().At(n - 1).Type()) {
	case response:
		return handler
	case "error":
		return failing
	}

	return other
}

// dropped says that c does nothing when its outcome is dropped at a place, why, and the fix
// when one is certain.
func (c check) dropped(at place) string {
	does, why := "refuses nobody", ""
	var fixes map[place]string
	switch c.outcome {
	case denies:
		why = "its error is dropped"
		fixes = map[place]string{
			handler: "return web.Fail(err) when its error isn't nil",
			failing: "return its error when it isn't nil",
			plain:   "stop when its error isn't nil",
		}
	case verifies:
		why = "its error is dropped"
		fixes = map[place]string{
			handler: "return web.Abort(403) when its error isn't nil",
			failing: `return web.Errorf(403, "Invalid signature.") when its error isn't nil`,
			plain:   "stop when its error isn't nil",
		}
	case answers:
		why = "its answer is dropped"
		fixes = map[place]string{
			handler: "call " + c.hint + ", and return web.Fail(err) when its error isn't nil",
			failing: "call " + c.hint + ", and return its error when it isn't nil",
			plain:   "call " + c.hint + ", and stop when its error isn't nil",
		}
	case finds:
		why = "its user, nil for " + c.hint + ", is dropped"
		fixes = map[place]string{
			handler: "stop when the user is nil",
			failing: "stop when the user is nil",
			plain:   "stop when the user is nil",
		}
	case holds:
		why = "its answer is dropped"
		fixes = map[place]string{
			handler: "return web.Abort(403) when it is false",
			failing: "return an error when it is false",
			plain:   "stop when it is false",
		}
	case responds, redirects:
		if c.outcome == redirects {
			does = "does nothing"
		}
		why = "its response is dropped"
		fixes = map[place]string{handler: "return it"}
	case refuses:
		why = "its error is dropped"
		fixes = map[place]string{handler: "return web.Fail with it", failing: "return it"}
	}
	words := does + " here, since " + why
	if fix := fixes[at]; fix != "" {
		words += ": " + fix
	}

	return words
}
