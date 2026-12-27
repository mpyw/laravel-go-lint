// Command statelessapp is an application with the options of package stateless.
package main

import "example.com/app/app/loosened/stateless"

func main() { // want `^the Except at example\.com/app/app/loosened/stateless/stateless\.go:22 has no effect, since the default middleware\.ValidateCSRFToken still runs: pass your middleware\.ValidateCSRFToken to m\.Replace$`
	_ = stateless.Off
}
