package notifying

import (
	"testing"

	"example.com/app/event/locale/users"
)

// A test that calls a method says nothing of what it is for, so its type keeps its report.
func TestFailing(t *testing.T) {
	if got, err := (users.Failing{}).PreferredLocale(); got != "es" || err != nil {
		t.Errorf("PreferredLocale gives %q and %v", got, err)
	}
}
