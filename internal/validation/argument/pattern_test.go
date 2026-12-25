package argument

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/random"
)

// TestPatternMayMatchAgreesWithRegexp compares patternMayMatch with regexp, on
// patterns made at random and every short text. When it says that no text matches
// a pattern, none may. When it says that one may, some text must, unless the
// pattern has a check that depends on the characters around a place.
func TestPatternMayMatchAgreesWithRegexp(t *testing.T) {
	// At most three parts of a pattern take a character, and a match needs one
	// for each at most. A text of five has room for that and one more on each
	// side.
	texts := patternTexts("a/", 5)
	never, may := 0, 0
	patterns := patternsOf(3)
	random.Check(t, 20000, func(t *rapid.T) {
		pattern := patterns.Draw(t, "pattern")
		at := slices.IndexFunc(texts, regexp.MustCompile(pattern).MatchString)
		if !patternMayMatch(pattern) {
			never++
			if at >= 0 {
				t.Errorf("%q matches %q, but patternMayMatch says that no text does", pattern, texts[at])
			}

			return
		}
		may++
		if at < 0 && !strings.Contains(pattern, `\b`) && !strings.Contains(pattern, "(?m") {
			t.Errorf("%q matches no text of up to 5 characters, but patternMayMatch says that one may", pattern)
		}
	})
	t.Logf("%d patterns that no text matches, and %d that one may", never, may)
	if never < 300 || may < 300 {
		t.Errorf("only %d patterns that no text matches, and %d that one may", never, may)
	}
}

// TestPatternMayMatchReadsRepeats holds patternMayMatch to the counted repeats,
// which Simplify writes out.
func TestPatternMayMatchReadsRepeats(t *testing.T) {
	for pattern, want := range map[string]bool{
		"^a{2,3}$":       true,
		"(?:^a){0,2}":    true,
		"(?:^){3}a":      true,
		"/{0}^a$/{0}":    true,
		"/{1}^a":         false,
		"(?:^a){2}":      false,
		"(?:a$){2,}":     false,
		"(?:a|^/){2}^/$": false,
	} {
		if got := patternMayMatch(pattern); got != want {
			t.Errorf("patternMayMatch(%q) is %t, want %t", pattern, got, want)
		}
	}
}

// patternTexts returns every text of the letters, up to a length.
func patternTexts(letters string, length int) []string {
	texts, last := []string{""}, []string{""}
	for range length {
		var longer []string
		for _, text := range last {
			for _, letter := range letters {
				longer = append(longer, text+string(letter))
			}
		}
		texts, last = append(texts, longer...), longer
	}

	return texts
}

// patternsOf gives patterns of that many leaves.
func patternsOf(leaves int) *rapid.Generator[string] {
	repeats := rapid.SampledFrom([]string{"", "", "", "", "", "*", "+", "?"})

	return rapid.Custom(func(t *rapid.T) string {
		var pattern string
		if leaves == 1 {
			pattern = rapid.SampledFrom([]string{"a", "/", "^", "$", "^", "$", ".", "[a/]", "", `\b`, "(?m:^)", "(?m:$)"}).Draw(t, "leaf")
		} else {
			first := rapid.IntRange(1, leaves-1).Draw(t, "first")
			format := rapid.SampledFrom([]string{"%s%s", "%s%s", "%s|%s"}).Draw(t, "format")
			pattern = fmt.Sprintf(format, patternsOf(first).Draw(t, "left"), patternsOf(leaves-first).Draw(t, "right"))
		}

		return "(" + pattern + ")" + repeats.Draw(t, "repeat")
	})
}
