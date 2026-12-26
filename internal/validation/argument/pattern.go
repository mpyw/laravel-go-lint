package argument

import (
	"fmt"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
)

// patternLookarounds are how each of the groups that Go refuses starts.
var patternLookarounds = []string{"(?=", "(?!", "(?<=", "(?<!"}

// patternBackreference matches what Go says that it refuses at one.
var patternBackreference = regexp.MustCompile(`^\\[1-9]$`)

// PatternHint says what to write in place of a pattern that PHP takes and Go doesn't, when
// the first thing that Go refuses in pattern is a lookaround or a backreference, and is empty
// otherwise. In a class, such as [\1], PHP reads the number of a character.
func PatternHint(pattern string) string {
	_, err := syntax.Parse(pattern, syntax.Perl)
	refused, ok := err.(*syntax.Error)
	switch {
	case !ok:
		return ""
	case slices.ContainsFunc(patternLookarounds, func(start string) bool { return strings.HasPrefix(refused.Expr, start) }):
		return "Go has no lookarounds: check this with a rule.Func"
	case patternBackreference.MatchString(refused.Expr) && !strings.Contains(pattern, "["):
		return "Go has no backreferences: check this with a rule.Func"
	}

	return ""
}

// Pattern returns our words for rule.Regex or rule.NotRegex, by its name, given
// a pattern that compiles and that no text matches, or "" when one may. Regex
// then fails for every value, and NotRegex passes every text
// (validation/rule/text.go:280, validation/rule/format.go:246).
func Pattern(name, pattern string) string {
	if patternMayMatch(pattern) {
		return ""
	}
	what := "fails for every value"
	if name == "NotRegex" {
		what = "passes every text"
	}
	if fix := patternWithoutDelimiters(pattern); fix != "" {
		return fmt.Sprintf("rule.%s %s, since Go reads the %s around %#q as characters: write %#q", name, what, pattern[:1], pattern, fix)
	}

	return fmt.Sprintf("rule.%s %s, since no text matches %#q, which needs a character before the start or after the end of the text", name, what, pattern)
}

// patternDiffers and patternDiffersInUnicode match a pattern with a part that
// PHP reads in another way than Go, always and under the flag u. \v is any
// vertical space in PHP and one character in Go, and {,2} is a repeat in newer
// versions of PHP and text in Go. Under u, PHP's \w, \d, \s, \b, and classes such
// as [:alpha:] know every script, and Go's know ASCII. An escape is read whole, so
// that the w of \\w isn't one.
var (
	patternDiffers          = regexp.MustCompile(`(?s)^(?:[^\\]|\\.)*(?:\\v|\{,)`)
	patternDiffersInUnicode = regexp.MustCompile(`(?s)^(?:[^\\]|\\.)*(?:\\[bBdDsSwW]|\[:)`)
)

// patternWithoutDelimiters returns the Go pattern for one written as PHP writes
// it, such as "/^a$/i", or "" when pattern isn't one, or its Go pattern isn't
// known to work, or to mean the same. A delimiter is one that Go reads as the
// character itself, so that the start of a Go pattern isn't taken for one.
func patternWithoutDelimiters(pattern string) string {
	end := strings.LastIndex(pattern, pattern[:1])
	if end == 0 || !strings.Contains("/#~@%!", pattern[:1]) {
		return ""
	}
	inner, flags, unicode := pattern[1:end], pattern[end+1:], false
	if strings.Contains(flags, "u") {
		// Go always reads characters, not bytes, and folds the case of each.
		flags, unicode = strings.ReplaceAll(flags, "u", ""), true
	}
	if strings.Trim(flags, "imsU") != "" || patternDiffers.MatchString(inner) || unicode && patternDiffersInUnicode.MatchString(inner) {
		return ""
	}
	if flags != "" {
		inner = "(?" + flags + ")" + inner
	}
	if !patternMayMatch(inner) {
		return ""
	}

	return inner
}

// patternPlaces is a set of places in a text, told apart by whether there is
// text on each side.
type patternPlaces uint8

const (
	patternAlone  patternPlaces = 1 << iota // none, as in an empty text
	patternStart                            // text after the place only
	patternEnd                              // text before the place only
	patternInside                           // text on both sides

	patternAnywhere = patternAlone | patternStart | patternEnd | patternInside
)

// patternMayMatch reports whether pattern compiles, and may match a text.
func patternMayMatch(pattern string) bool {
	re, err := syntax.Parse(pattern, syntax.Perl)

	return err == nil && patternEnds(re.Simplify(), patternAnywhere) != 0
}

// patternEnds returns the places where a match of re that starts at one of from
// may end, for a shortest match: one that leaves out each part that it may, and
// repeats none. A pattern that a text matches has one, since a ^ or a $ that
// holds still does with less text around it. So no text matches a pattern that
// ends nowhere. It takes a check that depends on the characters around a place
// to hold, so it may give a place where no match ends. Simplify has left re
// without an OpRepeat.
func patternEnds(re *syntax.Regexp, from patternPlaces) patternPlaces {
	switch re.Op {
	case syntax.OpBeginText:
		return from & (patternAlone | patternStart)
	case syntax.OpEndText:
		return from & (patternAlone | patternEnd)
	case syntax.OpLiteral, syntax.OpCharClass, syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		if from&(patternStart|patternInside) == 0 {
			return 0
		}

		return patternEnd | patternInside
	case syntax.OpCapture, syntax.OpPlus:
		return patternEnds(re.Sub[0], from)
	case syntax.OpConcat:
		for _, sub := range re.Sub {
			from = patternEnds(sub, from)
		}

		return from
	case syntax.OpAlternate:
		var ends patternPlaces
		for _, sub := range re.Sub {
			ends |= patternEnds(sub, from)
		}

		return ends
	}

	// The others take no text in a shortest match: a part under * or ?, the empty
	// pattern, and a check of the characters around the place, such as \b and the
	// ^ of (?m).
	return from
}
