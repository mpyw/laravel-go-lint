// Package decimal holds the cases of the texts that are read as a decimal number.
package decimal

import (
	"strings"

	"go.laravel.com/numeric"
)

const thousand = "1,000"

// A Table has a method with the name of the framework's function.
type Table struct{}

// MustParse takes anything.
func (Table) MustParse(string) {}

func parse(text string) error {
	_, err := numeric.Parse(text)

	return err
}

func texts() string { return "12.50" }

// Texts are the calls that read a text.
var Texts = []func() error{
	func() error {
		numeric.MustParse("1,000.00") // want `"1,000\.00" isn't a decimal number, such as 19\.99`
		return nil
	},
	func() error {
		numeric.MustParse("$19.99") // want `"\$19\.99" isn't a decimal number, such as 19\.99`
		return nil
	},
	func() error {
		numeric.MustParse(" 1") // want `" 1" isn't a decimal number, such as 19\.99`
		return nil
	},
	func() error {
		numeric.MustParse("1_000") // want `"1_000" isn't a decimal number, such as 19\.99`
		return nil
	},
	func() error {
		numeric.MustParse("") // want `"" isn't a decimal number, such as 19\.99`
		return nil
	},
	func() error {
		numeric.MustParse(thousand + ".50") // want `"1,000\.50" isn't a decimal number, such as 19\.99`
		return nil
	},
	func() error {
		numeric.MustParse("1e1001") // want `"1e1001" isn't a decimal number, such as 19\.99`
		return nil
	},
	func() error {
		_, err := numeric.Parse("19.99 EUR") // want `"19\.99 EUR" isn't a decimal number, such as 19\.99`
		return err
	},

	// The framework reads these.
	func() error {
		numeric.MustParse("19.99")
		numeric.MustParse("-.5")
		numeric.MustParse("+1.")
		numeric.MustParse("1.5e3")
		numeric.MustParse(texts())
		Table{}.MustParse(thousand)
		return nil
	},
	func() error {
		_, err := numeric.Parse(strings.ReplaceAll(thousand, ",", ""))
		return err
	},
	func() error { return parse("1") },
}

// unsure has mistakes that aren't seen: the text is no constant where it is read.
func unsure() {
	_ = parse(thousand)
	numeric.MustParse(strings.TrimSpace(thousand))
	read := numeric.MustParse
	read(thousand)
}

var _ = unsure
