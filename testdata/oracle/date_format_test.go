package oracle_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"

	"example.com/app/infra/dates"
)

// TestADateInAFormatOfPHPWritesTheFormat formats a date with each case of package
// dates, which dateformat reports in words of ours, since the framework says nothing.
// A case with a want must give its layout.
func TestADateInAFormatOfPHPWritesTheFormat(t *testing.T) {
	day := date.Date{Year: 2026, Month: 12, Day: 26}
	for _, c := range dates.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("dates:%d", line), func(t *testing.T) {
			text, layout := c(day)
			if (text == layout) != (len(wantsWithin(t, file, line)) > 0) {
				t.Errorf("the layout %q gives %q", layout, text)
			}
		})
	}
}
