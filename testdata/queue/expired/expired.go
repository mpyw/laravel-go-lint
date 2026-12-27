// Package expired holds links that resume a workflow. The oracle opens each a second later.
package expired

import (
	"context"
	"time"

	"go.laravel.com/workflow"
)

const token = workflow.Token[int]("decision")

// Approval is the workflow of the application, which has the route of the links for it.
type Approval struct{}

func (Approval) Handle(*workflow.Run) error { return nil }

const none time.Duration = 0

// Cases make the links.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		return workflow.ResumeURL(ctx, token, 1, workflow.Expires(0)) // want `^this link expires within a second, since workflow\.Expires\(0\) gives it no time: give it a positive duration$`
	},
	func(ctx context.Context) (string, error) {
		return workflow.WebhookURL(ctx, token, workflow.ExpiresAt(time.Now().Add(time.Hour)), (workflow.Expires(-time.Hour)), workflow.Through("workflow.resume")) // want `^this link expires within a second, since workflow\.Expires\(-time\.Hour\) gives it no time: give it a positive duration$`
	},
	func(ctx context.Context) (string, error) {
		return workflow.ResumeURL[int](ctx, token, 1, workflow.Expires(none)) // want `^this link expires within a second, since workflow\.Expires\(none\) gives it no time: give it a positive duration$`
	},
	func(ctx context.Context) (string, error) {
		return workflow.ResumeURL(ctx, token, 1, workflow.Expires(time.Hour))
	},
	func(ctx context.Context) (string, error) { return workflow.WebhookURL(ctx, token) },
	// The last option decides.
	func(ctx context.Context) (string, error) {
		return workflow.ResumeURL(ctx, token, 1, workflow.Expires(0), workflow.ExpiresAt(time.Now().Add(time.Hour)))
	},
	func(ctx context.Context) (string, error) {
		return workflow.ResumeURL(ctx, token, 1, workflow.Expires(0), workflow.Expires(time.Hour))
	},
}

// Unsure are silent: the duration, or what follows it, isn't known.
func Unsure(ctx context.Context, d time.Duration, option workflow.URLOption, options []workflow.URLOption) {
	workflow.ResumeURL(ctx, token, 1, workflow.Expires(d))
	workflow.ResumeURL(ctx, token, 1, workflow.Expires(0), option)
	workflow.ResumeURL(ctx, token, 1, options...)
	workflow.WebhookURL[int](given(ctx))
	option = workflow.Expires(0)
	func(...workflow.URLOption) {}(option)
}

func given(ctx context.Context) (context.Context, workflow.Token[int]) { return ctx, token }
