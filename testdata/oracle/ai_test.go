package oracle_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/aitest"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/ai/leaving"
	"example.com/app/ai/leaving/replacing"
	"example.com/app/ai/settings"
	"example.com/app/ai/subagent"
	"example.com/app/ai/typed"
	"example.com/app/app/streamed"
)

// The agents aren't an area of the oracle: aiagent and aischema report in words of
// ours, since the framework says nothing, or names a value and not the tag. Each test
// shows what the framework does, with a fake model.

// eachAgent runs a case on an application of its own, under a test client, which
// aitest installs its fakes through.
func eachAgent(t *testing.T, name string, origin any, run func(t *testing.T, client *laraveltest.Client, reported bool)) {
	t.Helper()
	file, line := placeOf(origin)
	t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
		client := laraveltest.New(t, agentOptions())
		run(t, client, len(wantsAt(t, file, line)) > 0)
	})
}

func agentOptions() laravel.Options {
	return laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)}
}

// TestATimeoutNeverReachesTheProvider runs each case, whose Timeout is never a part of
// what the provider is asked.
func TestATimeoutNeverReachesTheProvider(t *testing.T) {
	for _, c := range settings.Timeouts {
		eachAgent(t, "Timeouts", c, func(t *testing.T, client *laraveltest.Client, reported bool) {
			fake := aitest.New(client)
			if err := c(client.Context()); err != nil {
				t.Fatal(err)
			}
			requests := fake.Requests()
			if len(requests) == 0 {
				t.Fatal("nothing was asked")
			}
			for _, r := range requests {
				if (r.Request.Timeout == 0) != reported {
					t.Errorf("the provider is given the timeout %v, and an analyzer says that it is never read: %t", r.Request.Timeout, reported)
				}
			}
		})
	}
}

// TestALaterCallTakesTheProvidersPlace runs each chain while every provider is
// overloaded, so that each one that the chain still has is asked. A chain with a want
// must leave one that it writes unasked, and any other must ask them all.
func TestALaterCallTakesTheProvidersPlace(t *testing.T) {
	for _, c := range slices.Concat(settings.Replaced, settings.Kept) {
		eachAgent(t, "Providers", c.Run, func(t *testing.T, client *laraveltest.Client, reported bool) {
			overloaded := &ai.OverloadedError{Provider: "fake", Status: 529, Message: "overloaded"}
			var asked []string
			aitest.New(client).RespondFunc(func(r aitest.RecordedRequest) (aitest.Reply, error) {
				asked = append(asked, r.Provider)

				return aitest.Fail(overloaded), nil
			})
			aitest.FakeImages(client).RespondErr(overloaded)
			classified := aitest.FakeClassification(client).RespondFunc(func(aitest.RecordedClassification) (any, error) { return nil, overloaded })
			if err := c.Run(client.Context()); err == nil {
				t.Fatal("the run passes, though each provider is overloaded")
			}
			for _, r := range classified.Recorded() {
				asked = append(asked, r.Provider)
			}
			all := !slices.ContainsFunc(c.Written, func(name string) bool { return !slices.Contains(asked, name) })
			if all == reported {
				t.Errorf("the chain writes %v and asks %v, and an analyzer says that it leaves one out: %t", c.Written, asked, reported)
			}
		})
	}
}

// TestASettingOfAConversationThatIsntStoredIsLost runs each case on an application
// with the tables of conversations.
func TestASettingOfAConversationThatIsntStoredIsLost(t *testing.T) {
	for _, c := range slices.Concat(settings.Lost, settings.Stored) {
		eachAgent(t, "Stored", c, func(t *testing.T, client *laraveltest.Client, reported bool) {
			aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return aitest.Text("{}"), nil })
			ctx := client.Context()
			if err := ai.CreateTables(ctx); err != nil {
				t.Fatal(err)
			}
			if err := c(ctx); err != nil {
				t.Fatal(err)
			}
			var kept []string
			titles, err := db.Table("agent_conversations").Get[struct{ Title string }](ctx)
			if err != nil {
				t.Fatal(err)
			}
			metas, err := db.Table("agent_conversation_messages").Get[struct{ Meta *string }](ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range titles {
				kept = append(kept, row.Title)
			}
			for _, row := range metas {
				if row.Meta != nil {
					kept = append(kept, *row.Meta)
				}
			}
			stored := strings.Contains(fmt.Sprint(kept), "T-1") || strings.Contains(fmt.Sprint(kept), "Refunds")
			if stored == reported {
				t.Errorf("the setting is stored: %t, and an analyzer says that it never is: %t", stored, reported)
			}
		})
	}
}

