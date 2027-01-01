# AI

These mistakes with `go.laravel.com/ai` are checked today: a setting that is never stored or that a later call undoes, a limit that a run or a probability never reaches, an ID that a stream never sends, a tool that a sub-agent can never run, a provider that can't do what it is asked for, and an `enum` or a type that no answer can pass. Each compiles, and then says nothing, fails late, or has every answer of a paid model refused. The linter reports them before the first call.

| Analyzer | Reports |
| --- | --- |
| [`aiagent`](#aiagent) | A [`Provider` and a `Failover`](#a-provider-and-a-failover-in-one-chain) in one chain, a [setting of a stored conversation](#a-setting-of-a-conversation-that-isnt-stored) on a prompt that stores none, a [`StepCountIs` above the limit of steps](#a-stepcountis-that-the-run-never-reaches), a [threshold above 1](#a-threshold-above-1), an [ID that the stream never sends](#an-id-that-the-stream-never-sends), a [sub-agent's tool that needs an approval](#a-tool-of-a-sub-agent-that-needs-an-approval), and a [provider that can't do what it is asked for](#a-provider-that-cant-do-what-it-is-asked-for) |
| [`aischema`](#aischema) | An `enum` on a field that [isn't a string](#an-enum-on-another-type), or whose values have [spaces](#an-enum-with-spaces), and a [type that is read from text](#a-type-that-is-read-from-text) |

Each report is the output of `laravelgolint` on the example. In the examples, `ctx` is a context of the application, `q`, `id`, and `key` are strings, `support` is an `ai.Definition[string]`, `lookup` is a tool, `refundOrder` is the function of one, and `owner` is an `ai.Owner`.

A stream that is answered with a context that the handler cancels is reported by [`backgroundctx`](background-work.md#work-that-uses-a-canceled-context).

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

### aiagent

The framework says nothing about most of these mistakes, or fails with an error that doesn't name the cause, so the reports are in the analyzer's own words, but for those of [a provider](#a-provider-that-cant-do-what-it-is-asked-for).

#### A Provider and a Failover in one chain

`Failover(targets...)` is `Provider(ai.Failover(targets...))`, so each of the two takes the place of the other.

A `Provider` after a `Failover` is asked alone. When you mean that, as with `ai.OpenAI(userKey)`, whose failed requests shouldn't go to your own providers, remove the `Failover`. Otherwise, put the provider first in the list, as the second example does.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _, _ = support.Prompt(q).
-	Provider(ai.Provider("openai")).
-	Failover(ai.Provider("anthropic")).
+	Failover(ai.Provider("openai"), ai.Provider("anthropic")).
 	Run(ctx)
```

</td>
<td>⚠️ <code>"openai" is never asked, since the Failover after this Provider replaces it: put ai.Provider("openai") first in Failover</code></td>
</tr>
<tr>
<td>

```diff
 _, _ = support.Prompt(q).
-	Failover(ai.Provider("anthropic")).
-	Provider(ai.Provider("openai")).
+	Failover(ai.Provider("openai"), ai.Provider("anthropic")).
 	Run(ctx)
```

</td>
<td>⚠️ <code>this Failover is never used, since the Provider after it replaces it: put ai.Provider("openai") first in the list, and remove Provider</code></td>
</tr>
</tbody>
</table>

#### A setting of a conversation that isn't stored

`Meta` and `ConversationTitle` are read only when the conversation is stored, which `ForUser`, `Remember`, `Continue`, `Conversation`, and `Resume` set.

Don't add `Remember` or `ForUser` to a prompt that goes on from an `ai.ApprovalToken`, by `ContinueWith` or `Approvals`. Such a run makes no conversation, so its messages would be stored without the ID of one. The report on it has no fix. To keep the setting, store the conversation from its first prompt, and go on with `Resume`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_, _ = support.Prompt(q).Meta("ticket", id).Run(ctx)
+_, _ = support.Prompt(q).Meta("ticket", id).ForUser(owner).Run(ctx)
```

</td>
<td>⚠️ <code>Meta is never stored, since this prompt stores no conversation: add Remember() or ForUser</code></td>
</tr>
<tr>
<td>

```diff
-_, _ = ai.Prompt(q).ConversationTitle("Refunds").Run(ctx)
+_, _ = ai.Prompt(q).ConversationTitle("Refunds").Remember().Run(ctx)
```

</td>
<td>⚠️ <code>ConversationTitle is never stored, since this prompt stores no conversation: add Remember() or ForUser</code></td>
</tr>
</tbody>
</table>

#### A StepCountIs that the run never reaches

A run takes at most 10 steps, or as many as `MaxSteps` gives. The step after the limit fails with `*ai.TooManyStepsError`, before a `StepCountIs` above it can hold, and the answers that were paid for are lost. It happens only when a question needs that many steps. In the Vercel AI SDK, `stepCountIs(20)` raises the limit, so this is a habit.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _, _ = ai.Prompt(q).
 	Tools(lookup).
+	MaxSteps(20).
 	StopWhen(ai.StepCountIs(20)).
 	Run(ctx)
```

</td>
<td>❌ <code>StepCountIs(20) never stops this run, since the run fails with *ai.TooManyStepsError when it needs step 11: add MaxSteps(20)</code></td>
</tr>
</tbody>
</table>

#### A threshold above 1

A probability, a confidence, and a normalized score are at most 1. A threshold written as a percentage, such as `80`, is never passed: the answer is always false, and no choice is taken. The analyzer reads `Threshold` of a yes/no question and of `ai.ChooseFrom`, `IsTrueAbove`, `IsFalseAbove`, `IsConfident`, `MeetsNormalized`, and the `threshold` of the `ai` tag of a type given to `ai.ClassifyAs`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_, _ = ai.Classify(q).Decide("Is it spam?").Threshold(80).Bool(ctx)
+_, _ = ai.Classify(q).Decide("Is it spam?").Threshold(0.8).Bool(ctx)
```

</td>
<td>⚠️ <code>Bool is always false, since no probability is above 1: write 80 as 0.8</code></td>
</tr>
<tr>
<td>

```diff
 type Triage struct {
-	Spam bool `ask:"Is it spam?" ai:"threshold=80"`
+	Spam bool `ask:"Is it spam?" ai:"threshold=0.8"`
 }

 _, _ = ai.ClassifyAs[Triage](q).Run(ctx)
```

</td>
<td>⚠️ <code>Triage.Spam is always false, since no probability is above its threshold of 80: write 80 as 0.8</code></td>
</tr>
</tbody>
</table>

#### An ID that the stream never sends

`ThreadID` and `RunID` are the IDs of an [AG-UI](https://docs.ag-ui.com) run, and only `AGUI` writes them. A stream that is answered with `Vercel` or `Response` says nothing of them. When the client speaks AG-UI, keep the ID, and end the chain in `AGUI` instead.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = support.Prompt(q).Stream(ctx).
-	ThreadID(id).
 	Vercel()
```

</td>
<td>⚠️ <code>ThreadID is never sent, since only AGUI sends it and this stream ends in Vercel: remove ThreadID</code></td>
</tr>
</tbody>
</table>

#### A tool of a sub-agent that needs an approval

An agent that `ai.AgentTool` is given can't stop and wait for a person. When it calls a tool with `NeedsApproval()`, the tool doesn't run, and the whole call of the sub-agent fails. Only the parent agent is told, so you see no error.

Give the tool to the agent that a person talks to. That agent can wait for the approval. When you also run the sub-agent on its own, make two agents: one with the tool, and one without it for `ai.AgentTool`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 refund := ai.Function("refund", "Refunds an order.", refundOrder).
 	NeedsApproval()
-billing := ai.Agent("billing").Tools(lookup, refund)
+billing := ai.Agent("billing").Tools(lookup)

 _ = ai.Agent("front-desk").Tools(
 	ai.AgentTool("ask_billing", "Investigates refunds.", billing),
+	refund,
 )
```

</td>
<td>⚠️ <code>"ask_billing" can never run its tool "refund", since the tool needs an approval and a sub-agent can't wait for one: move it to the parent agent</code></td>
</tr>
</tbody>
</table>

#### A provider that can't do what it is asked for

Not every provider makes embeddings, images, audio, transcriptions, and classifications. One that doesn't refuses the call before it sends a request. The reports are the framework's errors without their `ai: ` prefix.

| | Embeddings | Images | Audio | Transcription | Classification |
| --- | --- | --- | --- | --- | --- |
| `ai.Anthropic` | | | | | |
| `ai.OpenAI` | Yes | Yes | Yes | Yes | |
| `ai.Gemini` | Yes | Yes | Yes | Yes | Yes |
| `ai.LaravelCloud` | Yes | | | | Yes |
| `ai.XAI` | | Yes | | | |
| `ai.ElevenLabs` | | | Yes | Yes | |
| `ai.TypeSafe` | | | | | Yes |
| `ai.Ollama` | Yes | Yes | Yes | Yes | |

The table says what Laravel sends to each provider, and not which models it has.

A `Failover` doesn't help: the framework looks at each provider of the list before it asks the first, so one that can't do it fails every call. Embeddings take no `Failover` at all, since the vectors of two providers can't be compared.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _, _ = ai.Embed(q).
-	Provider(ai.Anthropic(key)).
+	Provider(ai.OpenAI(key)).
 	Run(ctx)
```

</td>
<td>❌ <code>provider &quot;anthropic&quot; does not support embeddings</code></td>
</tr>
<tr>
<td>

```diff
 _, _ = ai.Image(q).
-	Failover(ai.OpenAI(key), ai.Anthropic(key)).
+	Failover(ai.OpenAI(key)).
 	Run(ctx)
```

</td>
<td>❌ <code>provider &quot;anthropic&quot; does not support image generation (remove it: every provider in a Failover must support it)</code></td>
</tr>
<tr>
<td>

```diff
 _, _ = ai.Embed(q).
-	Provider(ai.Failover(ai.OpenAI(key), ai.Gemini(key))).
+	Provider(ai.OpenAI(key)).
 	Run(ctx)
```

</td>
<td>❌ <code>embeddings does not support failover chains; select a single provider</code></td>
</tr>
</tbody>
</table>

### aischema

The values of an `enum` are strings, and `ai` compares them with the answer as it is decoded from JSON. A number, a bool, or a list never equals a string, so the run ends in `*ai.InvalidOutputError`, after a paid try at a repair, and a tool answers each such call with an error. The analyzer reads the output type of `ai.AgentOf`, `ai.Structured`, `ai.WithOutput`, `ai.Output`, and `Output`, and the input type of `ai.Function`.

#### An enum on another type

In a `Schema` method of your own, write the values of the `enum` as `ai` decodes them from JSON: a plain `string`, a `float64`, or a `bool`. `[]any{1, 2}` holds values of the type `int`, which no answer equals, so write `[]any{1.0, 2.0}`. A constant of a named string type is refused too, so convert it with `string(...)`. A field that should hold one of a few numbers can be a `string` too, which you parse.

The report has no fix for a type that a method reads, since its `enum` isn't the only mistake: a field that an answer must set is reported [for its type](#a-type-that-is-read-from-text) instead. Nor has it one when two fields have the same JSON name. No value of a map is checked, so an `enum` in one refuses nothing, and isn't reported.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Invoice struct {
-	Priority int `json:"priority" ai:"enum=1|2|3"`
+	Priority int `json:"priority" ai:"min=1,max=3"`
 }

 _ = ai.AgentOf[Invoice]("invoices")
```

</td>
<td>❌ <code>every answer that sets Invoice.Priority is refused, since an enum allows only strings and Priority is an int: replace the enum with min and max</code></td>
</tr>
<tr>
<td>

```diff
+type Label string
+
+func (Label) Schema() ai.Schema {
+	return ai.Schema{
+		Raw: map[string]any{
+			"type": "string", "enum": []any{"billing", "shipping"},
+		},
+	}
+}
+
 type Ticket struct {
-	Labels []string `json:"labels" ai:"enum=billing|shipping"`
+	Labels []Label `json:"labels"`
 }

 _ = ai.AgentOf[Ticket]("triage")
```

</td>
<td>❌ <code>every answer that sets Ticket.Labels is refused, since an enum allows only strings and Labels is a []string: give the item a type of its own, with the enum in its Schema method</code></td>
</tr>
<tr>
<td>

```diff
 type Refund struct {
-	Approved bool `json:"approved" ai:"enum=true"`
+	Approved bool `json:"approved"`
 }

 _ = ai.AgentOf[Refund]("refunds")
```

</td>
<td>❌ <code>every answer that sets Refund.Approved is refused, since an enum allows only strings and Approved is a bool: remove the enum</code></td>
</tr>
</tbody>
</table>

#### An enum with spaces

`ai` splits an `enum` at `|` without trimming the values, so `open | closed` allows `"open "` and `" closed"`. An answer of `open` is refused, and one that follows the schema keeps the space.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type State struct {
-	Status string `json:"status" ai:"enum=open | closed"`
+	Status string `json:"status" ai:"enum=open|closed"`
 }

 _ = ai.AgentOf[State]("states")
```

</td>
<td>⚠️ <code>State.Status can only be "open " or " closed", with the spaces, since ai keeps them in an enum: remove the spaces around each |</code></td>
</tr>
</tbody>
</table>

#### A type that is read from text

`ai` makes the schema of a type from its kind, and knows `time.Time` alone. So it asks for an object for a `numeric.Decimal` or a `date.Date`, and for a list for a `uuid.UUID`. Each of them is read from a string: a string is refused, and what the schema asks for fails to decode. The run ends in `*ai.InvalidOutputError`, after a paid try at a repair, and a tool answers each such call with an error.

The same goes for a struct, a list, a number, or a bool of your own with an `UnmarshalText` method and no `UnmarshalJSON`. Use a string and parse it, or give your type a `Schema` method.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Bill struct {
-	Total numeric.Decimal `json:"total"`
+	Total string `json:"total"`
 }

 _ = ai.AgentOf[Bill]("bills")
```

</td>
<td>❌ <code>every answer that sets Bill.Total is refused, since ai asks the model for an object, which numeric.Decimal can't read: make Total a string, and parse it</code></td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `aiagent`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
agent := support.Provider(ai.Provider("openai"))
_, _ = agent.Prompt(q).Failover(ai.Provider("anthropic")).Run(ctx)
```

</td>
<td>A prompt may replace its agent's provider on purpose. The two calls are only read together when one chain holds them, on one type.</td>
</tr>
<tr>
<td>

```go
_, _ = ai.Prompt(q).
	Provider(ai.Provider(q)).
	Failover(ai.Provider("anthropic")).
	Run(ctx)
```

</td>
<td>The first provider isn't written out, so the list may have it.</td>
</tr>
<tr>
<td>

```go
pending := ai.Prompt(q)
_, _ = pending.Meta("ticket", id).Run(ctx)
```

</td>
<td>The chain starts at a variable, which may store its conversation already.</td>
</tr>
</tbody>
</table>

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
agent := support.MaxSteps(5)
_, _ = agent.Prompt(q).StopWhen(ai.StepCountIs(20)).Run(ctx)
```

</td>
<td>The chain starts at a variable, whose limit and conditions aren't all written here. The same goes for an <code>ai.Definition</code> that doesn't go on to <code>Run</code> or <code>Stream</code>, since a prompt may raise the limit.</td>
</tr>
<tr>
<td>

```go
_, _ = ai.Prompt(q).
	StopWhen(ai.StepCountIs(20), ai.HasToolCall("refund")).
	Run(ctx)
```

</td>
<td>Another condition may stop the run first.</td>
</tr>
<tr>
<td>

```go
_, _ = ai.Classify(q).Decide("Is it spam?").Threshold(1).Bool(ctx)
```

</td>
<td>An answer can reach 1.</td>
</tr>
</tbody>
</table>

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
stream := support.Prompt(q).Stream(ctx).ThreadID(id)
_ = stream.Vercel()
```

</td>
<td>The stream is in a variable, and other code may answer with its <code>AGUI</code>.</td>
</tr>
<tr>
<td>

```go
_, _ = ai.Embed(q).Provider(ai.Provider("anthropic")).Run(ctx)
```

</td>
<td>The application may register another provider under that name. The same goes for <code>ai.Driver</code>, <code>ai.Custom</code>, <code>ai.CustomService</code>, and <code>ai.OpenAICompatible</code>.</td>
</tr>
<tr>
<td>

```go
provider := ai.Anthropic(key)
_, _ = ai.Embed(q).Provider(provider).Run(ctx)
```

</td>
<td>The provider is in a variable, which may hold another one.</td>
</tr>
</tbody>
</table>

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
refund := ai.Function("refund", "Refunds an order.", refundOrder).
	NeedsApprovalWhen(isLarge)
billing := ai.Agent("billing").Tools(refund)
_ = ai.AgentTool("ask_billing", "", billing)
```

</td>
<td>Some calls may need no approval, and those run.</td>
</tr>
<tr>
<td>

```go
refund := ai.Function("refund", "Refunds an order.", refundOrder).
	NeedsApproval()
billing := ai.Agent("billing").Tools(refund).PrepareStep(prepare)
_ = ai.AgentTool("ask_billing", "", billing)
```

</td>
<td>The function may replace the tools of a step. The same goes for <code>OnStepStart</code> and <code>Use</code>.</td>
</tr>
<tr>
<td>

```go
refund := ai.Function("refund", "Refunds an order.", refundOrder).
	NeedsApproval()
billing := ai.Agent("billing").Tools(refund).Tools(lookup)
_ = ai.AgentTool("ask_billing", "", billing)
```

</td>
<td>The code doesn't show the name of <code>lookup</code>. A later <code>Tools</code> replaces a tool of the same name.</td>
</tr>
<tr>
<td>

```go
refund := ai.Function("refund", "Refunds an order.", refundOrder).
	NeedsApproval()
_ = ai.AgentTool("ask_billing", "", support.Tools(refund))
```

</td>
<td>The code doesn't show how <code>support</code> is made, and it may have a <code>PrepareStep</code>. An agent or a tool is read from a call of <code>ai</code>, or from a variable of the same package that is set once. An assignment in another package isn't seen. One from a parameter, a function, a field, or another package isn't read.</td>
</tr>
</tbody>
</table>

### Silent cases of `aischema`

A type that gives its own `Schema` isn't read, nor is a type that makes the framework panic when it makes the agent or the tool, whose words are clear.

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Choice struct {
	Name string  `json:"name" ai:"enum=a|b"`
	Raw  []byte  `json:"raw" ai:"enum=YQ=="`
	Any  any     `json:"any" ai:"enum=a"`
}

_ = ai.AgentOf[Choice]("choices")
```

</td>
<td>A string, a <code>[]byte</code>, an interface, or a <code>time.Time</code> can hold one of the values.</td>
</tr>
<tr>
<td>

```go
type Rated struct {
	Level int `json:"level" ai:"enum=1|2"`
}

type Review struct {
	Rated
	Level string `json:"level" ai:"enum=low|high"`
}

_ = ai.AgentOf[Review]("reviews")
```

</td>
<td>The last field with a JSON name takes the place of the ones before it, and its <code>enum</code> is right.</td>
</tr>
<tr>
<td>

```go
type Number struct {
	Level int `json:"level" ai:"enum=1"`
}

_ = ai.AgentOf[Number]("numbers").Schema(ai.Schema{})
```

</td>
<td>The agent gets another schema. In a package that calls <code>Schema</code>, the analyzer reads no agent and no prompt, and in one that calls <code>WithSchema</code>, no tool.</td>
</tr>
<tr>
<td>

```go
type Score struct {
	Score int `json:"score" ai:"enum=1|2"`
}

var Scoring = ai.AgentOf[Score]("scores")
```

</td>
<td>Another package may give the agent another schema. The same goes for an agent or a prompt that an exported function returns, and for an agent, a prompt, or a tool that a function of another package is given. An <code>ai.Tool</code> or a <code>[]ai.Tool</code> that an exported name gives is reported, though another package can still edit its schema after a type assertion, or through <code>Spec</code>. The analyzer reports no tool whose <code>Spec</code> the package calls.</td>
</tr>
<tr>
<td>

```go
type Level struct {
	Level int `json:"level" ai:"enum=1"`
}

_, _ = ai.SchemaOf[Level]()
```

</td>
<td><code>SchemaOf</code> only makes the schema, which the caller may change before a model gets it.</td>
</tr>
<tr>
<td>

```go
type Draft struct {
	Total *numeric.Decimal `json:"total"`
	Tax   numeric.Decimal  `json:"tax,omitzero"`
}

_ = ai.AgentOf[Draft]("drafts")
```

</td>
<td>An answer may leave out a field that is optional: a pointer, one with <code>omitempty</code> or <code>omitzero</code>, or one tagged <code>ai:"optional"</code>.</td>
</tr>
<tr>
<td>

```go
type Ledger struct {
	Totals map[string]numeric.Decimal `json:"totals"`
}

_ = ai.AgentOf[Ledger]("ledgers")
```

</td>
<td>No value of a map is checked, so a string passes, and decodes.</td>
</tr>
</tbody>
</table>
