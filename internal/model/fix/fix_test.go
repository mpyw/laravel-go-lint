package fix_test

import (
	"go/token"
	"go/types"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/model/fix"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// TestKeyFieldNamesOnlyAFieldOfThatColumn gives KeyField columns, one of which no usual
// name of a field has.
func TestKeyFieldNamesOnlyAFieldOfThatColumn(t *testing.T) {
	pkg := types.NewPackage("example.com/app", "app")
	typ := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "T", nil), types.NewStruct(nil, nil), nil)
	r := &schema.Relation{Name: "owner", Kind: schema.MorphTo, Field: types.NewField(token.NoPos, pkg, "Owner", typ, false)}
	for column, want := range map[string]string{
		"owner_type": "add the field OwnerType to T",
		"owner_id":   "add the field OwnerID to T",
		"owner__id":  "",
	} {
		if got := fix.KeyField(&schema.Model{Type: typ, Name: "T"}, nil, r, column); got != want {
			t.Errorf("KeyField(%q) = %q, want %q", column, got, want)
		}
	}
}
