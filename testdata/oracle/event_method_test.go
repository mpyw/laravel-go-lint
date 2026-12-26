package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/event"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"

	"example.com/app/event/listener"
	"example.com/app/event/method"
	"example.com/app/event/pattern"
)

// broadcastArea is the cases of the patterns of broadcast channels, each of which an
// application registers as it boots.
var broadcastArea = func() area {
	const group = "event/pattern.Patterns"
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) { return strings.CutPrefix(panicOf(run), "routing: ") },
	}
	for _, register := range pattern.Patterns {
		a.groups[group] = append(a.groups[group], func() { register(&routing.Channels{}) })
		a.origins[group] = append(a.origins[group], register)
	}

	return a
}()

// eventMethods are the optional methods of an event and of a queued listener's job.
var eventMethods = []string{
	"BroadcastOn", "BroadcastWith", "BroadcastWhen", "BroadcastAs", "BroadcastVia", "BroadcastNow", "BroadcastQueue", "BroadcastProps",
	"AtDispatch", "ShouldQueue",
}

// neverCalledOf finds the type and the method in a want on a method that the framework
// never calls. A want on an option of a command names the command at its end.
var neverCalledOf = regexp.MustCompile(`(\w+\.\w+)[^:]*, since (?:its )?(\w+) (?:method|needs)|, since (Flags) has .* list a \*(\w+\.\w+)`)

