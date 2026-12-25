// Command loosens is an application with a function whose middleware loosens nothing, which
// package beside declares.
package main

import "example.com/app/app/loosened/beside"

func main() { // want `^the Except of the middleware\.ValidateCSRFToken at example\.com/app/app/loosened/beside/beside\.go:21 has no effect, since the default one still runs without it: give it to m\.Replace instead$` `^the AllowSameSite of the middleware\.ValidateCSRFToken at example\.com/app/app/loosened/beside/beside\.go:24 has no effect, since the default one still runs without it: give it to m\.Replace instead$` `^the Except and AllowSameSite of the middleware\.ValidateCSRFToken at example\.com/app/app/loosened/beside/beside\.go:27 have no effect, since the default one still runs without it: give it to m\.Replace instead$` `^the Except of the middleware\.TrimStrings at example\.com/app/app/loosened/beside/beside\.go:31 has no effect, since the default one still runs without it: give it to app\.Replace instead$` `^the Except of the middleware\.ConvertEmptyStrings at example\.com/app/app/loosened/beside/beside\.go:45 has no effect, since the default one still runs without it: give it to m\.Replace instead$` `^the Except of the middleware\.ValidateCSRFToken at example\.com/app/app/loosened/beside/beside\.go:38 has no effect, since the default one still runs without it: join its settings with those of the other one after it in a single middleware\.ValidateCSRFToken, and give that to m\.Replace instead$`
	_ = beside.Cases
}
