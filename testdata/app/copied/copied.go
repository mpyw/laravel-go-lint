// Package copied holds the cases of the options that a command's Flags method binds. The
// oracle runs each command with its options, and compares what Run sees.
package copied

import (
	"context"
	"flag"
	"time"

	"go.laravel.com"
	"go.laravel.com/console"
)

// Seen is what the last command saw of its option --days.
var Seen int

// A runs is what makes a type a command, but for its Run method.
type runs struct{}

// Name names the command.
func (runs) Name() string { return "case:run" }

// Description describes the command.
func (runs) Description() string { return "Run the case" }

// A Case is a command, and what it is given besides --days=7.
type Case struct {
	Command laravel.Command
	Args    []string
}

// Cases are the commands that the oracle runs, each in an application of its own.
func Cases() []Case {
	return []Case{
		{Command: Value{}},
		{Command: &Value{}},
		{Command: Read{days: 30}},
		{Command: Deep{}},
		{Command: Mixed{opts: &options{}}},
		{Command: Outer{}},
		{Command: &Right{}},
		{Command: Pointer{&options{}}},
		{Command: Promoted{&options{}}},
		{Command: Global{}},
		{Command: Linked{}},
		{Command: LinkedField{}},
		{Command: Stored{}},
		{Command: Later{}, Args: []string{"--apply=x"}},
		{Command: Found{}},
		{Command: Given{}},
		{Command: Told{}},
		{Command: Asked{}},
	}
}

// A Value binds a field of its copy.
type Value struct {
	runs
	days  int
	force bool
	wait  time.Duration
}

// Flags declares the options. The first has the report.
func (v Value) Flags(flags *flag.FlagSet) {
	flags.IntVar(&v.days, "days", 30, "Delete drafts older than this many `days`") // want `v\.days is never set in Run, since Flags has a value receiver and sets it on a copy: give Flags the receiver \*copied\.Value, and list a \*copied\.Value$`
	flags.BoolVar(&v.force, "force", false, "")
	flags.DurationVar(&v.wait, "wait", time.Second, "")
}

// Run keeps what it sees.
func (v Value) Run(context.Context, *console.Console) error {
	Seen = v.days

	return nil
}

// A Read gives its field as the default.
type Read struct {
	runs
	days int
}

// Flags declares the options.
func (r Read) Flags(flags *flag.FlagSet) {
	flags.Bool("force", false, "")
	flags.Func("apply", "", func(string) error { return nil })
	flags.IntVar(&r.days, "days", -r.days, "") // want `r\.days is never set in Run, since Flags has a value receiver and sets it on a copy: give Flags the receiver \*copied\.Read, and list a \*copied\.Read`
}

func (r *Read) see() { Seen = r.days }

// Run keeps what it sees.
func (r Read) Run(context.Context, *console.Console) error {
	r.see()

	return nil
}

type options struct{ days, limit int }

// A Deep has its options in a struct.
type Deep struct {
	runs
	opts options
}

// Flags declares the options.
func (d Deep) Flags(flags *flag.FlagSet) {
	flags.IntVar(&d.opts.days, "days", 30, "") // want `d\.opts\.days is never set in Run, since Flags has a value receiver and sets it on a copy: give Flags the receiver \*copied\.Deep, and list a \*copied\.Deep`
}

// Run keeps what it sees.
func (d Deep) Run(context.Context, *console.Console) error {
	Seen = d.opts.days

	return nil
}

// A Mixed has one option behind a pointer, and one that isn't.
type Mixed struct {
	runs
	opts *options
	days int
}

// Flags declares the options.
func (m Mixed) Flags(flags *flag.FlagSet) {
	flags.IntVar(&m.opts.limit, "limit", -m.days, "")
	flags.IntVar(&m.days, "days", 30, "") // want `m\.days is never set in Run, since Flags has a value receiver and sets it on a copy: give Flags the receiver \*copied\.Mixed, and list a \*copied\.Mixed`
}

// Run keeps what it sees.
func (m Mixed) Run(context.Context, *console.Console) error {
	Seen = m.days

	return nil
}

// A Common is embedded in commands, and an Outer is one.
type (
	Common struct{ days int }
	Outer  struct {
		runs
		Common
	}
)

// Flags declares the options.
func (c Common) Flags(flags *flag.FlagSet) {
	flags.IntVar(&c.days, "days", 30, "") // want `c\.days is never set in Run, since Flags has a value receiver and sets it on a copy: give Flags the receiver \*copied\.Common, and list a \*copied\.Outer`
}

// Run keeps what it sees.
func (o Outer) Run(context.Context, *console.Console) error {
	Seen = o.days

	return nil
}

// A Right has a pointer receiver.
type Right struct {
	runs
	days int
}

// Flags declares the options.
func (r *Right) Flags(flags *flag.FlagSet) { flags.IntVar(&r.days, "days", 30, "") }

// Run keeps what it sees. It gets its copy after Flags.
func (r Right) Run(context.Context, *console.Console) error {
	Seen = r.days

	return nil
}