// neverCalledMethods returns the methods that the wants of a file say the framework
// never calls, each as its type and its name, with the text of the want.
func neverCalledMethods(t *testing.T, place any) map[string]string {
	file, line := placeOf(place)
	// This reads the file. The wants are at the methods and the cases.
	wantsAt(t, file, line)
	never := map[string]string{}
	for line := range fileWants[file] {
		for _, want := range wantsAt(t, file, line) {
			text := strings.ReplaceAll(want.String(), `\`, "")
			m := neverCalledOf.FindStringSubmatch(text)
			if m == nil {
				t.Fatalf("the want %q names no method", want)
			}
			never[m[1]+m[4]+"."+m[2]+m[3]] = text
		}
	}

	return never
}

// compareCalled compares the methods of value, or of its pointer, that the framework
// called with those that never says it never calls.
func compareCalled(t *testing.T, value any, methods, called []string, never map[string]string) {
	typ := reflect.TypeOf(value)
	isPointer := typ.Kind() == reflect.Pointer
	if !isPointer {
		typ = reflect.PointerTo(typ)
	}
	for _, name := range methods {
		if _, ok := typ.MethodByName(name); !ok {
			continue
		}
		calls := slices.Contains(called, name)
		want := never[typ.Elem().String()+"."+name]
		// A pointer has the methods that a value lacks.
		reported := want != "" && !(isPointer && strings.Contains(want, "pointer receiver"))
		if calls == reported {
			t.Errorf("the framework calls %s: %t, and an analyzer says that it never does: %t", name, calls, reported)
		}
	}
}

// TestAnOptionalMethodOfAnEventIsNeverCalled dispatches each event of package method in
// a transaction, and an event for each of its queued listeners. The framework must
// call each optional method that the type, or its pointer, has, but for those that a
// want names.
func TestAnOptionalMethodOfAnEventIsNeverCalled(t *testing.T) {
	never := neverCalledMethods(t, method.Dispatches[0].Run)
	check := func(value any, options laravel.Options, run func(ctx context.Context) error) {
		t.Run(fmt.Sprintf("%T", value), func(t *testing.T) {
			app, err := queueApp(options)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			method.Called = nil
			if err := db.Transaction(app.Context(t.Context()), run); err != nil {
				t.Fatal(err)
			}
			compareCalled(t, value, eventMethods, method.Called, never)
		})
	}
	for _, c := range method.Dispatches {
		check(c.Event, laravel.Options{}, c.Run)
	}
	jobs := []any{method.Receipt{}, method.Invoice{}, method.Parcel{}, method.Label{}}
	for i, l := range method.Queued {
		check(jobs[i], laravel.Options{Listeners: []laravel.Listener{l()}}, func(ctx context.Context) error {
			return event.Dispatch(ctx, method.Placed{ID: 1})
		})
	}
}

// TestAnIgnoredBroadcastWithSendsTheWholeEvent reads what subscribers get when the
// framework never calls BroadcastWith. A want that says that they get the whole
// event means that they get the note that the method leaves out. Another want means that
// they don't: the event can't be a payload, or writes its own.
func TestAnIgnoredBroadcastWithSendsTheWholeEvent(t *testing.T) {
	never := neverCalledMethods(t, method.Dispatches[0].Run)
	for _, e := range method.Shapes {
		t.Run(fmt.Sprintf("%T", e), func(t *testing.T) {
			client := laraveltest.New(t, laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
			broadcasts := broadcasttest.New(client)
			err := event.Dispatch(client.Context(), e)
			var got string
			for _, b := range broadcasts.Broadcasts() {
				got += string(b.Data)
			}
			if (err == nil) != (got != "") {
				t.Fatalf("subscribers get %q, with the error %v", got, err)
			}
			want := never[strings.TrimPrefix(fmt.Sprintf("%T", e), "*")+".BroadcastWith"]
			if leaks, reported := strings.Contains(got, "fragile"), strings.Contains(want, "every subscriber gets the whole "); leaks != reported {
				t.Errorf("subscribers get %q, with the error %v, but an analyzer says %q", got, err, want)
			}
		})
	}
}

// TestAListenerForAPointersEventNeverRuns creates, updates, and deletes a model on an
// application with each listener of package listener. One with a want must never run,
// and one without must.
func TestAListenerForAPointersEventNeverRuns(t *testing.T) {
	check := func(place any, run func() error) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", file, line), func(t *testing.T) {
			listener.Runs = 0
			if err := run(); err != nil {
				t.Fatal(err)
			}
			if ran, reported := listener.Runs > 0, len(wantsAt(t, file, line)) > 0; ran == reported {
				t.Errorf("the listener runs: %t, and an analyzer says that it never does: %t", ran, reported)
			}
		})
	}
	for _, l := range listener.Listeners {
		check(l, func() error {
			app, err := queueApp(laravel.Options{Listeners: []laravel.Listener{l()}})
			if err != nil {
				return err
			}
			defer func() { _ = app.Close() }()
			ctx := app.Context(context.Background())
			if _, err := db.Exec(ctx, "create table users (id integer primary key, name text not null)"); err != nil {
				return err
			}
			user := listener.User{Name: "Taylor"}
			if err := model.Create(ctx, &user); err != nil {
				return err
			}
			if err := model.Update(ctx, &user, db.Values{"name": "Abigail"}); err != nil {
				return err
			}

			return model.Delete(ctx, &user)
		})
	}
	for _, l := range listener.Bound {
		check(l, func() error {
			events, ctx := event.New([]event.Listener{l()}), context.Background()
			if err := events.Dispatch(ctx, model.Created[listener.User]{}); err != nil {
				return err
			}

			return events.Dispatch(ctx, model.Deleted[listener.User]{})
		})
	}
}

// TestNoWriteOfAPointerDispatchesAnEvent shows why no application needs a listener for
// a pointer's event: a model that isn't a struct panics before it is written.
func TestNoWriteOfAPointerDispatchesAnEvent(t *testing.T) {
	app, err := queueApp(laravel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	user := &listener.User{Name: "Taylor"}
	if got := panicOf(func() { _ = model.Create(app.Context(t.Context()), &user) }); !strings.HasPrefix(got, "model: a model is a struct value with an ID field, not a pointer: ") {
		t.Errorf("model.Create of a pointer to a pointer panics with %q", got)
	}
}
