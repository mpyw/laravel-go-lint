// Command untrustedworker starts no application of package untrusted that stops the boot.
package main

import "example.com/app/app/untrusted"

func main() {
	for _, options := range untrusted.Clean {
		_ = options
	}
}
