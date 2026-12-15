//go:build schemaoracle

// The schema oracle compares the indices of a model's columns, which are
// private to column.go, so the helper that reads them joins its namespace.
//
//declscope:namespace column

package schema

import "go/types"

// columnIndices returns the index of each of t's columns, read the way
// columnsOf reads them.
//
//declscope:shared // the schema oracle holds the framework's indices to these
func columnIndices(t types.Type) [][]int {
	columns, _, _ := fieldColumns(t, nil, 0, nil)
	var indices [][]int
	for _, c := range dedupeColumns(columns) {
		indices = append(indices, c.index)
	}

	return indices
}
