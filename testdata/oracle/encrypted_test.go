package oracle_test

import (
	"context"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"

	"example.com/app/model/encrypted"
)

// TestNoValueEqualsAnEncryptedColumn runs each case of package encrypted on a row
// with the tokens "secret" and the hash "h", which modelcolumn reports in words of
// ours, since the framework says nothing. One with a report must not give what a
// database that compares values gives, and one without must.
func TestNoValueEqualsAnEncryptedColumn(t *testing.T) {
	encrypter, err := crypt.New(crypt.GenerateKey(crypt.AES256CBC), crypt.AES256CBC)
	if err != nil {
		t.Fatal(err)
	}
	for name, cases := range map[string][]encrypted.Case{"Cases": encrypted.Cases, "Clean": encrypted.Clean} {
		for i, c := range cases {
			file, line := placeOf(c.Run)
			reported := len(wantsWithin(t, file, line)) > 0
			if reported != (name == "Cases") {
				t.Errorf("%s[%d] has a want: %t", name, i, reported)
			}
			conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
			if err != nil {
				t.Fatal(err)
			}
			ctx := conn.WithEncrypter(encrypter).Context(context.Background())
			if _, err := conn.Exec(ctx, "create table encrypted_users (id integer primary key, github_token text unique, recovery text, hash text)"); err != nil {
				t.Fatal(err)
			}
			recovery := crypt.NewEncrypted("secret")
			if err := model.Create(ctx, &encrypted.User{Token: crypt.NewEncrypted("secret"), Recovery: &recovery, Hash: "h"}); err != nil {
				t.Fatal(err)
			}
			got, err := c.Run(ctx)
			if err != nil {
				t.Fatalf("%s[%d]: %v", name, i, err)
			}
			if wrong := got != c.Right; wrong != reported {
				t.Errorf("%s[%d] gives %d, a database that compares values %d, and has a want: %t", name, i, got, c.Right, reported)
			}
			if err := conn.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}
