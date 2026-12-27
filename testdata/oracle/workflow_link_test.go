package oracle_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"example.com/app/queue/expired"
)

// TestALinkThatHasExpiredResumesNothing makes the link of each case of package expired, and
// opens it a second later. One with a want must be refused, and each other must be accepted,
// where no run waits for it.
func TestALinkThatHasExpiredResumesNothing(t *testing.T) {
	for _, c := range expired.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("%d", line), func(t *testing.T) {
			client := laraveltest.New(t, laravel.Options{
				Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Workflows: []any{expired.Approval{}},
			})
			link, err := c(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			client.Travel(time.Second)
			response := client.PostJSON(link, 1)
			if refused, reported := response.Status == 403, len(wantsWithin(t, file, line)) > 0; refused != reported {
				t.Errorf("reported: %t, but the link gives a %d: %s", reported, response.Status, response.Body)
			}
		})
	}
}
