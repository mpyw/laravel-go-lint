package want_test

import (
	"os"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/want"
)

// TestHintlessTakesOffAHintOnly gives Hintless wants with and without a hint, and
// wants whose group could hide a word of the framework's, which it must refuse.
func TestHintlessTakesOffAHintOnly(t *testing.T) {
	for pattern, words := range map[string]string{
		`no channel \(sms\)`:                    `no channel \(sms\)`,
		`no channel(?<hint> \(remove the &\))$`: `no channel`,
		`no (sms|mail)(?<hint> \(a\) \(b\?\))$`: `no (sms|mail)`,
		`no channel \(sms\)(?<hint> \(drop\))$`: `no channel \(sms\)`,
		`no channel(?<hint> \(remove the &\))`:  "",
		`no channel(?<hint> \(remove .*\))$`:    "",
		`no channel(?<hint> \(a\))( \(b\))$`:    "",
		`no channel(?<hint> \(a\)) and more$`:   "",
		`no channel(?<hint> \(a\))|no mail$`:    "",
		`no (channel(?<hint> \(a\)))$`:          "",
		`no channel(?<hint> or mail \(a\))$`:    "",
		`no channel(?<hint> \(a\) or mail)$`:    "",
		`no channel(?<hint>\(a\))$`:             "",
		`no channel(?<hint> \(a\)$`:             "",
		`no channel(?<hint>)$`:                  "",
		`no channel(?<hint> \(a\))?$`:           "",
	} {
		got, err := want.Hintless(pattern)
		if got != words || (err == nil) != (words != "") {
			t.Errorf("Hintless(%q) = %q, %v, want %q", pattern, got, err, words)
		}
	}
}

// TestTheOracleTakesOffHintsTheSameWay holds the oracle's Hintless to this one. The
// oracle is in another module, which can't import it.
func TestTheOracleTakesOffHintsTheSameWay(t *testing.T) {
	var sources []string
	for _, path := range []string{"want.go", "../../testdata/oracle/hint_test.go"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, source, _ := strings.Cut(string(b), "\nimport ")
		sources = append(sources, source)
	}
	if sources[0] != sources[1] {
		t.Error("testdata/oracle/hint_test.go isn't a copy of internal/want/want.go")
	}
}
