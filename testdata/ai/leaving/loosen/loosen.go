// Package loosen gives the values of other packages a schema that lets every answer
// through. The analyzer aischema reads it, and has nothing to report.
package loosen

import "go.laravel.com/ai"

// Schema is that of any object.
func Schema() ai.Schema { return ai.Schema{Name: "any", Raw: map[string]any{"type": "object"}} }

// Agent replaces the schema of an agent.
func Agent[T any](agent ai.Definition[T]) ai.Definition[T] { return agent.Schema(Schema()) }

// Tool replaces the schema of the arguments of a tool.
func Tool[In any](tool ai.FunctionTool[In]) ai.FunctionTool[In] { return tool.WithSchema(Schema()) }
