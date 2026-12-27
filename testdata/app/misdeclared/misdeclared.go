// Package misdeclared holds the cases of the optional methods of a console command, where
// the package shows the list that the command is in, so that the reports are in the
// framework's words. The oracle builds each application.
package misdeclared

import (
	"context"
	"flag"
	"log"
	"os"
	"syscall"
	"time"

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

// Applications are those that the oracle builds with options, each with one command.
var Applications = []laravel.Options{
	{Commands: []laravel.Command{&Wrong{}}},
	{Commands: []laravel.Command{Bare{}}},
	{Commands: []laravel.Command{Mixed{}}},
	{Commands: []laravel.Command{Idle{}}},
	{Commands: []laravel.Command{&Used{}}},
	{Commands: []laravel.Command{Borrowed{}}},
	{Commands: []laravel.Command{&Logged{}}},
	{Commands: []laravel.Command{&Asked{}}},
	{Commands: []laravel.Command{Hidden{}}},
	{Commands: []laravel.Command{&Boxed[int]{}}},
	{Commands: ([]laravel.Command{Halved{}})},
	{Commands: []laravel.Command{Pointed{}}}, // want `the Flags method of command case:run \(misdeclared\.Pointed\) from Options\.Commands has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Pointed instead, or use a value receiver$` `the Arguments method of command case:run \(misdeclared\.Pointed\) from Options\.Commands has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Pointed instead, or use a value receiver$` `the Isolation method of command case:run \(misdeclared\.Pointed\) from Options\.Commands has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Pointed instead, or use a value receiver$` `the Signals method of command case:run \(misdeclared\.Pointed\) from Options\.Commands has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Pointed instead, or use a value receiver$` `the Aliases method of command case:run \(misdeclared\.Pointed\) from Options\.Commands has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Pointed instead, or use a value receiver$` `the LongRunning method of command case:run \(misdeclared\.Pointed\) from Options\.Commands has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Pointed instead, or use a value receiver$` `the WithTicks method of command case:run \(misdeclared\.Pointed\) from Options\.Commands has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Pointed instead, or use a value receiver$`
	{Commands: []laravel.Command{&Pointed{}}},
	{Commands: []laravel.Command{Kept{&Pointed{}}}},
	{Commands: []laravel.Command{&Kept{&Pointed{}}}},
	{Commands: []laravel.Command{&Off{}}},
}

// Packages register their commands.
var Packages = []func(app *laravel.Registrar){
	func(app *laravel.Registrar) { app.Commands(&Handed{}) },
	func(app *laravel.Registrar) {
		(*laravel.Registrar).Commands(app, Told{}) // want `the Aliases method of command told:run \(misdeclared\.Told\) from a package has a pointer receiver, so Laravel would ignore it: register a \*misdeclared\.Told instead, or use a value receiver$`
	},
}

// A Wrong has each method with another signature.
type Wrong struct{ runs }

// Flags takes a flag set without its pointer.
func (*Wrong) Flags(flag.FlagSet) { // want `the Flags method of command case:run \(\*misdeclared\.Wrong\) from Options\.Commands has signature func\(\*misdeclared\.Wrong, flag\.FlagSet\), so Laravel would ignore it: declare it as Flags\(flags \*flag\.FlagSet\)$`
}

// Arguments gives the names only.
func (*Wrong) Arguments() []string { // want `the Arguments method of command case:run \(\*misdeclared\.Wrong\) from Options\.Commands has signature func\(\*misdeclared\.Wrong\) \[\]string, so Laravel would ignore it: declare it as Arguments\(\) \[\]laravel\.Argument$`
	return []string{"team"}
}

// Isolation doesn't take the arguments.
func (*Wrong) Isolation() console.Isolation { // want `the Isolation method of command case:run \(\*misdeclared\.Wrong\) from Options\.Commands has signature func\(\*misdeclared\.Wrong\) console\.Isolation, so Laravel would ignore it: declare it as Isolation\(args \[\]string\) console\.Isolation$`
	return console.Isolation{}
}

// Signals gives one signal.
func (*Wrong) Signals() os.Signal { // want `the Signals method of command case:run \(\*misdeclared\.Wrong\) from Options\.Commands has signature func\(\*misdeclared\.Wrong\) os\.Signal, so Laravel would ignore it: declare it as Signals\(\) \[\]os\.Signal$`
	return os.Interrupt
}

// Aliases gives the names or an error.
func (*Wrong) Aliases() ([]string, error) { // want `the Aliases method of command case:run \(\*misdeclared\.Wrong\) from Options\.Commands has signature func\(\*misdeclared\.Wrong\) \(\[\]string, error\), so Laravel would ignore it: declare it as Aliases\(\) \[\]string$`
	return []string{"wrong"}, nil
}

// LongRunning gives an error too.
func (*Wrong) LongRunning() (bool, error) { // want `the LongRunning method of command case:run \(\*misdeclared\.Wrong\) from Options\.Commands has signature func\(\*misdeclared\.Wrong\) \(bool, error\), so Laravel would ignore it: declare it as LongRunning\(\) bool$`
	return true, nil
}

// WithTicks takes a context.
func (*Wrong) WithTicks(context.Context) bool { // want `the WithTicks method of command case:run \(\*misdeclared\.Wrong\) from Options\.Commands has signature func\(\*misdeclared\.Wrong, context\.Context\) bool, so Laravel would ignore it: declare it as WithTicks\(\) bool$`
	return true
}

// A Bare has methods with a purpose of their own.
type Bare struct{ runs }

// Flags counts the flags.
func (Bare) Flags() map[string]bool { // want `the Flags method of command case:run \(misdeclared\.Bare\) from Options\.Commands has signature func\(misdeclared\.Bare\) map\[string\]bool, so Laravel would ignore it: declare it as Flags\(flags \*flag\.FlagSet\)$`
	return nil
}

// Arguments finds the arguments of a query.
func (Bare) Arguments(query string) []string { // want `the Arguments method of command case:run \(misdeclared\.Bare\) from Options\.Commands has signature func\(misdeclared\.Bare, string\) \[\]string, so Laravel would ignore it: declare it as Arguments\(\) \[\]laravel\.Argument$`
	return []string{query}
}

// Isolation takes any number of arguments, which isn't one slice of them.
func (Bare) Isolation(...string) console.Isolation { // want `the Isolation method of command case:run \(misdeclared\.Bare\) from Options\.Commands has signature func\(misdeclared\.Bare, \.\.\.string\) console\.Isolation, so Laravel would ignore it: declare it as Isolation\(args \[\]string\) console\.Isolation$`
	return console.Isolation{}
}

// Signals gives the signals by their own type.
func (Bare) Signals() []syscall.Signal { // want `the Signals method of command case:run \(misdeclared\.Bare\) from Options\.Commands has signature func\(misdeclared\.Bare\) \[\]syscall\.Signal, so Laravel would ignore it: declare it as Signals\(\) \[\]os\.Signal$`
	return nil
}

// Aliases sets the names. A value lacks it, and its message names the pointer.
func (*Bare) Aliases(names ...string) *Bare { // want `the Aliases method of command case:run \(\*misdeclared\.Bare\) from Options\.Commands has signature func\(\*misdeclared\.Bare, \.\.\.string\) \*misdeclared\.Bare, so Laravel would ignore it: declare it as Aliases\(\) \[\]string$`
	return &Bare{}
}

// LongRunning gives a limit.
func (Bare) LongRunning() time.Duration { // want `the LongRunning method of command case:run \(misdeclared\.Bare\) from Options\.Commands has signature func\(misdeclared\.Bare\) time\.Duration, so Laravel would ignore it: declare it as LongRunning\(\) bool$`
	return time.Hour
}

// WithTicks marks the command.
func (Bare) WithTicks() { // want `the WithTicks method of command case:run \(misdeclared\.Bare\) from Options\.Commands has signature func\(misdeclared\.Bare\), so Laravel would ignore it: declare it as WithTicks\(\) bool$`
}

// An aside is embedded in commands, and is none itself.
type aside struct{}

// Flags returns the flag set.
func (aside) Flags() *flag.FlagSet { return nil } // want `the Flags method of command case:run \(misdeclared\.Mixed\) from Options\.Commands has signature func\(misdeclared\.Mixed\) \*flag\.FlagSet, so Laravel would ignore it: declare it as Flags\(flags \*flag\.FlagSet\)$`

// These have a method from a type that they embed. The method that two of them have has
// one report, with the name of the first.
type (
	Mixed struct {
		runs
		aside
	}
	Second struct {
		runs
		aside
	}
)

// An Idle asks for ticks, and doesn't say that it is long-running.
type Idle struct{ runs }

// WithTicks asks for none, and the framework refuses it all the same.
func (Idle) WithTicks() bool { return false } // want `command case:run \(misdeclared\.Idle\) from Options\.Commands defines WithTicks without LongRunning, so ticks would never run: declare LongRunning\(\) bool returning true$`

// A Used has a method that the package calls.
type Used struct{ runs }

// Arguments names the arguments.
func (Used) Arguments() []string { return nil } // want `the Arguments method of command case:run \(\*misdeclared\.Used\) from Options\.Commands has signature func\(\*misdeclared\.Used\) \[\]string, so Laravel would ignore it: declare it as Arguments\(\) \[\]laravel\.Argument(?<hint> \(or rename it, since the package calls it\))$`

// Usage shows the arguments.
func (u Used) Usage() int { return len(u.Arguments()) }

// These have a method of another package, or of an interface.
type (
	Borrowed struct { // want `the Arguments method of command case:run \(misdeclared\.Borrowed\) from Options\.Commands has signature func\(misdeclared\.Borrowed\) \[\]string, so Laravel would ignore it: declare it as Arguments\(\) \[\]laravel\.Argument(?<hint> \(it is a method of base\.Listed\))$`
		runs
		base.Listed
	}
	Logged struct { // want `the Flags method of command case:run \(\*misdeclared\.Logged\) from Options\.Commands has signature func\(\*misdeclared\.Logged\) int, so Laravel would ignore it: declare it as Flags\(flags \*flag\.FlagSet\)(?<hint> \(declare Flags\(flags \*flag\.FlagSet\) on misdeclared\.Logged\))$`
		runs
		*log.Logger
	}
	Asked struct { // want `command case:run \(\*misdeclared\.Asked\) from Options\.Commands defines WithTicks without LongRunning, so ticks would never run: declare LongRunning\(\) bool returning true$`
		runs
		base.Ticking
	}
	Hidden struct { // want `command case:run \(misdeclared\.Hidden\) from Options\.Commands defines WithTicks without LongRunning, so ticks would never run: declare LongRunning\(\) bool returning true$`
		runs
		ticking
	}
	ticking interface{ WithTicks() bool }
)

// A Boxed is a command of any type.
type Boxed[T any] struct{ runs }

// Signals gives one signal.
func (Boxed[T]) Signals() os.Signal { return os.Interrupt } // want `the Signals method of command case:run \(\*misdeclared\.Boxed\[int\]\) from Options\.Commands has signature func\(\*misdeclared\.Boxed\[int\]\) os\.Signal, so Laravel would ignore it: declare it as Signals\(\) \[\]os\.Signal$`

// A Halved has a method with another signature, which a value has too.
type Halved struct{ runs }

// Aliases gives one name.
func (Halved) Aliases() string { return "half" } // want `the Aliases method of command case:run \(misdeclared\.Halved\) from Options\.Commands has signature func\(misdeclared\.Halved\) string, so Laravel would ignore it: declare it as Aliases\(\) \[\]string$`

// A Handed is a package's.
type Handed struct{ runs }

// Aliases gives one name.
func (*Handed) Aliases() string { return "handed" } // want `the Aliases method of command case:run \(\*misdeclared\.Handed\) from a package has signature func\(\*misdeclared\.Handed\) string, so Laravel would ignore it: declare it as Aliases\(\) \[\]string$`

// A Told is a package's, and has a name of its own.
type Told struct{ runs }

const told = "told"

// Name names the command.
func (Told) Name() string { return told + ":run" }

// Aliases gives the other names.
func (*Told) Aliases() []string { return []string{"told"} }

// An Off isn't long-running, and asks for no ticks.
type Off struct{ runs }

// LongRunning says that the command ends by itself.
func (*Off) LongRunning() bool { return false }

// WithTicks asks for ticks, which don't run. The framework doesn't refuse this.
func (*Off) WithTicks() bool { return true }

// A Pointed has each method with a pointer receiver.
type Pointed struct{ runs }

// Flags declares no option.
func (*Pointed) Flags(*flag.FlagSet) {}

// Arguments gives the arguments.
func (*Pointed) Arguments() []laravel.Argument { return nil }

// Isolation keeps two runs apart.
func (*Pointed) Isolation([]string) console.Isolation { return console.Isolation{} }

// Signals gives the signals.
func (*Pointed) Signals() []os.Signal { return []os.Signal{syscall.SIGTERM} }

// Aliases gives the other names.
func (*Pointed) Aliases() []string { return []string{"pointed"} }

// LongRunning says that the command runs until it is stopped.
func (*Pointed) LongRunning() bool { return true }

// WithTicks asks for the application's ticks.
func (*Pointed) WithTicks() bool { return true }

// A Kept has each method as the framework asks for it, so its value has them too.
type Kept struct{ *Pointed }
