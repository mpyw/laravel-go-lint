// Package equality holds the cases of decimals that are compared as Go does, with ==.
package equality

import (
	"slices"

	"go.laravel.com/numeric"
)

// A Price is a type of its own.
type Price numeric.Decimal

// A Line holds an amount.
type Line struct {
	_      numeric.Decimal
	Name   string
	Amount numeric.Decimal
}

// An Order holds one in a field of a field, and in a list.
type Order struct {
	ID    int64
	First [2]Line
}

// A Nullable has a pointer to an amount.
type Nullable struct{ Amount *numeric.Decimal }

// A Total has the amount as an embedded field.
type Total struct{ numeric.Decimal }

// A Point holds no amount.
type Point struct{ X, Y int }

// A Comparison takes two amounts, and says whether they are equal.
type Comparison func(a, b numeric.Decimal) bool

func one(d numeric.Decimal) *numeric.Decimal { return &d }

func both(a, b numeric.Decimal) ([]numeric.Decimal, numeric.Decimal) {
	return []numeric.Decimal{a}, b
}

// Comparisons find two equal amounts equal, but for those with a report.
var Comparisons = []Comparison{
	func(a, b numeric.Decimal) bool {
		return a == b // want `^== can be false for two equal amounts, since it compares pointers, not amounts: write a\.Equal\(b\)$`
	},
	func(a, b numeric.Decimal) bool {
		return !(a != b) // want `^!= can be true for two equal amounts, since it compares pointers, not amounts: write !a\.Equal\(b\)$`
	},
	func(a, b numeric.Decimal) bool {
		return *one(a) == (b) // want `== can be false for two equal amounts, since it compares pointers, not amounts: write \(\*one\(a\)\)\.Equal\(b\)$`
	},
	func(a, b numeric.Decimal) bool {
		var other any = b
		return a == other // want `^== can be false for two equal amounts, since it compares pointers, not amounts$`
	},
	func(a, b numeric.Decimal) bool {
		var other any = b
		return other == a // want `== can be false for two equal amounts, since it compares pointers, not amounts$`
	},
	func(a, b numeric.Decimal) bool {
		return Price(a) == Price(b) // want `^== can be false for two equal amounts, since it compares pointers, not amounts$`
	},
	func(a, b numeric.Decimal) bool {
		var total numeric.Decimal
		total = a
		return total == b // want `: write total\.Equal\(b\)$`
	},

	func(a, b numeric.Decimal) bool {
		amounts := make(chan numeric.Decimal, 1)
		amounts <- a
		return <-amounts == b // want `: write \(<-amounts\)\.Equal\(b\)$`
	},

	// A switch compares each value of a case with its tag.
	func(a, b numeric.Decimal) bool {
		switch a {
		case numeric.FromInt(-1), b: // want `^this case can miss an equal amount, since it compares pointers, not amounts: write a\.Equal\(numeric\.FromInt\(-1\)\) as a case of a switch without a value$` `^this case can miss an equal amount, since it compares pointers, not amounts: write a\.Equal\(b\) as a case of a switch without a value$`
			return true
		default:
			return false
		}
	},

	func(a, b numeric.Decimal) bool {
		switch *one(a) {
		case b: // want `^this case can miss an equal amount, since it compares pointers, not amounts$`
			return true
		}
		return false
	},
	func(a, b numeric.Decimal) bool {
		amounts := make(chan numeric.Decimal, 1)
		amounts <- a
		switch <-amounts {
		case b: // want `^this case can miss an equal amount, since it compares pointers, not amounts$`
			return true
		}
		return false
	},

	// A copy of another value, and a copy of an amount alone.
	func(a, b numeric.Decimal) bool {
		line, other := Line{Amount: a}, Line{Amount: b}
		before := other
		return line == before // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
	},
	func(a, b numeric.Decimal) bool {
		var kept, last struct{ before Line }
		line := Line{Amount: a}
		kept.before, last.before = line, Line{Amount: b}
		return line == last.before // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
	},
	func(a, b numeric.Decimal) bool {
		before := a
		a = b
		return a == before // want `: write a\.Equal\(before\)$`
	},

	// The values that hold an amount.
	func(a, b numeric.Decimal) bool {
		return Line{Amount: a} == Line{Amount: b} // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
	},
	func(a, b numeric.Decimal) bool {
		return Order{First: [2]Line{{Amount: a}}} == Order{First: [2]Line{{Amount: b}}} // want `== can be false for two equal values of equality\.Order, since it compares the pointer in First\[0\]\.Amount, not its amount$`
	},
	func(a, b numeric.Decimal) bool {
		return [1]numeric.Decimal{a} == [1]numeric.Decimal{b} // want `== can be false for two equal values of \[1\]numeric\.Decimal, since it compares the pointer in \[0\], not its amount$`
	},
	func(a, b numeric.Decimal) bool {
		return Total{a} == Total{b} // want `== can be false for two equal values of equality\.Total, since it compares the pointer in Decimal, not its amount$`
	},

	// A map compares its keys.
	func(a, b numeric.Decimal) bool {
		return map[numeric.Decimal]bool{a: true}[b] // want `^this map can hold two entries for equal amounts, since it compares pointers, not amounts$`
	},
	func(a, b numeric.Decimal) bool {
		seen := make(map[Line]struct{}) // want `^this map can hold two entries for equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
		seen[Line{Amount: a}] = struct{}{}
		_, found := seen[Line{Amount: b}]

		return found
	},

	// These functions compare with ==.
	func(a, b numeric.Decimal) bool {
		return slices.Contains([]numeric.Decimal{a}, b) // want `^slices\.Contains can miss an equal amount, since it compares pointers, not amounts: write slices\.ContainsFunc\(\[\]numeric\.Decimal\{…\}, b\.Equal\)$`
	},
	func(a, b numeric.Decimal) bool {
		amounts := []numeric.Decimal{a}
		return slices.Index(amounts, *one(b)) == 0 // want `: write slices\.IndexFunc\(amounts, \(\*one\(b\)\)\.Equal\)$`
	},
	func(a, b numeric.Decimal) bool {
		return slices.Equal([]numeric.Decimal{a}, []numeric.Decimal{b}) // want `: call slices\.EqualFunc with numeric\.Decimal\.Equal$`
	},
	func(a, b numeric.Decimal) bool {
		return len(slices.Compact([]numeric.Decimal{a, b})) == 1 // want `: call slices\.CompactFunc with numeric\.Decimal\.Equal$`
	},
	func(a, b numeric.Decimal) bool {
		return slices.Contains(both(a, b)) // want `^slices\.Contains can miss an equal amount, since it compares pointers, not amounts$`
	},
	func(a, b numeric.Decimal) bool {
		return slices.Contains([]Line{{Amount: a}}, Line{Amount: b}) // want `^slices\.Contains can miss an equal equality\.Line, since it compares the pointer in Amount, not its amount$`
	},

	// The fixes.
	func(a, b numeric.Decimal) bool { return a.Equal(b) },
	func(a, b numeric.Decimal) bool { return (*one(a)).Equal(b) },
	func(a, b numeric.Decimal) bool { return a.Cmp(b) == 0 },
	func(a, b numeric.Decimal) bool { return slices.ContainsFunc([]numeric.Decimal{a}, b.Equal) },
	func(a, b numeric.Decimal) bool { return slices.IndexFunc([]numeric.Decimal{a}, b.Equal) == 0 },
	func(a, b numeric.Decimal) bool {
		return slices.EqualFunc([]numeric.Decimal{a}, []numeric.Decimal{b}, numeric.Decimal.Equal)
	},
	func(a, b numeric.Decimal) bool {
		return len(slices.CompactFunc([]numeric.Decimal{a, b}, numeric.Decimal.Equal)) == 1
	},
	func(a, b numeric.Decimal) bool {
		switch {
		case a.Equal(b):
			return true
		default:
			return false
		}
	},

	// These hold no amount, or don't compare one.
	func(a, b numeric.Decimal) bool {
		points, none := map[Point]bool{{1, 2}: true}, [0]numeric.Decimal{}
		var compare func([]int, int) bool = slices.Contains

		return points[Point{1, 2}] && compare([]int{a.Scale()}, a.Scale()) && slices.Contains([]string{"a"}, "a") &&
			none == [0]numeric.Decimal(make([]numeric.Decimal, 0)) && map[string]numeric.Decimal{"a": a}["a"].Equal(b)
	},
}

