package oracle_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"example.com/app/json/encode"
)

// TestAJobThatCantEncodeFails runs each case of package encode on an application that
// lists its jobs. One with a want must fail as the queue encodes the job or the
// callback, at a type and for a reason that the want names. The words of
// encoding/json/v2 around these differ from run to run, so jsontype reports it in
// words of ours, and the cases aren't an area of the oracle. A case without a want
// must run.
func TestAJobThatCantEncodeFails(t *testing.T) {
	encoding := regexp.MustCompile(`^queue: the (job|callback) \S+ couldn't be encoded: `)
	for _, c := range encode.Dispatches {
		file, line := placeOf(c.Run)
		t.Run(fmt.Sprintf("Dispatches:%d", line), func(t *testing.T) {
			wants := wantsAt(t, file, line)
			err := runQueued(c.Known, c.Run)
			if len(wants) == 0 {
				if err != nil {
					t.Errorf("no analyzer reports the dispatch, but it fails with %q", err)
				}
				return
			}
			refused, ok := errors.AsType[*json.SemanticError](err)
			if !ok || !encoding.MatchString(err.Error()) {
				t.Fatalf("an analyzer reports the dispatch, but it gives %v", err)
			}
			want := wants[0].String()
			if callback := strings.HasPrefix(err.Error(), "queue: the callback"); callback != strings.Contains(want, "the callback") {
				t.Errorf("the queue fails with %q, but the want is %s", err, want)
			}
			// A want on a field names its type, and one on the job itself the job's. The
			// reason is whole in parentheses.
			reason := ""
			if refused.Err != nil && refused.Err.Error() != "no default representation" {
				reason = refused.Err.Error()
			}
			if !strings.Contains(want, regexp.QuoteMeta(refused.GoType.String())) || reason != "" && !strings.Contains(want, regexp.QuoteMeta(" ("+reason+")")) {
				t.Errorf("json/v2 refuses %s for %v, but the want is %s", refused.GoType, refused.Err, want)
			}
		})
	}
}
