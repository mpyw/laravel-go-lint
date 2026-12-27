package ignored

import (
	"flag"

	"go.laravel.com"
)

// The oracle runs nothing of this file. No command here has a report, but for Told: the
// type is no command, or the package doesn't show that a value of it is listed.

// A Table is no command.
type Table struct{ runs int }

// Flags isn't the framework's.
func (Table) Flags(flag.FlagSet) {}

// Arguments isn't the framework's.
func (Table) Arguments() []string { return nil }

// Flags is no method.
func Flags(flag.FlagSet) {}

// Again is another name of a command that has its report.
type Again = Wrong

// An Off is long-running only by its method, and the framework takes it as it is.
type Off struct{ runs }

// LongRunning says that the command ends by itself.
func (Off) LongRunning() bool { return false }

// WithTicks asks for ticks.
func (Off) WithTicks() bool { return true }

// A Hidden has the framework's Flags from an interface.
type Hidden struct {
	runs
	declaring
}

type declaring interface{ Flags(*flag.FlagSet) }

// Registered are the ways to list a command. Each type has its report once.
func Registered(app *laravel.Registrar, more []laravel.Command) []laravel.Command {
	var hidden laravel.Command = Told{}
	app.Commands(more...)
	app.Commands(several())
	app.Commands(hidden)
	app.Commands(nil)
	_ = []laravel.Command{Told{}, &Told{}} // want `an application with the command ignored\.Told doesn't start, since its Aliases method has a pointer receiver and the command is a value: list a \*ignored\.Told$`
	_ = []laravel.Command{Told{}, Off{}}
	_ = []any{Unlisted{}}
	own := func(...laravel.Command) {}
	own(Unlisted{})
	new(table).Commands(Unlisted{})

	return append(more, Unlisted{})
}

// Told and Unlisted have a method with a pointer receiver.
type (
	Told struct {
		runs
		aliased
	}
	Unlisted struct {
		runs
		aliased
	}
)

// Array has a command.
var Array = [...]laravel.Command{Unlisted{}}

func several() laravel.Command { return Told{} }

type table struct{}

// Commands isn't the registrar's.
func (*table) Commands(...laravel.Command) {}

// A Common has a command's methods, and is only embedded in one that is listed. Its own
// Aliases and WithTicks would stop the boot, and Whole declares both as the framework
// asks for them.
type (
	Common struct{ runs }
	Whole  struct{ Common }
)

// Aliases gives one name.
func (Common) Aliases() string { return "common" }

// WithTicks asks for ticks.
func (Common) WithTicks() bool { return true }

// Aliases gives the names.
func (w Whole) Aliases() []string { return []string{w.Common.Aliases()} }

// LongRunning says that the command runs on.
func (Whole) LongRunning() bool { return true }

var _ = []laravel.Command{Whole{}, &Twin{}}

// A Twin embeds what Mixed does, whose method has its report for Mixed.
type Twin struct {
	runs
	aside
}
