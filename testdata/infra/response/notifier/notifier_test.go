package main

import (
	"testing"

	"example.com/app/infra/response/chosen"
)

// The options of a test set its own client up, not the program's.
func TestNotify(t *testing.T) { t.Log(chosen.Options.HTTP != nil) }
