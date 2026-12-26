// Package listener reports the listeners for the events of the model package, and those
// of the auth package on a user, that never run, since they ask for the event of a
// pointer, or for a pointer to the event. The framework says nothing.
package listener

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/usertype"
	"github.com/mpyw/laravel-go-lint/internal/event/given"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// modelEvents are the events that the model package dispatches for a write, each as a
// value, whose type argument is the model's struct (model/write.go:56, :436, :473,
// :671). A model of another type panics before that (model/model.go:229, :232).
// TestModelEventsAreTheFrameworks reads the framework's source for them.
var modelEvents = map[string]bool{
	"go.laravel.com/model.Created": true,
	"go.laravel.com/model.Updated": true,
	"go.laravel.com/model.Deleted": true,
}

// authEvents are the events that the auth package dispatches for a user, each as a value,
// whose type argument is the user type of a guard. The application dispatches
// auth.Registered itself. TestAuthEventsAreTheFrameworks reads the framework's source for
// them.
var authEvents = map[string]bool{
	"go.laravel.com/auth.CredentialsValidated":   true,
	"go.laravel.com/auth.LoginFailed":            true,
	"go.laravel.com/auth.LoggedIn":               true,
	"go.laravel.com/auth.UserAuthenticated":      true,
	"go.laravel.com/auth.LoggedOut":              true,
	"go.laravel.com/auth.CurrentDeviceLoggedOut": true,
	"go.laravel.com/auth.OtherDevicesLoggedOut":  true,
	"go.laravel.com/auth.PasswordResetLinkSent":  true,
	"go.laravel.com/auth.PasswordReset":          true,
	"go.laravel.com/auth.PasswordUpdated":        true,
	"go.laravel.com/auth.EmailVerified":          true,
	"go.laravel.com/auth.TwoFactorChallenged":    true,
	"go.laravel.com/auth.TwoFactorFailed":        true,
	"go.laravel.com/auth.TwoFactorThrottled":     true,
	"go.laravel.com/auth.TwoFactorEnabled":       true,
	"go.laravel.com/auth.TwoFactorDisabled":      true,
	"go.laravel.com/auth.RecoveryCodesGenerated": true,
	"go.laravel.com/auth.RecoveryCodeUsed":       true,
}

// A Fact holds the events of modelEvents and authEvents that a package dispatches or makes
// itself, or that a package that it imports does, at any depth, each as key writes it.
type Fact struct{ Events []string }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Dispatched are the events in the facts of the packages that a package imports.
type Dispatched map[string]bool

// Analyzer records the Fact of each package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelevents",
	Doc:        "find the events of the model and the auth package that other packages dispatch",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return record(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Dispatched](),
}

func record(pass *analysis.Pass) Dispatched {
	imported, reads := Dispatched{}, false
	for _, p := range pass.Pkg.Imports() {
		reads = reads || p.Path() == "go.laravel.com/auth" || p.Path() == "go.laravel.com/model"
		var fact Fact
		pass.ImportPackageFact(p, &fact)
		for _, event := range fact.Events {
			imported[event] = true
		}
	}
	all := maps.Clone(imported)
	// Reading each package that a program is built from would take long.
	if reads {
		var own typeutil.Map
		for _, e := range given.Events(pass) {
			own.Set(e.Type, true)
		}
		made(pass, &own)
		own.Iterate(func(t types.Type, _ any) {
			if event, ok := pointee(t).(*types.Named); ok && (modelEvents[typename.Of(event)] || authEvents[typename.Of(event)]) {
				all[typename.Whole(t)] = true
			}
		})
	}
	if len(all) > 0 {
		pass.ExportPackageFact(&Fact{slices.Sorted(maps.Keys(all))})
	}

	return imported
}

