package ignored

import (
	"flag"
	"os"
	"time"

	"go.laravel.com"
	"go.laravel.com/console"

	"example.com/app/app/ignored/base"
)

// The oracle runs nothing of this file. But for Boxed and one in Registered, no command here
// has a report: the type is no command, the method has a purpose of its own, or the
// analyzer isn't sure.

// A Table is no command.
type Table struct{ runs int }

// Flags isn't the framework's.
func (Table) Flags(flag.FlagSet) {}

// Arguments isn't the framework's.
func (Table) Arguments() []string { return nil }

// Flags is no method.
func Flags(flag.FlagSet) {}

// An Other has methods with a purpose of their own.
type Other struct{ runs }

// Flags counts the flags.
func (Other) Flags() int { return 0 }

// Arguments finds the arguments of a query.
func (Other) Arguments(query string) []string { return []string{query} }

// Isolation gives a level.
func (Other) Isolation() int { return 0 }

// Signals gives the numbers of the signals.
func (Other) Signals() []int { return nil }

// Aliases sets the names.
func (o *Other) Aliases(names ...string) *Other { return o }

// LongRunning gives a limit.
func (Other) LongRunning() time.Duration { return time.Hour }

// WithTicks sets the ticks.
func (o *Other) WithTicks(ticks ...laravel.Tick) *Other { return o }

// A Named looks up its names.
type Named struct{ runs }

// Aliases finds the names in a language.
func (Named) Aliases(language string) []string { return []string{language} }

// A Used has a method that the package calls, and a Described has one that it calls
// through an interface.
type (
	Used      struct{ runs }
	Described struct{ runs }
	describer interface {
		Arguments() (laravel.Argument, error)
	}
)

// Arguments names the arguments.
func (Used) Arguments() []string { return nil }

// Again is another name of a command that has its report.
type Again = Bare

// Arguments gives the argument.
func (Described) Arguments() (laravel.Argument, error) { return laravel.Argument{}, nil }

func describe(d describer) (laravel.Argument, error) {
	if len(Used{}.Arguments()) == 0 {
		return laravel.Argument{}, nil
	}

	return d.Arguments()
}

// These are asked for no ticks, or by a method that isn't read.
type (
	Quiet struct{ runs }
	Asked struct {
		runs
		base.Ticking
	}
	Borrowed struct {
		runs
		base.Listed
	}
	Working struct {
		runs
		base.Working
	}
	Off    struct{ runs }
	Hidden struct {
		runs
		ticking
		declaring
	}
	ticking   interface{ WithTicks() bool }
	declaring interface{ Flags(*flag.FlagSet) }
)

// LongRunning says that the command ends by itself.
func (*Off) LongRunning() bool { return false }

// WithTicks asks for none.
func (*Off) WithTicks() bool { return false }

// A Boxed is a command of any type.
type Boxed[T any] struct{ runs }

// Signals gives one signal.
func (Boxed[T]) Signals() os.Signal { return os.Interrupt } // want `the framework never calls the Signals method of ignored\.Boxed\[T\], since it has another signature, `

// WithTicks asks for none.
func (Quiet) WithTicks() bool { return false }

// Registered are the ways to list a command. Each type has its report once.
func Registered(app *laravel.Registrar, more []laravel.Command) []laravel.Command {
	var hidden laravel.Command = Told{}
	app.Commands(more...)
	app.Commands(several())
	app.Commands(hidden)
	(*laravel.Registrar).Commands(app, Told{}, &Told{}) // want `the framework never calls the Aliases method of ignored\.Told, since it has a pointer receiver and the command is a value, so the command has no other name: list a \*ignored\.Told instead$`
	app.Commands(Told{}, Off{}, Working{})
	_ = []any{Late{}}
	own := func(...laravel.Command) {}
	own(Late{})
	new(table).Commands(Late{})

	return append(more, Late{})
}

// Told and Late have a method with a pointer receiver.
type (
	Told struct{ runs }
	Late struct{ runs }
)

// Aliases gives the other names.
func (*Told) Aliases() []string { return []string{"told"} }

// Aliases gives the other names.
func (*Late) Aliases() []string { return []string{"late"} }

// Signals gives the numbers of the signals, and isn't the framework's.
func (*Told) Signals() []int { return nil }

// A Last is listed in an array.
type Last struct{ runs }

// Isolation keeps two runs apart.
func (*Last) Isolation([]string) console.Isolation { return console.Isolation{} }

// Array has a command.
var Array = [...]laravel.Command{Last{}}

func several() laravel.Command { return Told{} }

type table struct{}

// Commands isn't the registrar's.
func (*table) Commands(...laravel.Command) {}
