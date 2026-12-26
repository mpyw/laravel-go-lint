package oracle_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"example.com/app/auth/ciphers"
	"example.com/app/auth/rounds"
)

// The cases of cryptsetting aren't an area of the oracle: hash and crypt return errors,
// which have no application.

// TestASettingThatHashOrCryptRefuses runs each case of packages rounds and ciphers. One with a want must
// return the error that it says, and one without must return none.
func TestASettingThatHashOrCryptRefuses(t *testing.T) {
	for _, run := range slices.Concat(rounds.Cases, ciphers.Ciphers, ciphers.Keys) {
		file, line := placeOf(run)
		t.Run(fmt.Sprintf("settings:%d", line), func(t *testing.T) {
			wants := wantsWithin(t, file, line)
			got := ""
			if err := run(); err != nil {
				_, got, _ = strings.Cut(err.Error(), ": ")
			}
			// The long password is refused with words of its own.
			if got == "The password may not be longer than 72 bytes." {
				got = ""
			}
			if len(wants) == 0 {
				if got != "" {
					t.Errorf("no analyzer reports the case, but it fails with %q", got)
				}
			} else if len(wants) != 1 || !matchesWhole(wants[0].String(), got) {
				t.Errorf("the case fails with %q, not with %q", got, wants)
			}
		})
	}
}
