package feature_test

import (
	"testing"

	"example.com/app/auth/skeleton/right/tests"
)

func TestTheWelcomePage(t *testing.T) {
	tests.New(t).Get("/").AssertOK()
}