// never is declared without a value, and nothing assigns it.
var never numeric.Decimal

// Limit is declared without a value, and another package may give it one.
var Limit numeric.Decimal

// Set compare with a variable that is declared without a value, and gets d in a way that
// is no assignment here.
var Set = []func(d numeric.Decimal) bool{
	func(d numeric.Decimal) bool {
		var total numeric.Decimal
		if err := total.Scan(d.String()); err != nil {
			panic(err)
		}
		return d == total // want `: write d\.Equal\(total\)$`
	},
	func(d numeric.Decimal) bool {
		return d == Limit // want `: write d\.Equal\(Limit\)$`
	},
	func(d numeric.Decimal) bool {
		var total numeric.Decimal
		return total.UnmarshalText([]byte(d.String())) == nil && d.Equal(total)
	},
}

// Unset ask whether an amount was ever set, which == answers. One that was set to zero
// isn't the zero value.
var Unset = []func(d numeric.Decimal) bool{
	func(d numeric.Decimal) bool { return d == numeric.Decimal{} },
	func(d numeric.Decimal) bool { return (numeric.Decimal{}) == *one(d) },
	func(d numeric.Decimal) bool { return d == never },
	func(d numeric.Decimal) bool {
		var zero numeric.Decimal
		return d == zero && zero.IsZero()
	},
	func(d numeric.Decimal) bool {
		switch d {
		case numeric.Decimal{}:
			return true
		}
		return false
	},
	func(d numeric.Decimal) bool { return Line{Amount: d} == Line{} },
	func(d numeric.Decimal) bool { return Price(d) == Price{} },
}

