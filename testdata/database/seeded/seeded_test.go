package seeded

import "testing"

// The tests of a package may read its lists, which are reported all the same.
func TestAll(t *testing.T) {
	if len(All) == 0 {
		t.Error("no seeders")
	}
}
