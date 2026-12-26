// Command loosens is an application with a function whose middleware loosens nothing, which
// package beside declares.
package main

import "example.com/app/app/loosened/beside"

func main() { // want `^the Except at example\.com/app/app/loosened/beside/beside\.go:21 has no effect, since the default middleware\.ValidateCSRFToken still runs: pass your middleware\.ValidateCSRFToken to m\.Replace$` `^the AllowSameSite at example\.com/app/app/loosened/beside/beside\.go:24 has no effect, since the default middleware\.ValidateCSRFToken still runs: pass your middleware\.ValidateCSRFToken to m\.Replace$` `^the Except and AllowSameSite settings at example\.com/app/app/loosened/beside/beside\.go:27 have no effect, since the default middleware\.ValidateCSRFToken still runs: pass your middleware\.ValidateCSRFToken to m\.Replace$` `^the Except at example\.com/app/app/loosened/beside/beside\.go:31 has no effect, since the default middleware\.TrimStrings still runs: pass your middleware\.TrimStrings to app\.Replace$` `^the Except at example\.com/app/app/loosened/beside/beside\.go:45 has no effect, since the default middleware\.ConvertEmptyStrings still runs: pass your middleware\.ConvertEmptyStrings to m\.Replace$` `^the Except at example\.com/app/app/loosened/beside/beside\.go:38 has no effect, since the default middleware\.ValidateCSRFToken still runs: put all settings in one middleware\.ValidateCSRFToken, and pass it to m\.Replace$`
	_ = beside.Cases
}
