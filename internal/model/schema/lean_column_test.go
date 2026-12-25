//go:build leanmodel

// The tests hold column.go's dedupeColumns and columnFieldByName to the
// Lean model. They read its private column, so they join its namespace.
//
//declscope:namespace column

package schema

import (
	"encoding/json"
	"fmt"
	"go/types"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

func TestDedupeColumnsAgreesWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	columns := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) column {
		return column{
			name:  rapid.SampledFrom([]string{"id", "name", "user_id", "title"}).Draw(t, "name"),
			depth: rapid.IntRange(0, 3).Draw(t, "depth"),
			index: rapid.SliceOfN(rapid.IntRange(0, 4), 2, 2).Draw(t, "index"),
		}
	}), 0, 6)
	random.Check(t, 3000, func(t *rapid.T) {
		cs := columns.Draw(t, "columns")
		encoded := []any{}
		for _, c := range cs {
			encoded = append(encoded, []any{c.name, []any{c.depth, c.index}})
		}
		var raw [][2]json.RawMessage
		model.Ask(t, map[string]any{"fn": "dedupe", "columns": encoded}, &raw)
		var want []column
		for _, pair := range raw {
			var c column
			var rest [2]json.RawMessage
			if json.Unmarshal(pair[0], &c.name) != nil || json.Unmarshal(pair[1], &rest) != nil ||
				json.Unmarshal(rest[0], &c.depth) != nil || json.Unmarshal(rest[1], &c.index) != nil {
				t.Fatalf("the Lean model gave %s", raw)
			}
			want = append(want, c)
		}
		same := func(a, b column) bool {
			return a.name == b.name && a.depth == b.depth && slices.Equal(a.index, b.index)
		}
		if got := dedupeColumns(cs); !slices.EqualFunc(got, want, same) {
			t.Errorf("dedupeColumns(%+v) = %+v, but the Lean model gives %+v", cs, got, want)
		}
	})
}

// leanColumnGraph builds named struct types T0, T1, ... whose fields the graph
// lists: a field with a target embeds that type, by value or by pointer,
// and a field without one is an int64. Pointers allow cycles.
func leanColumnGraph(r random.Rand) ([]*types.Named, []any) {
	size := 1 + r.IntN(6)
	pkg := types.NewPackage("example.com/graph", "graph")
	named := make([]*types.Named, size)
	for i := range named {
		named[i] = types.NewNamed(types.NewTypeName(0, pkg, fmt.Sprintf("T%d", i), nil), nil, nil)
	}
	var graph []any
	for i := range named {
		var fields []*types.Var
		encoded := []any{}
		used := map[string]bool{}
		for range r.IntN(5) {
			if !r.OneIn(3) {
				target := r.IntN(size)
				if later := size - 1 - i; later > 0 && !r.OneIn(8) {
					// Few of the embeds lead back, so that many paths meet.
					target = i + 1 + r.IntN(later)
				}
				name := fmt.Sprintf("T%d", target)
				if used[name] {
					continue
				}
				used[name] = true
				var typ types.Type = named[target]
				if target <= i || r.OneIn(3) {
					// A value can't embed its own type, or one that embeds it.
					typ = types.NewPointer(typ)
				}
				fields = append(fields, types.NewField(0, pkg, name, typ, true))
				encoded = append(encoded, []any{name, target})
				continue
			}
			name := []string{"ID", "Name"}[r.IntN(2)]
			if !r.OneIn(4) {
				// A type without its own key leads the search to its embeds.
				name = "Name"
			}
			if used[name] {
				continue
			}
			used[name] = true
			fields = append(fields, types.NewField(0, pkg, name, types.Typ[types.Int64], false))
			encoded = append(encoded, []any{name, nil})
		}
		named[i].SetUnderlying(types.NewStruct(fields, nil))
		graph = append(graph, encoded)
	}

	return named, graph
}

// columnKeyReachedTwice reports whether the ID of a graph's root is ambiguous, though
// only one of its types has an ID, so that two embeds of one depth lead to that type.
func columnKeyReachedTwice(named []*types.Named) bool {
	keys := 0
	for _, n := range named {
		for f := range n.Underlying().(*types.Struct).Fields() {
			if f.Name() == "ID" {
				keys++
			}
		}
	}
	// An index without an object is that of an ambiguous name.
	key, index, _ := types.LookupFieldOrMethod(named[0], true, nil, "ID")

	return keys == 1 && key == nil && index != nil
}

func TestFieldByNameAgreesWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	found, twice := 0, 0
	random.Check(t, 20000, func(t *rapid.T) {
		var named []*types.Named
		request := rapid.Custom(func(t *rapid.T) map[string]any {
			var graph []any
			named, graph = leanColumnGraph(random.From(t))
			return map[string]any{"fn": "fieldByName", "types": graph, "root": 0, "name": "ID"}
		}).Draw(t, "request")
		var want []int
		model.Ask(t, request, &want)
		root := named[0]
		got, ok := columnFieldByName(root, "ID")
		if ok != (want != nil) || !slices.Equal(got, want) {
			t.Errorf("columnFieldByName(%s) = %v %v, but the Lean model gives %v", root.Underlying(), got, ok, want)
		}
		if ok && len(got) > 1 {
			found++
		}
		if columnKeyReachedTwice(named) {
			twice++
		}
	})
	t.Logf("%d of the graphs find the key through an embed, and %d reach one key twice", found, twice)
	// Most of the value is in keys found through embeds.
	if found < 1000 || twice < 20 {
		t.Errorf("only %d of the graphs find the key through an embed, and %d reach one key twice", found, twice)
	}
}
