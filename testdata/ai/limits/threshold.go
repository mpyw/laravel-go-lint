package limits

import (
	"context"

	"go.laravel.com/ai"
)

const percent = 80

// Triage asks of an email.
type Triage struct {
	Spam    bool             `ask:"Is it spam?" ai:"threshold=80"`
	Urgent  bool             `ask:"Is it urgent?" ai:"threshold=0.9, threshold=1"`
	Refund  bool             `ask:"Is it a refund?" ai:"threshold=1.5"`
	Answer  ai.BooleanAnswer `ask:"Is it polite?" ai:"threshold=80"`
	Skipped bool             `ai:"threshold=80"`
	Hidden  bool             `ask:"Is it hidden?" json:"-" ai:"threshold=80"`
	Bad     string           `ask:"Which?" ai:"options=a|b,threshold=80"`
	hidden  bool             `ask:"Is it hidden?" ai:"threshold=80"`
}

// Never are thresholds that no answer passes.
var Never = []func(context.Context) (bool, error){
	func(ctx context.Context) (bool, error) {
		return ai.Classify("Buy now").Decide("Is it spam?").Threshold(percent).Bool(ctx) // want "Bool is always false, since a probability is at most 1: write it as a part of 1, such as 0\\.8 for 80 percent"
	},
	func(ctx context.Context) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		return ai.NewBooleanAnswer(0.99).IsTrueAbove(80), nil // want "IsTrueAbove is always false, since a probability is at most 1: write it as a part of 1, such as 0\\.8 for 80 percent"
	},
	func(ctx context.Context) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		return ai.NewBooleanAnswer(0).IsFalseAbove(1.5), nil // want "IsFalseAbove is always false, since a probability is at most 1: write it as a part of 1, such as 0\\.8 for 80 percent"
	},
	func(ctx context.Context) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		return ai.NewBooleanAnswer(1).IsConfident(90), nil // want "IsConfident is always false, since a probability is at most 1: write it as a part of 1, such as 0\\.8 for 80 percent"
	},
	func(ctx context.Context) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		return ai.ChoiceAnswer{Probability: 1}.IsConfident(2), nil // want "IsConfident is always false, since a probability is at most 1: write it as a part of 1, such as 0\\.8 for 80 percent"
	},
	func(ctx context.Context) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		return ai.ScoreAnswer{Score: 4, Legend: []string{"a", "b"}}.MeetsNormalized(3), nil // want "MeetsNormalized is always false, since a probability is at most 1: write it as a part of 1, such as 0\\.8 for 80 percent"
	},
	func(ctx context.Context) (bool, error) {
		_, ok, err := ai.ChooseFrom([]string{"a", "b"}, "Which?", "text", itself).Threshold(80).Run(ctx) // want "no choice is ever taken, since a probability is at most 1: write it as a part of 1, such as 0\\.8 for 80 percent"

		return ok, err
	},
}

// Typed is classified with a type whose tags have thresholds above 1.
func Typed(ctx context.Context) (*ai.ClassificationResponse[Triage], error) {
	return ai.ClassifyAs[Triage]("Buy now").Run(ctx) // want "Triage\\.Spam is always false, since its threshold of 80 is above 1" "Triage\\.Refund is always false, since its threshold of 1\\.5 is above 1"
}

// Possible are thresholds that an answer may pass.
func Possible(ctx context.Context, t float64, a ai.BooleanAnswer) {
	_, _ = ai.Classify("x").Decide("?").Threshold(1).Bool(ctx)
	_, _ = ai.Classify("x").Decide("?").Threshold(t).Bool(ctx)
	_ = a.IsTrueAbove(0.85) || a.IsFalseAbove(1) || a.IsConfident(t)
	_ = ai.BooleanAnswer.IsTrueAbove(a, 80)
}

// Generic classifies with a type that its caller chooses.
func Generic[T any](ctx context.Context) {
	_, _ = ai.ClassifyAs[T]("x").Run(ctx)
}

// Text classifies with a type that is no struct.
func Text(ctx context.Context) {
	_, _ = ai.ClassifyAs[string]("x").Run(ctx)
}

func itself(s string) string { return s }

// Any classifies into a type that its caller chooses, or into one without fields.
func Any[T any]() {
	_ = ai.ClassifyAs[T]("go")
	_ = ai.ClassifyAs[int]("go")
}
