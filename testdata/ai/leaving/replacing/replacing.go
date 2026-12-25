// Package replacing gives the agents and the tools of package leaving another schema, so
// that an answer passes. The analyzer aischema reads it, and has nothing to report.
package replacing

import (
	"context"

	"go.laravel.com/ai"

	"example.com/app/ai/leaving"
	"example.com/app/ai/leaving/loosen"
	"example.com/app/ai/typed"
)

func with(get func() ai.Definition[leaving.Leveled]) typed.Case {
	return typed.Case{Answers: []string{`{"level":1}`}, Run: func(ctx context.Context) error {
		_, err := get().Schema(loosen.Schema()).Prompt("q").Run(ctx)

		return err
	}}
}

// Replaced each run an agent of package leaving with another schema.
var Replaced = []typed.Case{
	with(func() ai.Definition[leaving.Leveled] { return leaving.Base }),
	with(func() ai.Definition[leaving.Leveled] { return leaving.List[0] }),
	with(func() ai.Definition[leaving.Leveled] { return leaving.Set }),
	with(leaving.Make),
	with(leaving.Made),
	with(leaving.Passed),
	with(leaving.Named),
	with(leaving.Local),
	with(func() ai.Definition[leaving.Leveled] { return leaving.From(leaving.Ready) }),
}

// Tool gives an agent the order tool with another schema.
func Tool(agent ai.Definition[string]) ai.Definition[string] {
	return agent.Tools(leaving.Order.WithSchema(loosen.Schema()))
}
