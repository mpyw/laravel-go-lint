// Command untrustedstart starts an application whose options package untrusted keeps.
package main

import "example.com/app/app/untrusted"

func main() { // want `"balancer" isn't an IP address or network, such as 10\.0\.0\.0/8(?<hint> \(m\.TrustedProxies at example\.com/app/app/untrusted/untrusted\.go:205\))$`
	untrusted.Start()
}