// Run reports each of listeners that waits for an event of the model or the auth package
// that it never dispatches. A listener for a type that isn't an interface runs only for
// events of exactly that type (event/event.go:107). So there is no report on a type that
// one of events has, which the package dispatches itself, or of which it makes a value,
// which a function may dispatch, nor on one that a package that it imports dispatches.
func Run(pass *analysis.Pass, listeners []given.Listener, events []given.Event) {
	if len(listeners) == 0 {
		return
	}
	var own typeutil.Map
	for _, e := range events {
		own.Set(e.Type, true)
	}
	made(pass, &own)
	imported := pass.ResultOf[Analyzer].(Dispatched)
	for _, l := range listeners {
		event, ok := pointee(l.Event).(*types.Named)
		if imported[typename.Whole(l.Event)] {
			continue
		}
		if ok && authEvents[typename.Of(event)] && own.At(l.Event) == nil {
			if words := user(pass, l.Event, event); words != "" {
				pass.ReportRangef(l.At, "the listener for %s never runs, since %s", given.Name(l.Event), words)
			}
		}
		if !ok || !modelEvents[typename.Of(event)] {
			continue
		}
		model := pointee(event.TypeArgs().At(0))
		// Without validation, Instantiate gives no error.
		right, _ := types.Instantiate(nil, event.Origin(), []types.Type{model}, false)
		switch {
		case own.At(l.Event) != nil:
		case !mayBeModel(model):
			pass.ReportRangef(l.At, "the listener for %s never runs, since each event has the type of its model: declare one listener for each model, such as model.%s[models.User]", given.Name(l.Event), event.Obj().Name())
		case !types.Identical(right, l.Event):
			pass.ReportRangef(l.At, "the listener for %s never runs, since the model package dispatches %s: declare the listener's event as %[2]s", given.Name(l.Event), given.Name(right))
		}
	}
}

// user says why the auth package never dispatches listened, which is event or a
// pointer to it, and how to listen for that. It returns "" when a guard may log in the user
// type of listened.
func user(pass *analysis.Pass, listened types.Type, event *types.Named) string {
	argument := event.TypeArgs().At(0)
	account := pointee(argument)
	if _, ok := account.(*types.TypeParam); ok {
		return ""
	}
	if !usertype.Authenticatable(account) {
		// Only the pointer may have the methods. A guard then needs a laravel.Users of
		// the application's own.
		if usertype.Authenticatable(argument) {
			return ""
		}

		return fmt.Sprintf("no user who logs in has the type %s: declare the listener's event with the type that auth.Session logs in, such as auth.%s[models.User]", given.Name(argument), event.Obj().Name())
	}
	right, _ := types.Instantiate(nil, event.Origin(), []types.Type{account}, false)
	if types.Identical(right, listened) || !types.Identical(argument, account) && guards(pass, argument) {
		return ""
	}

	return fmt.Sprintf("the auth package dispatches %s: declare the listener's event as %[1]s", given.Name(right))
}

// guards reports whether the package uses a function or a type of the auth package, other
// than an event, or laravel.Users, with the user type t. auth.ModelUsers fails for a
// pointer, since that is no model, but a laravel.Users of the application's own may find
// such users.
func guards(pass *analysis.Pass, t types.Type) bool {
	for id, instance := range pass.TypesInfo.Instances {
		obj := pass.TypesInfo.Uses[id]
		name := obj.Pkg().Path() + "." + obj.Name()
		if (obj.Pkg().Path() == "go.laravel.com/auth" && !authEvents[name] && obj.Name() != "Registered" || name == "go.laravel.com.Users") && types.Identical(instance.TypeArgs.At(0), t) {
			return true
		}
	}

	return false
}

// made adds the types of the values that the package makes: with a literal, also behind
// an &, and as a variable that starts as the zero value.
func made(pass *analysis.Pass, own *typeutil.Map) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil), (*ast.UnaryExpr)(nil), (*ast.ValueSpec)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CompositeLit:
			own.Set(pass.TypesInfo.TypeOf(n), true)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				own.Set(pass.TypesInfo.TypeOf(n), true)
			}
		case *ast.ValueSpec:
			own.Set(pass.TypesInfo.TypeOf(n.Names[0]), true)
		}
	})
}

// pointee returns what t points to, through any number of pointers, or t.
func pointee(t types.Type) types.Type {
	for {
		pointer, ok := types.Unalias(t).(*types.Pointer)
		if !ok {
			return types.Unalias(t)
		}
		t = pointer.Elem()
	}
}

// mayBeModel reports whether t is a struct, or a type parameter, which may stand for
// one.
func mayBeModel(t types.Type) bool {
	if _, ok := t.(*types.TypeParam); ok {
		return true
	}
	_, ok := t.Underlying().(*types.Struct)

	return ok
}
