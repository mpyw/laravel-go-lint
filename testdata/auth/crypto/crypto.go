// Package crypto gives hash and crypt constant settings, some of which they refuse.
package crypto

import (
	"os"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/hash"
)

// The keys of 32, 16, and 5 bytes.
const (
	key32 = "base64:MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	key16 = "base64:MDEyMzQ1Njc4OWFiY2RlZg=="
	short = "base64:c2hvcnQ="
)

// Rounds hashes with costs.
var Rounds = []func() error{
	func() error {
		_, err := hash.Hasher{Rounds: 2}.Make("secret") // want `crypto/bcrypt: cost 2 is outside allowed inclusive range 4\.\.31`
		return err
	},
	func() error {
		_, err := (hash.Hasher{32}).Make("secret") // want `crypto/bcrypt: cost 32 is outside allowed inclusive range 4\.\.31`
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
	// A longer password is refused before the rounds are read.
	func() error {
		_, err := hash.Hasher{Rounds: 2}.Make("0123456789012345678901234567890123456789012345678901234567890123456789012")
		return err
	},
	// Only a call of Make reads the rounds.
	func() error {
		hash.Hasher{Rounds: 2}.CheckLogin("secret", "")
		return nil
	},
}

// Ciphers parses names.
var Ciphers = []func() error{
	func() error {
		_, err := crypt.ParseCipher("aes-256-ctr") // want `the cipher "aes-256-ctr" isn't supported; supported ciphers are aes-128-cbc, aes-256-cbc, aes-128-gcm, and aes-256-gcm`
		return err
	},
	func() error {
		const name = "AES-192-CBC"
		_, err := crypt.ParseCipher(name) // want `the cipher "AES-192-CBC" isn't supported; supported ciphers are aes-128-cbc, aes-256-cbc, aes-128-gcm, and aes-256-gcm`
		return err
	},
	func() error {
		_, err := crypt.ParseCipher("AES-256-GCM")
		return err
	},
}

// Keys makes encrypters.
var Keys = []func() error{
	func() error {
		_, err := crypt.New(short, crypt.AES256CBC) // want "the application encryption key is 5 bytes, but AES-256-CBC needs 32; run `go run \\. key:generate --force` to replace it(?<hint> \\(this is the key of the call, not APP_KEY\\))$"
		return err
	},
	func() error {
		_, err := crypt.New(key16, crypt.AES256GCM) // want "the application encryption key is 16 bytes, but AES-256-GCM needs 32; run `go run \\. key:generate --force` to replace it(?<hint> \\(this is the key of the call, not APP_KEY\\))$"
		return err
	},
	func() error {
		_, err := crypt.New("0123456789abcdef0123456789abcdef", crypt.AES128CBC) // want "the application encryption key is 32 bytes, but AES-128-CBC needs 16; run `go run \\. key:generate --force` to replace it(?<hint> \\(this is the key of the call, not APP_KEY\\))$"
		return err
	},
	func() error {
		_, err := crypt.New("", crypt.AES256CBC) // want "no application encryption key has been specified; run `go run \\. key:generate` to create one(?<hint> \\(this is the key of the call, not APP_KEY\\))$"
		return err
	},
	func() error {
		_, err := crypt.New("base64:***", crypt.AES256CBC) // want `the application encryption key isn't valid base64(?<hint> \(this is the key of the call, not APP_KEY\))$`
		return err
	},
	func() error {
		var cipher crypt.Cipher
		_, err := crypt.New("base64:***", cipher) // want `the application encryption key isn't valid base64(?<hint> \(this is the key of the call, not APP_KEY\))$`
		return err
	},
	func() error {
		_, err := crypt.New(key32, crypt.AES256CBC, key32, short) // want `key 2 of APP_PREVIOUS_KEYS isn't a valid AES-256-CBC key; list previous keys as they were set in APP_KEY, with their base64: prefix(?<hint> \(this is a key of the call, not of APP_PREVIOUS_KEYS\))$`
		return err
	},
	func() error {
		_, err := crypt.New(key16, crypt.AES128GCM, "") // want `key 1 of APP_PREVIOUS_KEYS isn't a valid AES-128-GCM key; list previous keys as they were set in APP_KEY, with their base64: prefix(?<hint> \(this is a key of the call, not of APP_PREVIOUS_KEYS\))$`
		return err
	},
	func() error {
		_, err := crypt.New(key32, crypt.AES256CBC, "base64:***") // want `key 1 of APP_PREVIOUS_KEYS isn't a valid AES-256-CBC key; list previous keys as they were set in APP_KEY, with their base64: prefix(?<hint> \(this is a key of the call, not of APP_PREVIOUS_KEYS\))$`
		return err
	},
	func() error {
		_, err := crypt.New(key32, crypt.AES256CBC, key32)
		return err
	},
	func() error {
		_, err := crypt.New("0123456789abcdef", crypt.AES128CBC)
		return err
	},
}

// Unsure have settings that aren't seen, which the analyzer is silent on.
func Unsure(cipher crypt.Cipher, previous []string, rounds int) {
	key := os.Getenv("APP_KEY")
	_, _ = crypt.New(key, crypt.AES256CBC, short)
	_, _ = crypt.New(short, cipher)
	_, _ = crypt.New(key32, cipher, short)
	_, _ = crypt.New(key32, crypt.AES256CBC, previous...)
	_, _ = crypt.New(key32, crypt.AES256CBC, key, short)
	_, _ = crypt.New(key32, crypt.Cipher(9))
	_, _ = crypt.ParseCipher(strings.ToLower(key))
	// A key in the place of the name isn't shown.
	_, _ = crypt.ParseCipher(key32)
	_, _ = crypt.ParseCipher("0123456789abcdef")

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
	first, second := pair()
	_, _ = first.Make("secret")
	_, _ = second.Make("secret")
}

var shared = hash.Hasher{Rounds: 2}

func configure(h *hash.Hasher) { h.Rounds = 12 }

func pair() (hash.Hasher, hash.Hasher) { return hash.Hasher{}, hash.Hasher{} }
