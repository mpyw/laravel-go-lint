// Package ignored holds the cases of the optional methods of a console command. The
// oracle runs each command, and notes the methods that the framework calls.
package ignored

import (
	"context"
	"flag"
	"os"
	"syscall"

	"go.laravel.com"
	"go.laravel.com/console"

	"example.com/app/app/ignored/base"
	"example.com/app/app/ignored/called"
)

// A runs is what makes a type a command.
type runs struct{}

// Name names the command.
func (runs) Name() string { return "case:run" }

// Description describes the command.
func (runs) Description() string { return "Run the case" }

// Run does nothing.
func (runs) Run(context.Context, *console.Console) error { return nil }

// Commands are the commands that the oracle runs, each in an application of its own.
func Commands() []laravel.Command {
	return []laravel.Command{
		&Wrong{},
		&Bare{},
		&Mixed{},
		&Borrowed{},
		&Idle{},
		Kept{&Pointed{}},
		&Kept{&Pointed{}},
		&Pointed{},
		Pointed{}, // want `the framework never calls the Flags method of ignored\.Pointed, since it has a pointer receiver and the command is a value, so the command has no options of its own: list a \*ignored\.Pointed instead$` `the Arguments method of ignored\.Pointed, since it has a pointer receiver and the command is a value, so the command accepts no arguments: ` `the Isolation method of ignored\.Pointed, since it has a pointer receiver and the command is a value, so the command has no --isolated option, and two runs of it may overlap: ` `the Signals method of ignored\.Pointed, since it has a pointer receiver and the command is a value, so the command traps no signal: ` `the Aliases method of ignored\.Pointed, since it has a pointer receiver and the command is a value, so the command has no other name: ` `the LongRunning method of ignored\.Pointed, since it has a pointer receiver and the command is a value, so one trace span lasts as long as the command, and no tick runs while it does: ` `the WithTicks method of ignored\.Pointed, since it has a pointer receiver and the command is a value, so no tick runs while the command does: `
	}
}

// A Wrong has each method with another signature.
type Wrong struct{ runs }

// Flags takes a flag set without its pointer.
func (*Wrong) Flags(flag.FlagSet) { called.Note("Flags") } // want `the framework never calls the Flags method of ignored\.Wrong, since it has another signature, so the command has no options of its own: declare it as Flags\(flags \*flag\.FlagSet\)$`

// Arguments gives the names only.
func (*Wrong) Arguments() []string { // want `the framework never calls the Arguments method of ignored\.Wrong, since it has another signature, so the command accepts no arguments: declare it as Arguments\(\) \[\]laravel\.Argument$`
	called.Note("Arguments")

	return []string{"team"}
}

// Isolation doesn't take the arguments.
func (Wrong) Isolation() console.Isolation { // want `the framework never calls the Isolation method of ignored\.Wrong, since it has another signature, so the command has no --isolated option, and two runs of it may overlap: declare it as Isolation\(args \[\]string\) console\.Isolation$`
	called.Note("Isolation")

	return console.Isolation{}
}

// Signals gives one signal.
func (*Wrong) Signals() os.Signal { // want `the framework never calls the Signals method of ignored\.Wrong, since it has another signature, so the command traps no signal: declare it as Signals\(\) \[\]os\.Signal$`
	called.Note("Signals")

	return os.Interrupt
}

// Aliases gives the names or an error.
func (*Wrong) Aliases() ([]string, error) { // want `the framework never calls the Aliases method of ignored\.Wrong, since it has another signature, so the command has no other name: declare it as Aliases\(\) \[\]string$`
	called.Note("Aliases")

	return []string{"wrong"}, nil
}

// LongRunning gives an error too.
func (*Wrong) LongRunning() (bool, error) { // want `the framework never calls the LongRunning method of ignored\.Wrong, since it has another signature, so one trace span lasts as long as the command, and no tick runs while it does: declare it as LongRunning\(\) bool$`
	called.Note("LongRunning")

	return true, nil
}

