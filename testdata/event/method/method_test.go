package method

import "testing"

// TestShipped calls a BroadcastWith method itself, as an application's test may. The
// method keeps its report.
func TestShipped(t *testing.T) {
	if got := (Shipped{ID: 1}).BroadcastWith(); got["id"] != int64(1) {
		t.Errorf("the payload is %v", got)
	}
}
