// Package rounds gives a hash.Hasher constant rounds, some of which bcrypt doesn't take.
package rounds

import "go.laravel.com/hash"

// Cases hash with costs.
var Cases = []func() error{
	func() error {
		_, err := hash.Hasher{Rounds: 2}.Make("secret") // want `crypto/bcrypt: cost 2 is outside allowed inclusive range 4\.\.31`
		return err
	},
	func() error {
		_, err := (hash.Hasher{"", 32, 0, 0, 0}).Make("secret") // want `crypto/bcrypt: cost 32 is outside allowed inclusive range 4\.\.31`
		return err
	},
	func() error {
		h := hash.Hasher{Rounds: -1}
		_, err := h.Make("secret") // want `crypto/bcrypt: cost -1 is outside allowed inclusive range 4\.\.31`
		return err
	},
	func() error {
		var h = hash.Hasher{Rounds: 40}
		h.NeedsRehash("")
		_, err := h.Make("secret") // want `crypto/bcrypt: cost 40 is outside allowed inclusive range 4\.\.31`
		return err
	},
	func() error {
		_, err := hash.Hasher{Rounds: 4}.Make("secret")
		return err
	},
	func() error {
		_, err := hash.Hasher{}.Make("secret")
		return err
	},
	func() error {
		_, err := hash.Hasher{Rounds: 0}.Make("secret")
		return err
	},
	// Code may compare a constant with the rounds that bcrypt takes.
	func() error {
		hasher := hash.Hasher{}
		if few >= hash.MinRounds {
			hasher = hash.Hasher{Rounds: few}
		}
		_, err := hasher.Make("secret")
		return err
	},
	func() error {
		if few < hash.MinRounds {
			return nil
		}
		_, err := hash.Hasher{Rounds: few}.Make("secret")
		return err
	},
	func() error {
		_, err := hash.Hasher{Driver: hash.Bcrypt, Rounds: 3}.Make("secret") // want `crypto/bcrypt: cost 3 is outside allowed inclusive range 4\.\.31`
		return err
	},
	func() error {
		_, err := hash.Hasher{Rounds: 3, Driver: "bcrypt"}.Make("secret") // want `crypto/bcrypt: cost 3 is outside allowed inclusive range 4\.\.31`
		return err
	},
	// Argon2 has no rounds.
	func() error {
		_, err := hash.Hasher{Driver: hash.Argon2id, Rounds: 2}.Make("secret")
		return err
	},
	func() error {
		_, err := hash.Hasher{Driver: "argon", Rounds: 2}.Make("secret")
		return err
	},
	func() error {
		_, err := hash.Hasher{"argon2id", 32, 64, 1, 1}.Make("secret")
		return err
	},
	// Only a call of Make reads the rounds.
	func() error {
		hash.Hasher{Rounds: 2}.CheckLogin("secret", "")
		return nil
	},
}

// Unsure have rounds that aren't seen, which the analyzer is silent on.
func Unsure(rounds int, driver hash.Driver) {
	_, _ = hash.Hasher{Rounds: rounds}.Make("secret")
	changed := hash.Hasher{Rounds: 2}
	changed.Rounds = 12
	_, _ = changed.Make("secret")
	raised := hash.Hasher{Rounds: 2}
	raised.Rounds++
	_, _ = raised.Make("secret")
	pointed := hash.Hasher{Rounds: 2}
	configure(&pointed)
	_, _ = pointed.Make("secret")
	_, _ = shared.Make("secret")
	_, _ = built().Make("secret")
	_, _ = hash.Hasher{Driver: driver, Rounds: 2}.Make("secret")
	_, _ = hash.Hasher{Driver: chosen, Rounds: 2}.Make("secret")
	_, _ = hash.Hasher{Driver: hash.Driver("bcrypt"), Rounds: 2}.Make("secret")
	first, second := pair()
	_, _ = first.Make("secret")
	_, _ = second.Make("secret")
}

// few and chosen are constants that another build may have other values of.
const (
	few    = 2
	chosen = hash.Bcrypt
)

var shared = hash.Hasher{Rounds: 2}

func configure(h *hash.Hasher) { h.Rounds = 12 }

func pair() (hash.Hasher, hash.Hasher) { return hash.Hasher{}, hash.Hasher{} }

func built() hash.Hasher { return hash.Hasher{Rounds: 2} }
