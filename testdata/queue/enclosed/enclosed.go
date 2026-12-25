// Package enclosed holds the cases of the chains and the batches that a program gives where
// the queue takes none. Each case runs in a job of a batch.
package enclosed

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/schedule"
)

// Import is a job.
type Import struct{}

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// Index is another.
type Index struct{}

// Handle runs the job.
func (Index) Handle(context.Context) error { return nil }

// Known are the jobs that the application knows.
var Known = []any{Import{}, Index{}, Merge{}}

// Cases are the chains and the batches.
var Cases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}, queue.NewChain(Index{})).Dispatch(ctx) // want `a chain can't hold another chain: add its jobs with Then$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}).Then(queue.NewChain(Index{}).OnQueue("slow")).Dispatch(ctx) // want `a chain can't hold another chain: add its jobs with Then$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.OnQueue("slow").Chain([]any{Import{}, queue.NewChain(Index{})}).Dispatch(ctx) // want `a chain can't hold another chain: add its jobs with Then$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.From(ctx).Chain(queue.NewChain(Index{})).Dispatch(ctx) // want `a chain can't hold another chain: add its jobs with Then$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.NewBatch(queue.NewChain(Import{}, queue.NewChain(Index{}))).Dispatch(ctx) // want `a chain can't hold another chain: add its jobs with Then$`
		return err
	},
	func(ctx context.Context) error {
		queue.AttemptOf(ctx).PrependToChain(queue.NewChain(Import{}, Index{})) // want `a chain can't hold another chain: add its jobs with Then(?<hint> \(give PrependToChain the jobs of the chain, not the chain\))$`
		return nil
	},
	func(ctx context.Context) error {
		queue.AttemptOf(ctx).AppendToChain(Import{}, (queue.NewChain(Index{}))) // want `a chain can't hold another chain: add its jobs with Then(?<hint> \(give AppendToChain the jobs of the chain, not the chain\))$`
		return nil
	},
	func(ctx context.Context) error {
		// Its jobs alone would run on another queue.
		queue.AttemptOf(ctx).AppendToChain(queue.NewChain(Import{}, Index{}).OnQueue("slow")) // want `a chain can't hold another chain: add its jobs with Then$`
		return nil
	},
	func(ctx context.Context) error {
		rest := queue.NewChain(Import{}, Index{})
		queue.AttemptOf(ctx).AppendToChain(rest) // want `a chain can't hold another chain: add its jobs with Then$`
		return nil
	},
	func(ctx context.Context) error {
		queue.AttemptOf(ctx).AddToBatch(queue.NewChain(Import{}, Index{})) // want `a chain can't hold another chain: add its jobs with Then(?<hint> \(AddToBatch takes no chain: add its first job, which can add the next with AppendToChain\))$`
		return nil
	},
	func(ctx context.Context) error {
		// The hint would leave out the queue.
		queue.AttemptOf(ctx).AddToBatch(queue.NewChain(Import{}, Index{}).OnQueue("slow")) // want `a chain can't hold another chain: add its jobs with Then$`
		return nil
	},
	func(ctx context.Context) error {
		rest := queue.NewChain(Import{}, Index{}).OnQueue("slow")
		queue.AttemptOf(ctx).AddToBatch(rest) // want `a chain can't hold another chain: add its jobs with Then$`
		return nil
	},
	func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}, queue.NewBatch(Index{})).Dispatch(ctx) // want `a chain in a batch can't hold another batch(?<hint> \(give the outer batch the jobs of the batch, not the batch\))$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.OnQueue("slow").Batch(queue.NewBatch(Index{}).Name("index")).Dispatch(ctx) // want `a chain in a batch can't hold another batch$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.NewBatch(queue.NewChain(Import{}, queue.NewBatch(Index{}))).Dispatch(ctx) // want `a chain in a batch can't hold another batch$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.From(ctx).Batch((queue.NewChain(Import{}).Then(queue.NewBatch(Index{})).OnQueue("slow"))).Dispatch(ctx) // want `a chain in a batch can't hold another batch$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, queue.NewChain(Import{}, Index{})) // want `\*queue\.Chain isn't a job the application knows: add \*queue\.Chain\{\} to laravel\.Options\.Jobs(?<hint> \(it is no job: call its own Dispatch method\))$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, queue.NewBatch(Import{})) // want `\*queue\.PendingBatch isn't a job the application knows: add \*queue\.PendingBatch\{\} to laravel\.Options\.Jobs(?<hint> \(it is no job: call its own Dispatch method\))$`
		return err
	},
	func(ctx context.Context) error {
		// The chain's own Dispatch would leave out the queue.
		_, err := queue.OnQueue("slow").Dispatch(ctx, queue.NewChain(Import{})) // want `\*queue\.Chain isn't a job the application knows: add \*queue\.Chain\{\} to laravel\.Options\.Jobs$`
		return err
	},

	// The queue takes these.
	func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}, queue.NewBatch(Import{}, Index{}), Index{}).Dispatch(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.NewBatch(queue.NewChain(Import{}, Index{}), Index{}).Dispatch(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}).Then(Index{}).Dispatch(ctx)
		return err
	},
	func(ctx context.Context) error {
		attempt := queue.AttemptOf(ctx)
		attempt.PrependToChain(Import{}, Index{})
		attempt.AddToBatch(Import{}, Index{})
		return nil
	},
	func(ctx context.Context) error {
		_, err := queue.NewBatch([]*queue.PendingBatch{}).Dispatch(ctx)
		return err
	},
}

// Merge adds a batch to its own.
type Merge struct{}

// Handle runs the job.
func (Merge) Handle(ctx context.Context) error {
	queue.AttemptOf(ctx).AddToBatch(queue.NewBatch(Index{})) // want `a batch can't hold another batch(?<hint> \(give AddToBatch the jobs of the batch, not the batch\))$`

	return nil
}

// Plans are the schedules, whose task fails when it is due.
var Plans = []func(s *schedule.Schedule){
	func(s *schedule.Schedule) {
		s.Job(queue.NewChain(Import{}, Index{})).EveryMinute() // want `\*queue\.Chain isn't a job the application knows: add \*queue\.Chain\{\} to laravel\.Options\.Jobs(?<hint> \(it is no job: schedule a function with Call, which calls its Dispatch method\))$`
	},
	func(s *schedule.Schedule) {
		s.Job(queue.NewBatch(Import{})).EveryMinute() // want `\*queue\.PendingBatch isn't a job the application knows: add \*queue\.PendingBatch\{\} to laravel\.Options\.Jobs(?<hint> \(it is no job: schedule a function with Call, which calls its Dispatch method\))$`
	},
	func(s *schedule.Schedule) {
		s.Job(Import{}).EveryMinute()
	},
	func(s *schedule.Schedule) {
		s.Call("import", func(ctx context.Context) error {
			_, err := queue.NewChain(Import{}, Index{}).Dispatch(ctx)

			return err
		}).EveryMinute()
	},
}
