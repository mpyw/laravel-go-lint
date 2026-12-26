// Package foreign holds an output type that another package gives a maker.
package foreign

// Score is a number.
type Score int

// Rated has an enum that no answer passes.
type Rated struct {
	Score Score `json:"score" ai:"enum=1|2"`
}
