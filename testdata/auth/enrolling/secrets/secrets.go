// Package secrets has the methods for two-factor authentication that a user type embeds.
package secrets

import "go.laravel.com/auth"

// Secrets are the credentials of a user.
type Secrets struct{ Credentials *auth.TwoFactorCredentials }

// TwoFactorCredentials gives them.
func (s *Secrets) TwoFactorCredentials() *auth.TwoFactorCredentials { return s.Credentials }

// TwoFactorAccount is the user's name.
func (s *Secrets) TwoFactorAccount() string { return "ada" }
