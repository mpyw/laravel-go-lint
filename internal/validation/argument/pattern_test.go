package argument

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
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
	rng := rand.New(rand.NewPCG(1, 2))
	never, may := 0, 0
	for range 20000 {
		pattern := patternAtRandom(rng, 3)
		at := slices.IndexFunc(texts, regexp.MustCompile(pattern).MatchString)
		if !patternMayMatch(pattern) {
			never++
			if at >= 0 {
				t.Errorf("%q matches %q, but patternMayMatch says that no text does", pattern, texts[at])
			}

			continue
		}
		may++
		if at < 0 && !strings.Contains(pattern, `\b`) && !strings.Contains(pattern, "(?m") {
			t.Errorf("%q matches no text of up to 5 characters, but patternMayMatch says that one may", pattern)
		}
	}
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

// patternAtRandom writes a pattern of that many leaves.
func patternAtRandom(rng *rand.Rand, leaves int) string {
	var pattern string
	if leaves == 1 {
		all := []string{"a", "/", "^", "$", "^", "$", ".", "[a/]", "", `\b`, "(?m:^)", "(?m:$)"}
		pattern = all[rng.IntN(len(all))]
	} else {
		first := 1 + rng.IntN(leaves-1)
		format := []string{"%s%s", "%s%s", "%s|%s"}[rng.IntN(3)]
		pattern = fmt.Sprintf(format, patternAtRandom(rng, first), patternAtRandom(rng, leaves-first))
	}

	return "(" + pattern + ")" + []string{"", "", "", "", "", "*", "+", "?"}[rng.IntN(8)]
}
