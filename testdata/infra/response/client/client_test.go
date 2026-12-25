package main

import (
	"testing"

	"example.com/app/infra/response/kit"
)

// The application of a test isn't the program's.
func TestMain(*testing.M) { _ = kit.Options }
