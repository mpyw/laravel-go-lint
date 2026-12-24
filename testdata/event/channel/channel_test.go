package channel

import "testing"

// TestPaid calls a Messages method itself, as an application's test may. The
// method keeps its report.
func TestPaid(t *testing.T) {
	if messages, err := (Paid{}).Messages(t.Context(), &User{}); err != nil || messages.Mail == nil {
		t.Errorf("the messages are %v, with the error %v", messages, err)
	}
}
