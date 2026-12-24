// Package want reads the want comments of the fixtures, for the tests.
package want

import (
	"fmt"
	"regexp/syntax"
	"strings"
)

// hintGroup starts the group of a want that holds what an analyzer adds to the
// framework's words, as in `the words(?<hint> \(did you mean "title"\?\))$`.
const hintGroup = "(?<hint>"

// Hintless returns a want's pattern without its hint, and without a $ after it. What
// is left is the framework's words, and is compared whole, so a hint can't hide a word
// of them. The hint is the end of the pattern, and a literal text in parentheses, so that
// the analyzer's own test compares it whole too.
func Hintless(pattern string) (string, error) {
	at := strings.LastIndex(pattern, hintGroup)
	if at < 0 {
		return pattern, nil
	}
	hint, anchored := strings.CutSuffix(pattern[at:], "$")
	group, err := syntax.Parse(hint, syntax.Perl)
	if err != nil || !anchored {
		return "", fmt.Errorf("the want %q doesn't end with %s, a text, and )$", pattern, hintGroup)
	}
	// Only a group that nothing follows, of a literal text, has its text there.
	text := string(group.Sub[0].Rune)
	if !strings.HasPrefix(text, " (") || !strings.HasSuffix(text, ")") {
		return "", fmt.Errorf("the hint of the want %q isn't its end, or isn't a literal text in parentheses after a space", pattern)
	}

	return pattern[:at], nil
}
