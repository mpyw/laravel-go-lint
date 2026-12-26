// Package listed holds the cases of the values that an application lists as its
// workflows. Each of those with a report stops the boot.
package listed

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// An Onboard can run.
type Onboard struct{ UserID int64 }

// Handle runs the workflow.
func (Onboard) Handle(*workflow.Run) error { return nil }

// A Pointed can't: only its pointer has a Handle method.
type Pointed struct{ ID int64 }

// Handle runs the workflow.
func (*Pointed) Handle(*workflow.Run) error { return nil }

// WorkflowOptions names a queue, and has a pointer receiver too.
func (*Pointed) WorkflowOptions() workflow.Options { return workflow.Options{Queue: "slow"} }

// A Holder gets its Handle method from a value that it embeds, and a Linked from a
// pointer.
type (
	Holder struct{ Pointed }
	Linked struct{ *Pointed }
)

// A Box is generic.
type Box[T any] struct{ Value T }

// Handle runs the workflow.
func (*Box[T]) Handle(*workflow.Run) error { return nil }

// A Crate is too, and can run.
type Crate[T any] struct{ Value T }

// Handle runs the workflow, and returns its output.
func (c Crate[T]) Handle(*workflow.Run) (T, error) { return c.Value, nil }

// Run is another name of the framework's type.
type Run = workflow.Run

// An Aliased can run.
type Aliased struct{}

// Handle runs the workflow, and returns a map.
func (Aliased) Handle(*Run) (map[string]int, error) { return nil, nil }

// The Handle methods of these have another signature.
type (
	Bare   struct{}
	Silent struct{}
	Spread struct{}
	Told   struct{}
	Job    struct{}
	Asked  struct{}
	Triple struct{}
)

// Handle takes no run.
func (Bare) Handle() error { return nil }

// Handle returns nothing.
func (Silent) Handle(*workflow.Run) {}

// Handle takes any number of runs.
func (Spread) Handle(...*workflow.Run) error { return nil }

// Handle takes a string too.
func (Told) Handle(*workflow.Run, string) error { return nil }

// Handle is that of a job.
func (Job) Handle(context.Context) error { return nil }

// Handle returns no error.
func (Asked) Handle(*workflow.Run) (int, bool) { return 0, false }

// Handle returns two values too.
func (Triple) Handle(*workflow.Run) (int, bool, error) { return 0, false, nil }

// A Tallied returns a value too, but takes no run.
type Tallied struct{}

// Handle takes no run.
func (Tallied) Handle() (Onboard, error) { return Onboard{}, nil }

// A Typed has a generic Handle method, which reflect doesn't list.
type Typed struct{}

// Handle runs the workflow.
func (Typed) Handle[T any](*workflow.Run) error { return nil }

// A User has no Handle method.
type User struct{ ID int64 }

// These have a Failed method. That of a Careful is the framework's, and the others
// have another signature.
type (
	Terse   struct{}
	Quiet   struct{}
	Mute    struct{ Terse }
	Careful struct{}
	Undone  struct{}
)

// Handle runs the workflow.
func (Terse) Handle(*workflow.Run) error { return nil }

// Failed takes no context.
func (Terse) Failed(error) error { return nil }

// Handle runs the workflow.
func (*Quiet) Handle(*workflow.Run) error { return nil }

// Failed returns nothing.
func (*Quiet) Failed(context.Context, error) {}

// Handle takes no run.
func (Mute) Handle() error { return nil }

// Handle runs the workflow.
func (Careful) Handle(*workflow.Run) error { return nil }

// Failed is told of the failure.
func (Careful) Failed(context.Context, error) error { return nil }

// Handle runs the workflow.
func (Undone) Handle(*workflow.Run) error { return nil }

// Failed takes no context.
func (*Undone) Failed(error) error { return nil }

// A Titled has a name in a language, on its pointer, and the options of a reader.
type Titled struct{}

// Handle runs the workflow.
func (Titled) Handle(*workflow.Run) error { return nil }

// WorkflowName takes a language.
func (*Titled) WorkflowName(language string) string { return language }

// WorkflowOptions lists what a reader can choose.
func (Titled) WorkflowOptions() []string { return nil }

// All is a list as the framework's docs show it.
var All = []any{Onboard{}, Pointed{}}

// registrar is short, so that a case with a want is on one line.
type registrar = laravel.Registrar

type register func(*registrar)

func (r register) Register(app *registrar) error {
	r(app)

	return nil
}

func packaged(r register) laravel.Options {
	return laravel.Options{Packages: []laravel.Package{r}}
}

