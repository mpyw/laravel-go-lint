// Command customized imports options that set the client of the application up, so no write
// with that client has a report.
package main

import (
	"example.com/app/infra/response/chosen"
	"example.com/app/infra/response/sent"
)

func main() {
	_ = chosen.Options
	_ = sent.Cases
}
