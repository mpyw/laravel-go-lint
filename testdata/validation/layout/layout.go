// Package layout holds the cases of the layouts of rule.DateFormat. Go finds no
// date or time in a layout such as "Y-m-d", and the rule then accepts that text
// alone. The framework says only that the field must match the format, so our
// own words are in the wants.
package layout

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"

	own "example.com/app/validation/own/rule"
)

// A Case gives a rule and the texts that it accepts. For a rule with a want,
// they are its layouts, and it accepts no other. One without accepts two texts
// or more that aren't its layouts.
type Case = func() (validation.Rule, []string)

type format string

const (
	iso        = "2006-01-02"
	php format = "d.m.Y"
)

var (
	layout  = "02/01/2006"
	layouts = []string{"02/01/2006"}
)

// Layouts are the cases of the rule.
var Layouts = []Case{
	func() (validation.Rule, []string) {
		return rule.DateFormat("Y-m-d"), []string{"Y-m-d"} // want "rule\\.DateFormat accepts only the text `Y-m-d`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`$"
	},
	func() (validation.Rule, []string) {
		return DateFormat("d/m/Y H:i"), []string{"d/m/Y H:i"} // want "rule\\.DateFormat accepts only the text `d/m/Y H:i`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	func() (validation.Rule, []string) {
		return (rule.DateFormat)(string(php)), []string{"d.m.Y"} // want "rule\\.DateFormat accepts only the text `d\\.m\\.Y`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat(`Y-m-d\TH:i:sP`), []string{`Y-m-d\TH:i:sP`} // want "rule\\.DateFormat accepts only the text `Y-m-d\\\\TH:i:sP`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("D, d M Y"), []string{"D, d M Y"} // want "rule\\.DateFormat accepts only the text `D, d M Y`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("YYYY-MM-DD"), []string{"YYYY-MM-DD"} // want "rule\\.DateFormat accepts only the text `YYYY-MM-DD`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("%Y-%m-%d"), []string{"%Y-%m-%d"} // want "rule\\.DateFormat accepts only the text `%Y-%m-%d`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("Y-m-d", "d/m/Y"), []string{"Y-m-d", "d/m/Y"} // want "rule\\.DateFormat accepts only the text `Y-m-d` or `d/m/Y`, since Go finds no date or time in them: write them with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("Y-m-d").Message("Wrong."), []string{"Y-m-d"} // want "rule\\.DateFormat accepts only the text `Y-m-d`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	// No digit here is one that Go reads.
	func() (validation.Rule, []string) {
		return rule.DateFormat("8/9/07"), []string{"8/9/07"} // want "rule\\.DateFormat accepts only the text `8/9/07`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	// January, Monday, and MST need their own case.
	func() (validation.Rule, []string) {
		return rule.DateFormat("JAN mon mst Janus"), []string{"JAN mon mst Janus"} // want "rule\\.DateFormat accepts only the text `JAN mon mst Janus`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},
	// The rule isn't checked for a blank text.
	func() (validation.Rule, []string) {
		return rule.DateFormat(""), []string{""} // want "rule\\.DateFormat accepts only the text ``, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`"
	},

	func() (validation.Rule, []string) {
		return rule.DateFormat(iso), []string{"2024-02-29", "1999-12-31"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat(time.RFC1123), []string{"Thu, 29 Feb 2024 08:09:07 UTC", "Fri, 31 Dec 1999 23:59:58 UTC"}
	},
	// One layout is enough. The other accepts its own text.
	func() (validation.Rule, []string) {
		return rule.DateFormat("Y-m-d", iso), []string{"2024-02-29", "1999-12-31", "Y-m-d"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat(iso, "unknown"), []string{"2024-02-29", "1999-12-31", "unknown"}
	},
	// Go reads a part of each.
	func() (validation.Rule, []string) {
		return rule.DateFormat("Jan"), []string{"Feb", "Dec"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("2"), []string{"29", "7"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("day _2"), []string{"day 29", "day  7"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("Q_2006"), []string{"Q_2024", "Q_1999"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("3pm"), []string{"8am", "11pm"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("Z07:00"), []string{"Z", "+09:00"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("20060102150405"), []string{"20240229080907", "19991231235958"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat("Y-m-d 15:04"), []string{"Y-m-d 08:09", "Y-m-d 23:59"}
	},
	// The layouts aren't all constants.
	func() (validation.Rule, []string) {
		return rule.DateFormat("Y-m-d", layout), []string{"29/02/2024", "31/12/1999"}
	},
	func() (validation.Rule, []string) {
		return rule.DateFormat(layouts...), []string{"29/02/2024", "31/12/1999"}
	},
}

// The application's own function of that name takes any text.
var _ = own.DateFormat("Y-m-d")
