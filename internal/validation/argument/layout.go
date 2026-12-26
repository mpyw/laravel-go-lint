package argument

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/datelayout"
)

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
		if !datelayout.Plain(layout) {
			return ""
		}
		texts = append(texts, fmt.Sprintf("%#q", layout))
	}

	it := "it"
	if len(texts) > 1 {
		it = "them"
	}

	return fmt.Sprintf("rule.DateFormat accepts only the text %s, since Go finds no date or time in %s: write %[2]s with January 2, 2006 at 15:04:05, as in `2006-01-02`", strings.Join(texts, " or "), it)
}
