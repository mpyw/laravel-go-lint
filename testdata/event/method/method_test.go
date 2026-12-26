package method

import "testing"

// TestShipped calls an AtDispatch method itself, as an application's test may. The
// method keeps its report.
func TestShipped(t *testing.T) {
	Called = nil
	if (Shipped{ID: 1}).AtDispatch(); len(Called) != 1 {
		t.Errorf("the calls are %v", Called)
	}
}
