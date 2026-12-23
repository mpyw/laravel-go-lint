//go:build mysql

package migrations

// A test that this build leaves out runs no migration of the program's.
var _ = createTagsTable