// TestAResumedRunHasNoConversation pauses a run, and resumes it with each case. A case
// with a report stores nothing, and one with Remember stores messages without a
// conversation, so that Remember is no fix.
func TestAResumedRunHasNoConversation(t *testing.T) {
	for i, c := range slices.Concat(settings.Resumed, settings.Misplaced) {
		eachAgent(t, "Resumed", c, func(t *testing.T, client *laraveltest.Client, reported bool) {
			aitest.New(client).For("asking", aitest.Call("refund", map[string]any{}), aitest.Text("done"))
			ctx := client.Context()
			if err := ai.CreateTables(ctx); err != nil {
				t.Fatal(err)
			}
			paused, err := settings.Asking.Prompt("go").Run(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := c(ctx, paused.ApprovalToken, ai.Approve(paused.PendingApprovals[0].CallID)); err != nil {
				t.Fatal(err)
			}
			conversations, err := db.Table("agent_conversations").Get[struct{ Title string }](ctx)
			if err != nil {
				t.Fatal(err)
			}
			messages, err := db.Table("agent_conversation_messages").Get[struct{ ConversationID string }](ctx)
			if err != nil {
				t.Fatal(err)
			}
			if reported != (i < len(settings.Resumed)) || len(conversations) != 0 || (len(messages) == 0) != reported {
				t.Errorf("the run stores %d conversations and %d messages, and an analyzer says that it stores nothing: %t", len(conversations), len(messages), reported)
			}
			for _, m := range messages {
				if m.ConversationID != "" {
					t.Errorf("a message has the conversation %q", m.ConversationID)
				}
			}
		})
	}
}

// TestASubAgentThatPausesAnswersNothing gives each sub-agent to a parent, and has both
// models call their tools. The test changes the exported variables, as another package may.
func TestASubAgentThatPausesAnswersNothing(t *testing.T) {
	approved, billing := subagent.Approved, subagent.Billing
	subagent.Approved, subagent.Billing = subagent.Refund, ai.Agent("billing").Tools(subagent.Refund)
	defer func() { subagent.Approved, subagent.Billing = approved, billing }()
	for _, c := range slices.Concat(subagent.Pausing, subagent.Running) {
		eachAgent(t, "SubAgents", c, func(t *testing.T, client *laraveltest.Client, reported bool) {
			refunded := false
			subagent.Refunded = func() { refunded = true }
			defer func() { subagent.Refunded = func() {} }()
			aitest.New(client).
				For("parent", aitest.Call("billing", map[string]any{"prompt": "refund it"}), aitest.Text("done")).
				For("billing", aitest.Call("refund", map[string]any{}), aitest.Text(`{"Refunded":true}`))
			res, err := ai.Agent("parent").Tools(c()).Prompt("go").Run(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(res.ToolResults) != 1 {
				t.Fatalf("the parent has %d results", len(res.ToolResults))
			}
			got := res.ToolResults[0]
			empty := slices.Contains([]string{`""`, `{}`, `{"Refunded":false}`}, string(got.Output))
			if got.IsError || empty != reported || refunded == reported {
				t.Errorf("the parent reads %s, the refund runs: %t, and an analyzer says that it never does: %t", got.Output, refunded, reported)
			}
		})
	}
}

// TestTheAgentOfTheHandlerAsksForTheApproval runs the agent that the reports ask for.
func TestTheAgentOfTheHandlerAsksForTheApproval(t *testing.T) {
	client := laraveltest.New(t, agentOptions())
	refunded := false
	subagent.Refunded = func() { refunded = true }
	defer func() { subagent.Refunded = func() {} }()
	aitest.New(client).For("parent", aitest.Call("refund", map[string]any{}), aitest.Text("done"))
	res, err := subagent.Asking.Prompt("go").Run(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !res.AwaitingApproval() || res.ApprovalToken.IsZero() || refunded {
		t.Errorf("the run asks for approval: %t, and the refund runs: %t", res.AwaitingApproval(), refunded)
	}
}

// TestAnEnumThatNoAnswerPasses answers each case with the answers that set its field.
// The framework must refuse each one of a case with a want, and pass the others.
func TestAnEnumThatNoAnswerPasses(t *testing.T) {
	for _, c := range slices.Concat(typed.Refused, typed.Instantiated, typed.Passing, leaving.Kept, replacing.Replaced) {
		eachAgent(t, "Outputs", c.Run, func(t *testing.T, client *laraveltest.Client, reported bool) {
			var answer string
			aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return aitest.Text(answer), nil })
			for i, a := range c.Answers {
				answer = a
				err := c.Run(client.Context())
				var invalid *ai.InvalidOutputError
				if errors.As(err, &invalid) != reported || err != nil && !reported {
					t.Errorf("the answer %s gives %v, and an analyzer says that it is refused: %t", a, err, reported)
				}
				if reported && i == 0 && !strings.Contains(err.Error(), "allowed enum values") {
					t.Errorf("the answer %s gives %v, not the error of an enum", a, err)
				}
			}
		})
	}
}

// TestAnEnumOfAToolThatNoArgumentsPass has a model call each tool.
func TestAnEnumOfAToolThatNoArgumentsPass(t *testing.T) {
	for _, c := range slices.Concat(typed.Tools, leaving.Edited) {
		eachAgent(t, "Tools", c.Give, func(t *testing.T, client *laraveltest.Client, reported bool) {
			fake := aitest.New(client)
			for _, a := range c.Answers {
				fake.For("parent", aitest.Call("order", jsontext.Value(a)), aitest.Text("done"))
				res, err := c.Give(ai.Agent("parent")).Prompt("go").Run(client.Context())
				if err != nil {
					t.Fatal(err)
				}
				if len(res.ToolResults) != 1 || res.ToolResults[0].IsError != reported {
					t.Errorf("the arguments %s give %v, and an analyzer says that they are refused: %t", a, res.ToolResults, reported)
				}
			}
		})
	}
}

// TestAToolThatAnExportedNameGivesRefusesItsArguments has a model call each tool that
// another package gets from package leaving.
func TestAToolThatAnExportedNameGivesRefusesItsArguments(t *testing.T) {
	call := func(t *testing.T, tool ai.Tool, reported bool) {
		client := laraveltest.New(t, agentOptions())
		aitest.New(client).For("parent", aitest.Call("order", map[string]any{"level": 1}), aitest.Text("done"))
		res, err := ai.Agent("parent").Tools(tool).Prompt("go").Run(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(res.ToolResults) != 1 || res.ToolResults[0].IsError != reported {
			t.Errorf("the call gives %v, and an analyzer says that it is refused: %t", res.ToolResults, reported)
		}
	}
	for _, c := range []struct {
		origin any
		tool   ai.Tool
	}{
		{leaving.Lookup, leaving.Lookup()},
		{leaving.Tools, leaving.Tools()[0]},
		{leaving.Toolbox.Order, leaving.Toolbox{}.Order()},
	} {
		file, line := placeOf(c.origin)
		t.Run(fmt.Sprintf("Exported:%d", line), func(t *testing.T) {
			call(t, c.tool, len(wantsAt(t, file, line)) > 0)
		})
	}
	// A variable is no function, so its want is found by its line.
	file, _ := placeOf(leaving.Lookup)
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	before, _, found := strings.Cut(string(src), "\nvar Shelf ")
	if !found {
		t.Fatal("no variable Shelf")
	}
	line := strings.Count(before, "\n") + 2
	t.Run(fmt.Sprintf("Exported:%d", line), func(t *testing.T) {
		call(t, leaving.Shelf, len(wantsAt(t, file, line)) > 0)
	})
}

// TestAToolOfAnotherPackageTakesAnotherSchema has a model call a tool whose enum no
// arguments pass, and whose schema another package replaces.
func TestAToolOfAnotherPackageTakesAnotherSchema(t *testing.T) {
	client := laraveltest.New(t, agentOptions())
	aitest.New(client).For("parent", aitest.Call("order", map[string]any{"level": 1}), aitest.Text("done"))
	res, err := replacing.Tool(ai.Agent("parent")).Prompt("go").Run(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ToolResults) != 1 || res.ToolResults[0].IsError {
		t.Errorf("the call gives %v", res.ToolResults)
	}
}

// TestAStreamWithACanceledContextSendsNoAnswer serves each handler, and reads what the
// visitor gets.
func TestAStreamWithACanceledContextSendsNoAnswer(t *testing.T) {
	var handler web.Handler
	options := agentOptions()
	options.Routes = laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
		route.Post("/", func(r *web.Request) *web.Response { return handler(r) })
	}}
	client := laraveltest.New(t, options)
	aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return aitest.Text("hello"), nil })

	streamed.Body = func(_ *web.Request, res *web.Response) *web.Response {
		options := agentOptions()
		options.Routes = laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Post("/", func(*web.Request) *web.Response { return res })
		}}

		return web.Text(laraveltest.New(t, options).Post("/", nil).Body)
	}
	defer func() { streamed.Body = nil }()

	check := func(origin any, run web.Handler) {
		file, line := placeOf(origin)
		t.Run(fmt.Sprintf("Streams:%d", line), func(t *testing.T) {
			handler = run
			res := client.Post("/", nil)
			failed := res.Status == 200 && !strings.Contains(res.Body, "hello")
			if reported := len(wantsAt(t, file, line)) > 0; failed != reported {
				t.Errorf("the visitor gets %d %s, and an analyzer says that the stream fails: %t", res.Status, res.Body, reported)
			}
		})
	}
	for _, c := range slices.Concat(streamed.Canceled, streamed.Live) {
		check(c, c)
	}
	check(streamed.Lent, func(r *web.Request) *web.Response {
		res, err := db.TransactionValue(r, streamed.Lent)
		if err != nil {
			return web.Fail(err)
		}

		return res
	})
	check(streamed.Answer, func(r *web.Request) *web.Response { return streamed.Answer(context.WithoutCancel(r)) })
}