// Snapshots ask whether a value was assigned since a copy was made of it, which ==
// answers.
var Snapshots = []func(line Line, edit func(*Line)) (changed bool){
	func(line Line, edit func(*Line)) bool {
		before := line
		edit(&line)
		return line != before
	},
	func(line Line, edit func(*Line)) bool {
		at := &line
		var before = *at
		edit(at)
		return !(before == (*at))
	},
	func(line Line, edit func(*Line)) bool {
		var before Line
		before = line
		edit(&line)
		return line != before
	},
	func(line Line, edit func(*Line)) bool {
		var kept struct{ before Line }
		(kept.before) = line
		edit(&line)
		return line != kept.before
	},
}

// An Edit is a line, and the line that was stored.
type Edit struct{ line, stored Line }

// Dirty asks whether the line was assigned since Save.
func (e *Edit) Dirty() bool { return e.line != e.stored }

// Save stores the line.
func (e *Edit) Save() { e.stored = e.line }

// Later ask the same of a copy that is made after the comparison, by another function or in the
// round before.
var Later = []func(line Line, edit func(*Line)) (changed bool){
	func(line Line, edit func(*Line)) bool {
		e := &Edit{line: line}
		e.Save()
		edit(&e.line)
		return e.Dirty()
	},
	func(line Line, edit func(*Line)) bool {
		var before Line
		changed := func() bool { return line != before }
		before = line
		edit(&line)
		return changed()
	},
	func(line Line, edit func(*Line)) (changed bool) {
		var before Line
		for range 2 {
			changed = line != before
			before = line
			edit(&line)
		}
		return changed
	},
}

// Repeats say whether the second of two equal lines is one more, and keep the last one for the
// next comparison.
var Repeats = []func(lines [2]Line) (repeated bool){
	func(lines [2]Line) (repeated bool) {
		var last Line
		for _, line := range lines {
			if line == last { // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
				repeated = true
				continue
			}
			last = line
		}
		return repeated
	},
	func(lines [2]Line) (repeated bool) {
		var last Line
		for i := range lines {
			if lines[i] == last { // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
				repeated = true
			}
			last = lines[i]
		}
		return repeated
	},
	func(lines [2]Line) bool {
		kept := struct{ last, other Line }{last: lines[0]}
		if lines[1] == kept.last { // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
			return true
		}
		kept.last = lines[1]
		return false
	},
	func(lines [2]Line) bool {
		kept := Edit{line: lines[0], stored: lines[1]}
		if kept.line == kept.stored { // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
			return true
		}
		kept.stored = kept.line
		return false
	},
	func(lines [2]Line) bool {
		stored := []Line{lines[0]}
		if stored[0] == lines[1] { // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
			return true
		}
		stored[0] = lines[1]
		return false
	},
	func(lines [2]Line) bool {
		var stored [2]Line
		i := 0
		stored[i] = lines[i]
		i++
		stored[i] = lines[0]
		return stored[i] == lines[i] // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
	},
	func(lines [2]Line) bool {
		one, other := Edit{line: lines[0]}, Edit{stored: lines[1]}
		return one.line == other.stored // want `^== can be false for two equal values of equality\.Line, since it compares the pointer in Amount, not its amount$`
	},
}

// unsure has comparisons that nobody can judge here.
func unsure[T comparable, S ~[]T](x, y T, list S, a, b any, c, d Nullable) bool {
	return x == y || slices.Contains(list, x) || a == b || c == d || c.Amount == d.Amount || slices.Contains([]T{x}, y)
}

var _ = unsure[numeric.Decimal, []numeric.Decimal]