// WithTicks takes a context.
func (*Wrong) WithTicks(context.Context) bool { // want `the framework never calls the WithTicks method of ignored\.Wrong, since it has another signature, so no tick runs while the command does: declare it as WithTicks\(\) bool$`
	called.Note("WithTicks")

	return true
}

// A Bare has each method with yet another signature.
type Bare struct{ runs }

// Flags uses the flags of the process.
func (Bare) Flags() { called.Note("Flags") } // want `the framework never calls the Flags method of ignored\.Bare, `

// Arguments gives one argument.
func (Bare) Arguments() laravel.Argument { // want `the framework never calls the Arguments method of ignored\.Bare, `
	called.Note("Arguments")

	return laravel.Argument{Name: "TEAM"}
}

// Isolation takes any number of arguments, which isn't one slice of them.
func (Bare) Isolation(...string) console.Isolation { // want `the framework never calls the Isolation method of ignored\.Bare, `
	called.Note("Isolation")

	return console.Isolation{}
}

// Signals gives the signals by their own type.
func (Bare) Signals() []syscall.Signal { // want `the framework never calls the Signals method of ignored\.Bare, `
	called.Note("Signals")

	return []syscall.Signal{syscall.SIGTERM}
}

// Aliases gives one name.
func (Bare) Aliases() string { // want `the framework never calls the Aliases method of ignored\.Bare, `
	called.Note("Aliases")

	return "bare"
}

// LongRunning marks the command.
func (Bare) LongRunning() { called.Note("LongRunning") } // want `the framework never calls the LongRunning method of ignored\.Bare, `

// WithTicks marks the command.
func (Bare) WithTicks() { called.Note("WithTicks") } // want `the framework never calls the WithTicks method of ignored\.Bare, `

// An aside is embedded in commands, and is none itself.
type aside struct{}

// Flags returns the flag set.
func (aside) Flags() *flag.FlagSet { // want `the framework never calls the Flags method of ignored\.Mixed, since it has another signature, so the command has no options of its own: declare it as Flags\(flags \*flag\.FlagSet\)$`
	called.Note("Flags")

	return nil
}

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
	Borrowed struct { // want `the framework never calls the Arguments method of ignored\.Borrowed, since it has another signature, so the command accepts no arguments: declare Arguments\(\) \[\]laravel\.Argument on ignored\.Borrowed$`
		runs
		base.Listed
	}
)

// An Idle asks for ticks, and doesn't say that it is long-running.
type Idle struct {
	runs
	on bool
}

// WithTicks asks for the application's ticks.
func (i Idle) WithTicks() bool { // want `the framework never calls the WithTicks method of ignored\.Idle, since the command has no LongRunning method, so no tick runs while the command does: declare LongRunning\(\) bool on ignored\.Idle, and return true$`
	called.Note("WithTicks")
	if i.on {
		return false
	}

	return !i.on
}

// A Pointed has each method with a pointer receiver.
type Pointed struct{ runs }

// Flags declares no option.
func (*Pointed) Flags(*flag.FlagSet) { called.Note("Flags") }

// Arguments gives the arguments.
func (*Pointed) Arguments() []laravel.Argument {
	called.Note("Arguments")

	return nil
}

// Isolation keeps two runs apart.
func (*Pointed) Isolation([]string) console.Isolation {
	called.Note("Isolation")

	return console.Isolation{}
}

// Signals gives the signals.
func (*Pointed) Signals() []os.Signal {
	called.Note("Signals")

	return []os.Signal{syscall.SIGTERM}
}

// Aliases gives the other names.
func (*Pointed) Aliases() []string {
	called.Note("Aliases")

	return []string{"pointed"}
}

// LongRunning says that the command runs until it is stopped.
func (*Pointed) LongRunning() bool {
	called.Note("LongRunning")

	return true
}

// WithTicks asks for the application's ticks.
func (*Pointed) WithTicks() bool {
	called.Note("WithTicks")

	return true
}

// A Kept has each method as the framework asks for it, so its value has them too.
type Kept struct{ *Pointed }
