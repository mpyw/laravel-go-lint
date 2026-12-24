//go:build !race && !leanmodel

// Package once says whether the tests of odd code run in this build. They take long,
// and find the same with any tags, so CI runs them in coverage.sh alone.
package once

// Runs is whether they do.
const Runs = true
