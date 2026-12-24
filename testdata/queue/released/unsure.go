package released

import (
	"context"

	"go.laravel.com/queue"

	"example.com/app/queue/shared"
)

// The queue may run these again, or not. Their package doesn't show which, or not
// where the job is released.
type (
	Tuned    struct{}
	Guarded  struct{}
	Styled   struct{}
	Mended   struct{}
	Second   struct{}
	Unread   struct{}
	Mapped   struct{}
	Stored   struct{}
	Foreign  struct{}
	Bare     struct{}
	Nothing  struct{}
	Far      struct{ shared.Waiting }
	FarHeld  struct{ shared.Waiting }
	Aside    struct{}
	Through  struct{}
	Unlisted struct{}
	Voided   struct{}
	Emptied  struct{}
	Argued   struct{}
)

// Handle runs the job.
func (Tuned) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions is a method of the pointer, which is another mistake.
func (*Tuned) JobOptions() queue.Options { return queue.Options{Tries: 3} }

// Handle runs the job.
func (Guarded) Handle(context.Context) error { return queue.Release(soon()) }

// Middleware is a method of the pointer, which is another mistake.
func (*Guarded) Middleware() []queue.Middleware { return []queue.Middleware{twice} }

// Handle runs the job.
func (Styled) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions returns something else, which the framework doesn't read.
func (Styled) JobOptions() map[string]int { return map[string]int{"tries": 3} }

// Handle fails for good in place of a release.
func (Mended) Handle(context.Context) (err error) {
	defer func() { err = queue.Fail(err) }()

	return queue.Release(soon())
}

// Handle runs the job.
func (Second) Handle(context.Context) error { return nil }

// Middleware holds the job, in what another middleware wraps.
func (Second) Middleware() []queue.Middleware { return []queue.Middleware{twice, hold} }

var held queue.Middleware = hold

// Handle runs the job.
func (Unread) Handle(context.Context) error { return nil }

// Middleware is in a variable.
func (Unread) Middleware() []queue.Middleware { return []queue.Middleware{held} }

func made(n int) queue.Middleware {
	if n > 0 {
		return through
	}

	return hold
}

// Handle runs the job.
func (Mapped) Handle(context.Context) error { return nil }

// Middleware is what a function chooses.
func (Mapped) Middleware() []queue.Middleware { return []queue.Middleware{made(1)} }

// Handle runs the job.
func (Stored) Handle(context.Context) error { return nil }

// Middleware is a list in a variable.
func (Stored) Middleware() []queue.Middleware {
	list := []queue.Middleware{hold}

	return list
}

// Handle runs the job.
func (Foreign) Handle(context.Context) error { return nil }

// Middleware is another package's.
func (Foreign) Middleware() []queue.Middleware { return []queue.Middleware{shared.Hold} }

// Handle runs the job.
func (Bare) Handle(context.Context) error { return queue.Release(soon()) }

// Middleware wraps the job in nothing.
func (Bare) Middleware() []queue.Middleware { return []queue.Middleware{} }

// Handle runs the job.
func (Nothing) Handle(ctx context.Context) error { return context.Cause(ctx) }

// JobOptions is another package's.
func (FarHeld) JobOptions() queue.Options { return shared.Options }

// Handle runs the job, and gives a release to nothing.
func (Aside) Handle(context.Context) error {
	_ = func() error { return queue.Release(soon()) }

	return nil
}

var release = queue.Release

// Handle releases the job through a variable.
func (Through) Handle(context.Context) error { return release(soon()) }

// Handle runs the job.
func (Unlisted) Handle(context.Context) error { return queue.Release(soon()) }

// Handle runs the job.
func (Voided) Handle(context.Context) error { return queue.Release(soon()) }

// Middleware gives nothing, which stops the boot of an application that lists the job.
func (Voided) Middleware() {}

// Handle runs the job.
func (Emptied) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions gives nothing.
func (Emptied) JobOptions() {}

// Handle runs the job.
func (Argued) Handle(context.Context) error { return nil }

// Middleware takes a context, which stops the boot too.
func (Argued) Middleware(context.Context) []queue.Middleware { return []queue.Middleware{hold} }

// A Gen is generic. Its fix is in its declaration.
type Gen[T any] struct{ Value T }

// Handle runs the job.
func (*Gen[T]) Handle(context.Context) error {
	return queue.Release(soon()) // want `^the queue never runs \*released\.Gen\[int\] again after this release, since it has no JobOptions method, and so a single try: declare JobOptions\(\) queue\.Options on \*released\.Gen\[T\], and return a RetryFor, such as time\.Hour, or a Tries of 2 or more$`
}

// Unsure is a list of them, but for one that nothing here gives the queue.
var Unsure = []any{
	Tuned{}, Guarded{}, Styled{}, Mended{}, Second{}, Unread{}, Mapped{}, Stored{}, Foreign{}, Bare{}, Nothing{}, Far{}, FarHeld{}, Aside{}, Through{},
	Voided{}, Emptied{}, Argued{}, &Gen[int]{},
	User{},
}

// A User is no job.
type User struct{}

// Unknown gives the queue a job whose name isn't known.
func Unknown[T any](ctx context.Context) error {
	type local struct{ Chore }
	_, err := queue.Dispatch(ctx, local{})

	return err
}
