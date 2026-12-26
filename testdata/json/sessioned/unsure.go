package sessioned

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/session"
)

// Unsure are writes that may be encoded, or whose mistake isn't read.
func Unsure(ctx context.Context, s *session.Session, value any) {
	s.Put("a", value)
	put := s.Put
	put("a", time.Second)
	_, _ = crypt.Encrypt(ctx, value)
}
