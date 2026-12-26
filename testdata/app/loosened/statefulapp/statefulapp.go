// Command statefulapp is an application with the options of package stateful.
package main

import "example.com/app/app/loosened/stateful"

func main() { // want `^the Except at example\.com/app/app/loosened/stateful/stateful\.go:37 has no effect, since the default middleware\.ValidateCSRFToken still runs: pass your middleware\.ValidateCSRFToken to m\.Replace$` `^the Except at example\.com/app/app/loosened/stateful/stateful\.go:42 has no effect, since the default middleware\.TrimStrings still runs: pass your middleware\.TrimStrings to m\.Replace$`
	_ = stateful.Appended
}
