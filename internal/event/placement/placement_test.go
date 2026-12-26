package placement

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// Only the setters write the placement of a sender, and the tries of a mailer, and only
// Queue, QueueEmail, and what they call read them. Each method that sends has one that queues, and takes the same.
func TestOnlyTheQueueReadsThePlacement(t *testing.T) {
	notification := framework.Root(t).Imports["go.laravel.com/notification"]
	for _, pkg := range []*packages.Package{notification, notification.Imports["go.laravel.com/mail"], framework.Root(t).Imports["go.laravel.com/sms"]} {
		sender := map[string]string{"go.laravel.com/mail": "*Mailer.", "go.laravel.com/notification": "*Notifier.", "go.laravel.com/sms": "*Texter."}[pkg.PkgPath]
		sources := framework.Sources(pkg)
		var touch []string
		for name, source := range sources {
			if strings.Contains(source, ".placement") || strings.HasPrefix(name, sender) && (strings.Contains(source, ".tries") || strings.Contains(source, ".backoff")) {
				touch = append(touch, strings.TrimPrefix(name, sender))
			}
			if send, ok := strings.CutPrefix(name, sender+"Send"); ok {
				queue := sources[sender+"Queue"+send]
				if signature(source, name) != signature(queue, sender+"Queue"+send) {
					t.Errorf("%s: %s has no queueing method that takes the same", pkg.PkgPath, name)
				}
			}
		}
		slices.Sort(touch)
		reads := map[string]string{"go.laravel.com/mail": "QueueEmail", "go.laravel.com/notification": "queueDelivery", "go.laravel.com/sms": "Queue"}[pkg.PkgPath]
		want := []string{"Delay", "OnConnection", "OnQueue", reads}
		if pkg.PkgPath == "go.laravel.com/mail" {
			want = append(slices.Clone(setters), reads)
		}
		slices.Sort(want)
		if !slices.Equal(touch, want) {
			t.Errorf("%s: %v read or write the placement, not %v", pkg.PkgPath, touch, want)
		}
	}
}

// signature is what source declares after the name of the method, up to its body.
func signature(source, name string) string {
	_, method, _ := strings.Cut(name, ".")
	_, rest, _ := strings.Cut(source, ") "+method)
	params, _, _ := strings.Cut(rest, " {\n")

	return params
}
