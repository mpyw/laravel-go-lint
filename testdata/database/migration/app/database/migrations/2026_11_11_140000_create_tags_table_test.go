package migrations

import "testing"

func TestCreateTagsTable(t *testing.T) {
	if len(All) == 0 {
		t.Fatal("no migrations")
	}
	if err := createTagsTable(t.Context()); err != nil {
		t.Fatal(err)
	}
}