// TestAStreamWithAnEndedTransactionCantQuery shows why a stream is never told to use the
// context of a transaction: its tools run after the commit.
func TestAStreamWithAnEndedTransactionCantQuery(t *testing.T) {
	options := agentOptions()
	options.Routes = laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) { route.Post("/", streamed.Ended) }}
	client := laraveltest.New(t, options)
	aitest.New(client).For("support", aitest.Call("order", map[string]any{}), aitest.Text("done"))
	var failed error
	streamed.Ordered = func(err error) { failed = err }
	defer func() { streamed.Ordered = func(error) {} }()
	client.Post("/", nil)
	if failed == nil || !strings.Contains(failed.Error(), "a transaction that has ended") {
		t.Errorf("the tool's query gives %v", failed)
	}
}

// TestATypeReadFromTextIsNeverSet answers each case with what the schema asks for and
// with a string. The framework must refuse both for a case with a want, and pass the
// answers of the others.
func TestATypeReadFromTextIsNeverSet(t *testing.T) {
	for _, c := range slices.Concat(typed.Read, typed.Readable) {
		eachAgent(t, "Outputs", c.Run, func(t *testing.T, client *laraveltest.Client, reported bool) {
			var answer string
			aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return aitest.Text(answer), nil })
			for _, a := range c.Answers {
				answer = a
				err := c.Run(client.Context())
				var invalid *ai.InvalidOutputError
				if errors.As(err, &invalid) != reported || err != nil && !reported {
					t.Errorf("the answer %s gives %v, and an analyzer says that it is refused: %t", a, err, reported)
				}
			}
		})
	}
	for _, c := range typed.ReadTools {
		eachAgent(t, "Tools", c.Give, func(t *testing.T, client *laraveltest.Client, reported bool) {
			fake := aitest.New(client)
			for _, a := range c.Answers {
				fake.For("parent", aitest.Call("order", jsontext.Value(a)), aitest.Text("done"))
				res, err := c.Give(ai.Agent("parent")).Prompt("go").Run(client.Context())
				if err != nil {
					t.Fatal(err)
				}
				if len(res.ToolResults) != 1 || res.ToolResults[0].IsError != reported {
					t.Errorf("the arguments %s give %v, and an analyzer says that they are refused: %t", a, res.ToolResults, reported)
				}
			}
		})
	}
}
