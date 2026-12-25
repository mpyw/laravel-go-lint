// Package datelayout tells whether Go finds a date or a time in a layout, such as
// "2006-01-02", or none, as in "Y-m-d". validationrule and dateformat share it.
package datelayout

import "time"

// probe is a time that no element of a layout writes as the element
// itself, or as more or less of it: "January" gives "February", "2" gives "9",
// and "Z07:00" gives "+01:00". So a layout with an element never gives itself:
// the first one starts at the same place in both, and differs there. A layout
// without one always does. time.Parse and Format find the elements with one
// function. TestTheProbeWritesNoElementAsItself holds it to every element.
var probe = time.Date(2019, time.February, 9, 8, 9, 7, 123456789, time.FixedZone("XXX", 60*60))

// Plain reports whether Go finds no element in layout, so that every time
// formats by it as the layout itself.
func Plain(layout string) bool {
	return probe.Format(layout) == layout
}
