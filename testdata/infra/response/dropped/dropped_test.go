package dropped

import (
	"context"

	"go.laravel.com/httpclient"
)

// A test asks its fake what was sent.
func sends(ctx context.Context) error {
	_, err := httpclient.New(httpclient.Options{}).Post(ctx, "https://example.com")

	return err
}
