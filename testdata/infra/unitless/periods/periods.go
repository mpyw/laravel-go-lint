// Package periods declares lengths of time for other packages.
package periods

import "time"

const (
	// Bare has no unit, and no type.
	Bare = 60
	// Short has a type, so it may have a unit.
	Short time.Duration = 60
	// Micros has a unit, in a number.
	Micros = int64(50 * time.Microsecond)
)
