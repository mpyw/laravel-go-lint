package copied

import (
	"context"
	"flag"

	"go.laravel.com/console"
)

// The oracle runs nothing of this file. Each command here loses its option, and the
// analyzer isn't sure of it, or there is nothing that it could lose.

// A level is an option of a type of its own.
type level int

func (l *level) String() string { return "" }

// Set reads the level.
func (l *level) Set(string) error { return nil }

func (l *level) bind(flags *flag.FlagSet) { flags.Var(l, "level", "") }

// A Typed binds its field through an interface.
type Typed struct {
	silent
	level level
}

// Flags declares the options.
func (t Typed) Flags(flags *flag.FlagSet) { flags.Var(&t.level, "level", "") }

// A Bound binds its field in a method of the field.
type Bound struct {
	silent
	level level
}

// Flags declares the options.
func (b Bound) Flags(flags *flag.FlagSet) { b.level.bind(flags) }

// A Counted has its option in a list.
type Counted struct {
	silent
	days [2]int
}

// Flags declares the options.
func (c Counted) Flags(flags *flag.FlagSet) { flags.IntVar(&c.days[0], "days", 30, "") }

// These bind their field by another function than one of the flag set's.
type (
	Helped struct {
		silent
		days int
	}
	Owned   Helped
	Method  Helped
	Process Helped
	Wrapped Helped
)

func bind(days *int, flags *flag.FlagSet) { flags.IntVar(days, "days", 30, "") }

// Flags declares the options.
func (h Helped) Flags(flags *flag.FlagSet) { bind(&h.days, flags) }

// Flags declares the options.
func (o Owned) Flags(*flag.FlagSet) {
	own := flag.NewFlagSet("own", flag.ContinueOnError)
	own.IntVar(&o.days, "days", 30, "")
}

// Flags declares the options.
func (m Method) Flags(flags *flag.FlagSet) {
	declare := flags.IntVar
	declare(&m.days, "days", 30, "")
}

// Flags declares the options of the process.
func (p Process) Flags(*flag.FlagSet) { flag.CommandLine.IntVar(&p.days, "days", 30, "") }

// Flags declares the options.
func (w Wrapped) Flags(flags *flag.FlagSet) { flags.Var(value(&w.days), "days", "") }

func value(*int) flag.Value { return new(level) }

// A silent is what makes a type a command.
type silent struct{ runs }

// Run does nothing.
func (silent) Run(context.Context, *console.Console) error { return nil }