// Lists are the cases: each gives an application its workflows.
var Lists = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Pointed{}}} // want `the method listed\.Pointed\.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Pointed instead$` `the method listed\.Pointed\.WorkflowOptions has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Pointed instead$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Onboard{}, 1: Holder{}}} // want `the method listed\.Holder\.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Holder instead$` `the method listed\.Holder\.WorkflowOptions has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Holder instead$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Box[int]{}}} // want `the method listed\.Box\[int\]\.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Box\[int\] instead$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{shared.Approve{}}} // want `the method shared\.Approve\.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*shared\.Approve instead$`
	},
	func() laravel.Options { return packaged(func(app *registrar) { app.Workflows(Onboard{}, Pointed{}) }) }, // want `the method listed\.Pointed\.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Pointed instead$` `the method listed\.Pointed\.WorkflowOptions has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Pointed instead$`
	func() laravel.Options { return packaged(func(app *registrar) { (*registrar).Workflows(app, User{}) }) }, // want `listed\.User isn't a workflow: give it a method Handle\(run \*workflow\.Run\) error`

	// These have no Handle method that reflect lists.
	func() laravel.Options {
		return laravel.Options{Workflows: []any{&User{}}} // want `\*listed\.User isn't a workflow: give it a method Handle\(run \*workflow\.Run\) error`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Typed{}}} // want `listed\.Typed isn't a workflow: give it a method Handle\(run \*workflow\.Run\) error`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{[]Onboard{}}} // want `\[\]listed\.Onboard isn't a workflow: give it a method Handle\(run \*workflow\.Run\) error`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{nil}} // want `a workflow is nil: list a value of each workflow type, such as workflows\.OnboardUser\{\}`
	},
	func() laravel.Options { return packaged(func(app *registrar) { app.Workflows(nil) }) }, // want `a workflow is nil: list a value of each workflow type, such as workflows\.OnboardUser\{\}`

	// These have one that isn't a workflow's.
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Bare{}}} // want `the method listed\.Bare\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{&Bare{}}} // want `the method \*listed\.Bare\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Silent{}}} // want `the method listed\.Silent\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Spread{}}} // want `the method listed\.Spread\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Told{}}} // want `the method listed\.Told\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Job{}}} // want `the method listed\.Job\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error, or list it with the jobs\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Asked{}}} // want `the method listed\.Asked\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) \(int, error\)\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Triple{}}} // want `the method listed\.Triple\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Tallied{}}} // want `the method listed\.Tallied\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) \(listed\.Onboard, error\)\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Mute{}}} // want `the method listed\.Mute\.Handle has the wrong signature: it takes \(run \*workflow\.Run\) and returns an error, or a value and an error(?<hint> \(declare it as Handle\(run \*workflow\.Run\) error\))$` `the method listed\.Mute\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error(?<hint> \(declare the Failed method of listed\.Terse as Failed\(ctx context\.Context, err error\) error\))$`
	},

	// These have a Failed method that the framework can't call.
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Terse{}}} // want `the method listed\.Terse\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error(?<hint> \(declare it as Failed\(ctx context\.Context, err error\) error\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{&Quiet{}}} // want `the method \*listed\.Quiet\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error(?<hint> \(declare it as Failed\(ctx context\.Context, err error\) error\))$`
	},

	// The list is in a variable, of this package and of another.
	func() laravel.Options {
		return laravel.Options{Workflows: All} // want `the method listed\.Pointed\.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Pointed instead$` `the method listed\.Pointed\.WorkflowOptions has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Pointed instead$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: shared.Workflows} // want `the method shared\.Approve\.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*shared\.Approve instead$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Undone{}}} // want `the method listed\.Undone\.Failed has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Undone instead$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Titled{}}} // want `the method listed\.Titled\.WorkflowName has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*listed\.Titled instead$` `the method listed\.Titled\.WorkflowOptions has the wrong signature: it takes no arguments and returns workflow\.Options(?<hint> \(declare it as WorkflowOptions\(\) workflow\.Options\))$`
	},
	func() laravel.Options {
		return laravel.Options{Workflows: []any{&Titled{}}} // want `the method \*listed\.Titled\.WorkflowName has the wrong signature: it takes no arguments and returns a string(?<hint> \(declare it as WorkflowName\(\) string\))$` `the method \*listed\.Titled\.WorkflowOptions has the wrong signature: it takes no arguments and returns workflow\.Options(?<hint> \(declare it as WorkflowOptions\(\) workflow\.Options\))$`
	},

	// An application boots with these.
	func() laravel.Options {
		return laravel.Options{Workflows: []any{Onboard{}, &Pointed{}, Linked{}, Crate[int]{}, Aliased{}, Careful{}}}
	},
	func() laravel.Options { return laravel.Options{Workflows: []any{&Onboard{}}} },
	func() laravel.Options { return laravel.Options{Workflows: []any{}} },
	func() laravel.Options {
		return packaged(func(app *registrar) { app.Workflows(Onboard{}, &Pointed{}) })
	},
	func() laravel.Options {
		return packaged(func(app *registrar) { app.Workflows() })
	},
}
