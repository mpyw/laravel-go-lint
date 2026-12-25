package jobsignature

import (
	"context"

	"go.laravel.com/queue"

	"example.com/app/queue/shared"
)

// The framework calls none of the methods below, but they may be meant for something else.

// Numbered has a number of options.
type Numbered struct{}

// Handle runs the job.
func (Numbered) Handle(context.Context) error { return nil }

// JobOptions counts something.
func (Numbered) JobOptions() int { return 5 }

// Charged is run by code of its own, which asks for the options.
type Charged struct{}

// Handle runs the job.
func (Charged) Handle(context.Context) error { return nil }

// JobOptions gives the options of a customer.
func (Charged) JobOptions(customer int64) queue.Options { return queue.Options{Tries: int(customer)} }

func charge(customer int64) queue.Options { return Charged{}.JobOptions(customer) }

// Plain has an ID, and no options that ask for it.
type Plain struct{}

// Handle runs the job.
func (Plain) Handle(context.Context) error { return nil }

// DebounceID tells something apart.
func (Plain) DebounceID() int64 { return 1 }

// Broken has options that the framework never reads, which has a report, so nothing asks
// for its ID.
type Broken struct{}

// Handle runs the job.
func (Broken) Handle(context.Context) error { return nil }

// JobOptions gives nothing.
func (Broken) JobOptions() {}

// DebounceID tells something apart.
func (Broken) DebounceID() int64 { return 1 }

// Mapper is no job.
type Mapper struct{}

// JobOptions gives the options of a job.
func (Mapper) JobOptions(job string) queue.Options { return queue.Options{Queue: job} }

// Typed has a method with a type parameter.
type Typed struct{}

// Handle runs the job.
func (Typed) Handle(context.Context) error { return nil }

// JobOptions gives the options of T.
func (Typed) JobOptions[T any]() queue.Options { return queue.Options{} }

// Foreign has the method of another package.
type Foreign struct{ shared.Tuned }

// Handle runs the job.
func (Foreign) Handle(context.Context) error { return nil }

// Alias is another name of a job that has a report.
type Alias = Retried

// Stopped has a method whose signature stops the boot, which a list reports.
type Stopped struct{}

// Handle runs the job.
func (Stopped) Handle(context.Context) error { return nil }

// JobName takes a language.
func (Stopped) JobName(language string) string { return language }

// UniqueID gives a number.
func (Stopped) UniqueID() int64 { return 1 }

// Based is used by a job of a test only.
type Based struct{}

// JobOptions gives five tries.
func (Based) JobOptions(context.Context) queue.Options { return queue.Options{Tries: 5} }

// Defaults is a value.
const Defaults = 5
