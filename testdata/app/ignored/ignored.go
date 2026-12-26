// Package ignored holds the cases of the optional methods of a console command whose list
// or name the package doesn't show, so that the reports are in our words. The oracle
// builds an application with each command.
package ignored

import (
	"context"
	"flag"
	"os"

	"go.laravel.com"
	"go.laravel.com/console"

	"example.com/app/app/ignored/base"
)

// A runs is what makes a type a command.
type runs struct{}

// Name names the command.
func (runs) Name() string { return "case:run" }

// Description describes the command.
func (runs) Description() string { return "Run the case" }

// Run does nothing.
func (runs) Run(context.Context, *console.Console) error { return nil }

// All are commands that another package gives an application.
var All = []laravel.Command{
	&Wrong{},
	&Mixed{},
	&Idle{},
	&Used{},
	&Described{},
	&Borrowed{},
	&Boxed[int]{},
	&Pointed{},
	Working{}, // want `an application with the command ignored\.Working doesn't start, since its LongRunning method has a pointer receiver and the command is a value: list a \*ignored\.Working$`
	Pointed{}, // want `an application with the command ignored\.Pointed doesn't start, since its Isolation method has a pointer receiver and the command is a value: list a \*ignored\.Pointed$` `an application with the command ignored\.Pointed doesn't start, since its WithTicks method has a pointer receiver and the command is a value: list a \*ignored\.Pointed$`
	Pointed{},
}

// Named have a name that isn't a constant that the package shows, or a type whose name
// isn't known.
func Named() []laravel.Options {
	type local struct{}

	return []laravel.Options{
		{Commands: []laravel.Command{Computed{}}},              // want `an application with the command ignored\.Computed doesn't start, since its Aliases method has a pointer receiver and the command is a value: list a \*ignored\.Computed$`
		{Commands: []laravel.Command{Counted{}}},               // want `an application with the command ignored\.Counted doesn't start, since its Aliases method has a pointer receiver and the command is a value: list a \*ignored\.Counted$`
		{Commands: []laravel.Command{Inherited{}}},             // want `an application with the command ignored\.Inherited doesn't start, since its Aliases method has a pointer receiver and the command is a value: list a \*ignored\.Inherited$`
		{Commands: []laravel.Command{Late[local]{}}},           // want `an application with the command ignored\.Late\[ignored\.local\] doesn't start, since its Aliases method has a pointer receiver and the command is a value: list a \*ignored\.Late\[ignored\.local\]$`
		{Commands: append([]laravel.Command{Added{}}, nil...)}, // want `an application with the command ignored\.Added doesn't start, since its Aliases method has a pointer receiver and the command is a value: list a \*ignored\.Added$`
	}
}

// A Wrong has methods with another signature.
type Wrong struct{ runs }

// Flags uses the flags of the process.
func (Wrong) Flags() {} // want `an application with the command ignored\.Wrong doesn't start, since its Flags method has the wrong signature: declare it as Flags\(flags \*flag\.FlagSet\)$`

// Isolation doesn't take the arguments.
func (*Wrong) Isolation() console.Isolation { return console.Isolation{} } // want `an application with the command ignored\.Wrong doesn't start, since its Isolation method has the wrong signature: declare it as Isolation\(args \[\]string\) console\.Isolation$`

// Arguments names the arguments. Used has such a method, which the package calls, and an
// interface has one with another signature.
func (*Wrong) Arguments() []string { return nil } // want `an application with the command ignored\.Wrong doesn't start, since its Arguments method has the wrong signature: declare it as Arguments\(\) \[\]laravel\.Argument$`

// An aside is embedded in commands, and is none itself.
type aside struct{}

// Flags returns the flag set.
func (aside) Flags() *flag.FlagSet { return nil } // want `an application with the command ignored\.Mixed doesn't start, since its Flags method has the wrong signature: declare the Flags method of ignored\.aside as Flags\(flags \*flag\.FlagSet\)$`

// A Mixed has a method from a type that it embeds.
type Mixed struct {
	runs
	aside
}

// An Idle asks for ticks, and doesn't say that it is long-running.
type Idle struct{ runs }

// WithTicks asks for the application's ticks.
func (*Idle) WithTicks() bool { return true } // want `an application with the command ignored\.Idle doesn't start, since WithTicks needs a LongRunning method: declare LongRunning\(\) bool on ignored\.Idle, and return true$`

// A Used has a method that the package calls, so it may have a purpose of its own.
type Used struct{ runs }

// Arguments names the arguments.
func (*Used) Arguments() []string { return nil } // want `an application with the command ignored\.Used doesn't start, since its Arguments method has the wrong signature: rename it, or declare it as Arguments\(\) \[\]laravel\.Argument$`

// Usage shows the arguments.
func (u *Used) Usage() int { return len(u.Arguments()) }

// A Described has a method that the package calls through an interface.
type Described struct{ runs }

// Arguments gives the argument.
func (*Described) Arguments() (laravel.Argument, error) { return laravel.Argument{}, nil } // want `an application with the command ignored\.Described doesn't start, since its Arguments method has the wrong signature: rename it, or declare it as Arguments\(\) \[\]laravel\.Argument$`

// Describe asks for the argument.
func Describe(d interface {
	Arguments() (laravel.Argument, error)
}) (laravel.Argument, error) {
	return d.Arguments()
}

// A Borrowed has a method of another package.
type Borrowed struct { // want `an application with the command ignored\.Borrowed doesn't start, since its Arguments method has the wrong signature: declare the Arguments method of base\.Listed as Arguments\(\) \[\]laravel\.Argument$`
	runs
	base.Listed
}

// A Working has a method with a pointer receiver of another package.
type Working struct {
	runs
	base.Working
}

// A Boxed is a command of any type.
type Boxed[T any] struct{ runs }

// Signals gives one signal.
func (Boxed[T]) Signals() os.Signal { return os.Interrupt } // want `an application with the command ignored\.Boxed\[T\] doesn't start, since its Signals method has the wrong signature: declare it as Signals\(\) \[\]os\.Signal$`

// A Pointed has methods with a pointer receiver.
type Pointed struct{ runs }

// Isolation keeps two runs apart.
func (*Pointed) Isolation([]string) console.Isolation { return console.Isolation{} }

// WithTicks asks for the application's ticks.
func (*Pointed) WithTicks() bool { return true } // want `an application with the command ignored\.Pointed doesn't start, since WithTicks needs a LongRunning method: declare LongRunning\(\) bool on ignored\.Pointed, and return true$`

// aliased has a method with a pointer receiver.
type aliased struct{}

// Aliases gives the other names.
func (*aliased) Aliases() []string { return []string{"other"} }

// These are commands whose message can't be known.
type (
	Computed struct {
		runs
		aliased
	}
	Counted struct {
		runs
		aliased
	}
	Inherited struct {
		base.Runs
		aliased
	}
	Late[T any] struct {
		runs
		aliased
	}
	Added struct {
		runs
		aliased
	}
)

// Name names the command by the process.
func (Computed) Name() string { return "case:" + os.Args[0][:0] + "computed" }

// Name names the command after a statement.
func (Counted) Name() string {
	name := "case:counted"

	return name
}
