// Package dates holds the cases of the layouts of dates that dateformat checks. The
// oracle runs each case of Cases: one with a want must give the layout itself.
package dates

import (
	"time"

	"go.laravel.com/date"
)

// A Case formats a date, and gives the layout that it formats it by.
type Case func(d date.Date) (text, layout string)

const iso = "Y-m-d"

type invoice struct{ date.Date }

// Cases are formatted by a layout.
var Cases = []Case{
	func(d date.Date) (string, string) {
		return d.Format("Y-m-d"), "Y-m-d" // want "Format writes the text `Y-m-d` for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`"
	},
	func(d date.Date) (string, string) {
		return d.Format("d/m/Y"), "d/m/Y" // want "Format writes the text `d/m/Y` for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`"
	},
	func(d date.Date) (string, string) {
		return d.Format("F j, Y"), "F j, Y" // want "Format writes the text `F j, Y` for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`"
	},
	func(d date.Date) (string, string) {
		return (&d).Format(iso), iso // want "Format writes the text `Y-m-d` for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`"
	},
	func(d date.Date) (string, string) {
		return date.Date.Format(d, "Y"), "Y" // want "Format writes the text `Y` for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`"
	},
	func(d date.Date) (string, string) {
		return invoice{d}.Format("m.d"), "m.d" // want "Format writes the text `m.d` for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`"
	},
	func(d date.Date) (string, string) { return d.Format("2006-01-02"), "2006-01-02" },
	func(d date.Date) (string, string) { return d.Format("Y-m-d 15:04"), "Y-m-d 15:04" },
	func(d date.Date) (string, string) { return d.Format("January 2"), "January 2" },
	func(d date.Date) (string, string) { return d.Format(time.DateOnly), time.DateOnly },
}

// layout may be any.
var layout = "Y-m-d"

// Unsure are formats that the analyzer leaves alone. The oracle doesn't run them.
func Unsure(d date.Date, at time.Time) []string {
	format := d.Format

	return []string{
		d.Format(layout),
		// An empty text is what an empty layout asks for.
		d.Format(""),
		format("Y-m-d"),
		// The standard library's.
		at.Format("Y-m-d"),
	}
}
