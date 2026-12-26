package feature_test

import (
	"testing"

	"example.com/app/auth/skeleton/mistaken/tests"
)

func TestTheWelcomePage(t *testing.T) {
	tests.New(t).Get("/").AssertOK()
}