// A Pointer holds its options behind a pointer.
type Pointer struct{ opts *options }

// Name names the command.
func (Pointer) Name() string { return "case:run" }

// Description describes the command.
func (Pointer) Description() string { return "Run the case" }

// Flags declares the options.
func (p Pointer) Flags(flags *flag.FlagSet) { flags.IntVar(&p.opts.days, "days", 30, "") }

// Run keeps what it sees.
func (p Pointer) Run(context.Context, *console.Console) error {
	Seen = p.opts.days

	return nil
}

// A Promoted embeds the pointer to its options.
type Promoted struct{ *options }

// Name names the command.
func (Promoted) Name() string { return "case:run" }

// Description describes the command.
func (Promoted) Description() string { return "Run the case" }

// Flags declares the options.
func (p Promoted) Flags(flags *flag.FlagSet) { flags.IntVar(&p.days, "days", 30, "") }

// Run keeps what it sees.
func (p Promoted) Run(context.Context, *console.Console) error {
	Seen = p.days

	return nil
}

// These are where the commands below keep an option.
var (
	days    int
	linked  *Linked
	field   *int
	stored  *flag.FlagSet
	applied int
	found   *flag.Flag
	given   *int
	told    *Told
	asked   func() int
)

// A Global binds a variable of the package.
type Global struct{ runs }

// Flags declares the options.
func (Global) Flags(flags *flag.FlagSet) { flags.IntVar(&days, "days", 30, "") }

// Run keeps what it sees.
func (Global) Run(context.Context, *console.Console) error {
	Seen = days

	return nil
}

// A Linked keeps the address of the copy.
type Linked struct {
	runs
	days int
}

// Flags declares the options.
func (l Linked) Flags(flags *flag.FlagSet) {
	linked = &l
	flags.IntVar(&l.days, "days", 30, "")
}

// Run keeps what it sees.
func (Linked) Run(context.Context, *console.Console) error {
	Seen = linked.days

	return nil
}

// A LinkedField keeps the address of the field.
type LinkedField struct {
	runs
	days int
}

// Flags declares the options.
func (l LinkedField) Flags(flags *flag.FlagSet) {
	flags.IntVar(&l.days, "days", 30, "")
	field = &l.days
}

// Run keeps what it sees.
func (LinkedField) Run(context.Context, *console.Console) error {
	Seen = *field

	return nil
}

// A Stored keeps the flag set.
type Stored struct {
	runs
	days int
}

// Flags declares the options.
func (s Stored) Flags(flags *flag.FlagSet) {
	flags.IntVar(&s.days, "days", 30, "")
	stored = flags
}

// Run keeps what it sees.
func (Stored) Run(context.Context, *console.Console) error {
	Seen = stored.Lookup("days").Value.(flag.Getter).Get().(int)

	return nil
}

// A Later reads the field in the function of another option.
type Later struct {
	runs
	days int
}

// Flags declares the options.
func (l Later) Flags(flags *flag.FlagSet) {
	flags.IntVar(&l.days, "days", 30, "")
	flags.Func("apply", "", func(string) error {
		applied = l.days

		return nil
	})
}

// Run keeps what it sees.
func (Later) Run(context.Context, *console.Console) error {
	Seen = applied

	return nil
}

// A Found looks its option up.
type Found struct {
	runs
	days int
}

// Flags declares the options.
func (f Found) Flags(flags *flag.FlagSet) {
	flags.IntVar(&f.days, "days", 30, "")
	found = flags.Lookup("days")
}

// Run keeps what it sees.
func (Found) Run(context.Context, *console.Console) error {
	Seen = found.Value.(flag.Getter).Get().(int)

	return nil
}

// A Given gives the address to another function.
type Given struct {
	runs
	days int
}

func keep(p *int) *int {
	given = p

	return p
}

// Flags declares the options.
func (g Given) Flags(flags *flag.FlagSet) { flags.IntVar(keep(&g.days), "days", 30, "") }

// Run keeps what it sees.
func (Given) Run(context.Context, *console.Console) error {
	Seen = *given

	return nil
}

// A Told keeps itself in a method with a pointer receiver.
type Told struct {
	runs
	days int
}

func (t *Told) keep() { told = t }

// Flags declares the options.
func (t Told) Flags(flags *flag.FlagSet) {
	t.keep()
	flags.IntVar(&t.days, "days", 30, "")
}

// Run keeps what it sees.
func (Told) Run(context.Context, *console.Console) error {
	Seen = told.days

	return nil
}

// An Asked reads the flag set later.
type Asked struct {
	runs
	days int
}

// Flags declares the options.
func (a Asked) Flags(flags *flag.FlagSet) {
	flags.IntVar(&a.days, "days", 30, "")
	asked = func() int { return flags.Lookup("days").Value.(flag.Getter).Get().(int) }
}

// Run keeps what it sees.
func (Asked) Run(context.Context, *console.Console) error {
	Seen = asked()

	return nil
}
