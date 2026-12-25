package oracle_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"slices"
	"testing"

	"go.laravel.com/ai"
	"go.laravel.com/aitest"
	"go.laravel.com/laraveltest"

	"example.com/app/ai/limits"
)

// TestARunFailsBeforeItsStepCountHolds has the model call a tool at every step, so that
// only the condition or the limit ends a run.
func TestARunFailsBeforeItsStepCountHolds(t *testing.T) {
	for _, c := range slices.Concat(limits.Late, limits.Reached) {
		eachAgent(t, "Steps", c, func(t *testing.T, client *laraveltest.Client, reported bool) {
			limits.Lookup = ai.Dynamic("lookup", "Looks an order up.", ai.Schema{}, lookedUp)
			aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) {
				return aitest.Call("lookup", map[string]any{}), nil
			})
			err := c(client.Context())
			var many *ai.TooManyStepsError
			if errors.As(err, &many) != reported || !reported && err != nil {
				t.Errorf("the run ends with %v, and an analyzer says that it fails for its steps: %t", err, reported)
			}
		})
	}
}

// TestAThresholdAboveOneIsNeverPassed has the model be as sure as it can be.
func TestAThresholdAboveOneIsNeverPassed(t *testing.T) {
	sure := func(t *testing.T, client *laraveltest.Client) {
		aitest.FakeClassification(client).RespondFunc(func(r aitest.RecordedClassification) (any, error) {
			if r.Questions[0].Kind == ai.QuestionChoice {
				return aitest.ClassificationReply{}.Choice("choice", r.Questions[0].Options[0].Key, 1), nil
			}

			reply := aitest.ClassificationReply{}
			if len(r.Questions) == 1 {
				return 1.0, nil
			}
			for _, q := range r.Questions {
				if q.Kind == ai.QuestionBoolean {
					reply = reply.Boolean(q.Key, 1)
				} else {
					reply = reply.Choice(q.Key, q.Options[0].Key, 1)
				}
			}

			return reply, nil
		})
	}
	for _, c := range limits.Never {
		eachAgent(t, "Thresholds", c, func(t *testing.T, client *laraveltest.Client, reported bool) {
			sure(t, client)
			passed, err := c(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if passed == reported {
				t.Errorf("an answer passes: %t, and an analyzer says that none does: %t", passed, reported)
			}
		})
	}
	eachAgent(t, "Typed", limits.Typed, func(t *testing.T, client *laraveltest.Client, _ bool) {
		sure(t, client)
		res, err := limits.Typed(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := res.Result; got.Spam || got.Refund || !got.Urgent {
			t.Errorf("a sure model gives %+v", got)
		}
	})
}

func lookedUp(context.Context, jsontext.Value) (any, error) { return "shipped", nil }
