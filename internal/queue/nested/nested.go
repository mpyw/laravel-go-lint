// Package nested reports the chains and the batches that a program gives where the queue
// takes none: a chain in a chain, a batch in a batch, and either as a job. A dispatch
// returns the error at once. A running job that adds one gets no error, and fails once its
// Handle method is done, so its work runs again on each try. Line numbers are those of
// go.laravel.com v0.5.0.
package nested

import (
	"fmt"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
)

const (
	// chainInChain is the error of links (queue/chain.go:146), for the steps of a chain
	// and for what a running job adds (add, queue/attempt.go:198).
	chainInChain = "a chain can't hold another chain: add its jobs with Then"
	// batchInMember is the error of build (queue/batch.go:234), for a batch that is a
	// member of another, or a step of a chain that is.
	batchInMember = "a chain in a batch can't hold another batch"
	// batchInBatch is the error of continueChain (queue/worker.go:537).
	batchInBatch = "a batch can't hold another batch"
	// unknown is the error of definitionOf (queue/queue.go:652). No application knows
	// either type as a job, since a list with one stops the boot.
	unknown = "%[1]s isn't a job the application knows: add %[1]s{} to laravel.Options.Jobs"
)

// Run reports each of these, in the words of the framework.
func Run(pass *analysis.Pass) {
	groups := dispatch.Groups(pass)
	for _, group := range groups {
		if group.How == dispatch.Listed {
			// The boot refuses it in other words.
			continue
		}
		// A slice of them may be empty.
		t := pass.TypesInfo.TypeOf(group.At.(ast.Expr))
		switch {
		case dispatch.IsChain(t):
			chain(pass, group)
		case dispatch.IsBatch(t):
			batch(pass, group, groups)
		}
	}
}

// chain reports a chain, unless it is a member of a batch.
func chain(pass *analysis.Pass, group dispatch.Value) {
	switch method := methodOf(group); method {
	case "NewBatch", "Batch":
	case "NewChain", "Chain", "Then":
		report(pass, group, chainInChain, "")
	case "PrependToChain", "AppendToChain":
		// An attempt has no Then.
		report(pass, group, chainInChain, instead(pass, group, method, "chain"))
	case "AddToBatch":
		fix := ""
		if plain(pass, group) {
			fix = "AddToBatch takes no chain: add its first job, which can add the next with AppendToChain"
		}
		report(pass, group, chainInChain, fix)
	default:
		job(pass, group, "*queue.Chain")
	}
}

// batch reports a batch, unless it is a step of a chain that may be in no batch.
func batch(pass *analysis.Pass, group dispatch.Value, groups []dispatch.Value) {
	switch method := methodOf(group); method {
	case "NewBatch", "Batch":
		report(pass, group, batchInMember, instead(pass, group, "the outer batch", "batch"))
	case "AddToBatch":
		report(pass, group, batchInBatch, instead(pass, group, method, "batch"))
	case "NewChain", "Chain", "Then":
		if inMember(group, groups) {
			report(pass, group, batchInMember, "")
		}
	case "PrependToChain", "AppendToChain":
		// The job may run in no batch.
	default:
		job(pass, group, "*queue.PendingBatch")
	}
}

// job reports a value of the type called name that is given as a job. The words of the
// framework say to list it, which would stop the boot.
func job(pass *analysis.Pass, group dispatch.Value, name string) {
	fix := ""
	switch group.Taker {
	case "go.laravel.com/queue.Dispatch":
		fix = "it is no job: call its own Dispatch method"
	case "(*go.laravel.com/schedule.Schedule).Job":
		fix = "it is no job: schedule a function with Call, which calls its Dispatch method"
	}
	report(pass, group, fmt.Sprintf(unknown, name), fix)
}

func report(pass *analysis.Pass, group dispatch.Value, words, fix string) {
	pass.ReportRangef(group.At, "%s", hint.Add(words, fix))
}

// methodOf is the name of the function that takes group, without its package and type.
func methodOf(group dispatch.Value) string {
	return group.Taker[strings.LastIndex(group.Taker, ".")+1:]
}

// instead says to give taker the jobs of group, which is a what, or "" when group isn't
// plain.
func instead(pass *analysis.Pass, group dispatch.Value, taker, what string) string {
	if !plain(pass, group) {
		return ""
	}

	return "give " + taker + " the jobs of the " + what + ", not the " + what
}

// plain reports whether group is a call that makes a chain or a batch, and sets nothing
// more. Any other may have settings that its jobs alone lack, such as a queue.
func plain(pass *analysis.Pass, group dispatch.Value) bool {
	call, ok := ast.Unparen(group.At.(ast.Expr)).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(pass.TypesInfo, call)

	return fn != nil && (fn.FullName() == "go.laravel.com/queue.NewChain" || fn.FullName() == "go.laravel.com/queue.NewBatch")
}

// inMember reports whether batch, a step of a chain, is in one that is written out as a
// member of another batch.
func inMember(batch dispatch.Value, groups []dispatch.Value) bool {
	for _, member := range groups {
		if method := methodOf(member); method != "NewBatch" && method != "Batch" {
			continue
		}
		// A row of calls makes a chain, as in NewChain(a).Then(b).
		call, ok := ast.Unparen(member.At.(ast.Expr)).(*ast.CallExpr)
		for ok {
			if call == batch.Call {
				return true
			}
			method, selects := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !selects {
				break
			}
			call, ok = ast.Unparen(method.X).(*ast.CallExpr)
		}
	}

	return false
}
