package oracle_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/database/widened"
	"example.com/app/model/models"
)

// TestAnOrBesideARelationshipKeyReachesOtherParents asks for the posts of user 1 with
// each case of package widened, which dbquery reports in words of ours, since the
// framework says nothing. A case with a want must give a post of user 2, and a
// grouped one must not. widened.Unsure isn't here.
func TestAnOrBesideARelationshipKeyReachesOtherParents(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := conn.Context(context.Background())
	for _, statement := range []string{
		"create table posts (id integer primary key, user_id integer, title text, votes integer, options text)",
		"create table comments (id integer primary key, post_id integer, body text)",
		"insert into posts values (1, 1, 'Mine', 1, ''), (2, 1, 'Mine', 500, ''), (3, 2, 'Hello', 500, 'Hello'), (4, 2, 'Hello', 500, 'Hello')",
		"insert into comments values (1, 1, 'Hello'), (2, 2, 'Hello'), (3, 3, 'Hello')",
	} {
		if _, err := conn.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	user := &models.User{ID: 1, Name: "Ann", Email: "ann@example.com"}
	for _, group := range []struct {
		name  string
		cases []widened.Case
		leaks bool
	}{{"Cases", widened.Cases, true}, {"Grouped", widened.Grouped, false}} {
		for _, c := range group.cases {
			file, line := placeOf(c)
			t.Run(fmt.Sprintf("%s:%d", group.name, line), func(t *testing.T) {
				if reported := len(wantsWithin(t, file, line)) > 0; reported != group.leaks {
					t.Fatalf("the case has a want: %t", reported)
				}
				posts, err := c(ctx, user)
				if err != nil {
					t.Fatal(err)
				}
				other := slices.ContainsFunc(posts, func(p models.Post) bool { return p.UserID != user.ID })
				if other != group.leaks {
					t.Errorf("the query gives a post of another user: %t", other)
				}
			})
		}
	}
}
