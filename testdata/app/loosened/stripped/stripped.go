// Command stripped is an application with a package that takes a default middleware out.
package main

import "example.com/app/app/loosened/appended"

func main() { // want `the Except at example\.com/app/app/loosened/appended/appended\.go:17 has no effect, since the default middleware\.ValidateCSRFToken still runs: pass your middleware\.ValidateCSRFToken to m\.Replace`
	_ = appended.Options
}
