package oracle_test

import (
	"slices"
	"testing"

	"go.laravel.com/ai"
	"go.laravel.com/aitest"
	"go.laravel.com/laraveltest"

	"example.com/app/ai/delegated"
)

// TestASubAgentCantRunAToolThatNeedsAnApproval has a parent agent ask each sub-agent, which
// then calls refund. In a case with a want, refund must not run, the parent's call must
// fail, and its run must still end without an error. In any other, refund must run.
func TestASubAgentCantRunAToolThatNeedsAnApproval(t *testing.T) {
	for _, c := range slices.Concat(delegated.Refused, delegated.Running) {
		file, line := placeOf(c)
		eachAgent(t, "Delegated", c, func(t *testing.T, client *laraveltest.Client, _ bool) {
			reported := len(wantsWithin(t, file, line)) > 0
			aitest.New(client).
				For("desk", aitest.Call("ask_billing", map[string]any{"prompt": "refund it"}), aitest.Text("done")).
				For("billing", aitest.Call("refund", map[string]any{"prompt": "order 1"}), aitest.Text("{}"))
			delegated.Refunded = 0
			res, err := ai.Agent("desk").Tools(c()).Prompt("go").Run(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(res.ToolResults) != 1 || res.ToolResults[0].IsError != reported || (delegated.Refunded == 0) != reported {
				t.Errorf("refund runs %d times, the parent gets %v, and an analyzer says that refund can't run: %t", delegated.Refunded, res.ToolResults, reported)
			}
		})
	}
}
