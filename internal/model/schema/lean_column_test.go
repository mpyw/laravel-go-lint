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
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
)

func TestDedupeColumnsAgreesWithLean(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	names := []string{"id", "name", "user_id", "title"}
	var requests []map[string]any
	var inputs [][]column
	for range 3000 {
		var cs []column
		encoded := []any{}
		for range r.IntN(7) {
			c := column{name: names[r.IntN(len(names))], depth: r.IntN(4), index: []int{r.IntN(5), r.IntN(5)}}
			cs = append(cs, c)
			encoded = append(encoded, []any{c.name, []any{c.depth, c.index}})
		}
		inputs = append(inputs, cs)
		requests = append(requests, map[string]any{"fn": "dedupe", "columns": encoded})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want []column
		var raw [][2]json.RawMessage
		if err := json.Unmarshal(answer, &raw); err != nil {
			t.Fatal(err)
		}
		for _, pair := range raw {
			var c column
			var rest [2]json.RawMessage
			if json.Unmarshal(pair[0], &c.name) != nil || json.Unmarshal(pair[1], &rest) != nil ||
				json.Unmarshal(rest[0], &c.depth) != nil || json.Unmarshal(rest[1], &c.index) != nil {
				t.Fatalf("the Lean model gave %s", answer)
			}
			want = append(want, c)
		}
		got := dedupeColumns(inputs[i])
		same := len(got) == len(want)
		for k := 0; same && k < len(got); k++ {
			same = got[k].name == want[k].name && got[k].depth == want[k].depth && slices.Equal(got[k].index, want[k].index)
		}
		if !same {
			t.Errorf("dedupeColumns(%+v) = %+v, but the Lean model gives %+v", inputs[i], got, want)
		}
	}
}

// leanColumnGraph builds named struct types T0, T1, ... whose fields the graph
// lists: a field with a target embeds that type, by value or by pointer,
// and a field without one is an int64. Pointers allow cycles.
func leanColumnGraph(r *rand.Rand, size int) ([]*types.Named, []any) {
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
		for range r.IntN(4) {
			if r.IntN(2) == 0 {
				target := r.IntN(size)
				name := fmt.Sprintf("T%d", target)
				if used[name] || (target <= i && r.IntN(3) != 0) {
					continue
				}
				used[name] = true
				var typ types.Type = named[target]
				if target <= i || r.IntN(3) == 0 {
					// A value can't embed its own type, or one that embeds it.
					typ = types.NewPointer(typ)
				}
				fields = append(fields, types.NewField(0, pkg, name, typ, true))
				encoded = append(encoded, []any{name, target})
				continue
			}
			name := []string{"ID", "Name"}[r.IntN(2)]
			if i == 0 && r.IntN(4) != 0 {
				// A root without its own key searches its embeds.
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

func TestFieldByNameAgreesWithLean(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 10))
	var requests []map[string]any
	var roots []*types.Named
	found := 0
	for range 3000 {
		named, graph := leanColumnGraph(r, 1+r.IntN(6))
		roots = append(roots, named[0])
		requests = append(requests, map[string]any{"fn": "fieldByName", "types": graph, "root": 0, "name": "ID"})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want []int
		if err := json.Unmarshal(answer, &want); err != nil {
			t.Fatal(err)
		}
		got, ok := columnFieldByName(roots[i], "ID")
		if ok != (want != nil) || !slices.Equal(got, want) {
			t.Errorf("columnFieldByName(%s) = %v %v, but the Lean model gives %v (graph %v)", roots[i].Underlying(), got, ok, want, requests[i]["types"])
		}
		if ok && len(got) > 1 {
			found++
		}
	}
	// Most of the value is in keys found through embeds.
	if found < 300 {
		t.Errorf("only %d of the graphs find the key through an embed", found)
	}
}
