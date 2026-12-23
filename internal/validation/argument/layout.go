package argument

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
	"time"
)

// layoutProbe is a time that no element of a layout writes as the element
// itself, or as more or less of it: "January" gives "February", "2" gives "9",
// and "Z07:00" gives "+01:00". So a layout with an element never gives itself:
// the first one starts at the same place in both, and differs there. A layout
// without one always does. time.Parse and Format find the elements with one
// function. TestTheProbeWritesNoElementAsItself holds it to every element.
var layoutProbe = time.Date(2019, time.February, 9, 8, 9, 7, 123456789, time.FixedZone("XXX", 60*60))

// Layouts returns our words for call, a rule.DateFormat, when it accepts no
// text but its layouts, or "" when it isn't known to. The rule accepts a text
// that time.Parse reads by a layout, and that the layout then gives back
// (validation/rule/date.go:63). When Go finds no element in a layout, such as
// 2006 or 01, that is the layout alone.
//
// A layout beside one with an element isn't reported. It may be there to accept
// a word, such as "unknown".
func Layouts(info *types.Info, call *ast.CallExpr) string {
	if len(call.Args) == 0 {
		return ""
	}
	var texts []string
	for _, arg := range call.Args {
		value := info.Types[arg].Value
		if value == nil {
			return ""
		}
		layout := constant.StringVal(value)
		if layoutProbe.Format(layout) != layout {
			return ""
		}
		texts = append(texts, fmt.Sprintf("%#q", layout))
	}

	return fmt.Sprintf("rule.DateFormat accepts only the text %s: write the layout as Go does, with January 2, 2006 at 15:04:05, such as `2006-01-02`", strings.Join(texts, " or "))
}
