package argument

import (
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/random"
)

// layoutElements are the elements that time finds in a layout (nextStdChunk in
// its format.go).
var layoutElements = []string{
	"January", "Jan", "1", "01", "Monday", "Mon", "2", "_2", "02", "__2", "002", "15", "3", "03", "4", "04", "5", "05", "2006", "06", "PM", "pm", "MST",
	"Z0700", "Z070000", "Z07", "Z07:00", "Z07:00:00", "-0700", "-070000", "-07", "-07:00", "-07:00:00", ".0", ".000", ",000", ".9", ".999", ",999",
}

// TestTheProbeWritesNoElementAsItself holds layoutProbe to what Layouts needs:
// it writes each element as a text that differs from the element at a place that
// both have.
func TestTheProbeWritesNoElementAsItself(t *testing.T) {
	for _, element := range layoutElements {
		got := layoutProbe.Format(element)
		if strings.HasPrefix(got, element) || strings.HasPrefix(element, got) {
			t.Errorf("the probe writes %q as %q", element, got)
		}
	}
}

// TestALayoutWithoutAnElementReadsItselfAlone compares the probe with time, on
// layouts made at random of elements, parts of them, and other text. A layout
// that the probe gives back is given back by another time too, and Parse reads
// it by itself. One that the probe doesn't give back, another time doesn't.
func TestALayoutWithoutAnElementReadsItselfAlone(t *testing.T) {
	other := time.Date(1999, time.December, 31, 11, 59, 58, 876543210, time.UTC)
	parts := append([]string{"Y", "-", "m", "d", "/", " ", ":", "T", "J", "Ja", "Mo", "P", "0", "00", "_", "7", "8", "9", ".", "Janus", "%"}, layoutElements...)
	alone, read := 0, 0
	random.Check(t, 20000, func(t *rapid.T) {
		layout := strings.Join(rapid.SliceOfN(rapid.SampledFrom(parts), 1, 4).Draw(t, "parts"), "")
		again := other.Format(layout) == layout
		if layoutProbe.Format(layout) != layout {
			read++
			if again {
				t.Errorf("another time gives %q as it is, but the probe doesn't", layout)
			}

			return
		}
		alone++
		if !again {
			t.Errorf("another time doesn't give %q as it is, but the probe does", layout)
		}
		if _, err := time.Parse(layout, layout); err != nil {
			t.Errorf("Parse doesn't read %q by itself: %v", layout, err)
		}
	})
	t.Logf("%d layouts without an element, and %d with one", alone, read)
	if alone < 500 || read < 500 {
		t.Errorf("only %d layouts without an element, and %d with one", alone, read)
	}
}
