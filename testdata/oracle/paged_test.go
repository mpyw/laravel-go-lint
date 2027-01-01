package oracle_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/database/paged"
)

// TestAChunkWhoseLoopChangesItsMatchSkipsRows runs each case of package paged on
// five rows, which dbquery reports in words of ours, since the framework says
// nothing. One with a report must leave rows that the loop was to change, and one
// without must leave none. A case without a count isn't about its rows.
func TestAChunkWhoseLoopChangesItsMatchSkipsRows(t *testing.T) {
	for name, cases := range map[string][]paged.Case{"Cases": paged.Cases, "Right": paged.Right} {
		for i, c := range cases {
			file, line := placeOf(c.Run)
			reported := len(wantsWithin(t, file, line)) > 0
			if reported != (name == "Cases") {
				t.Errorf("%s[%d] has a want: %t", name, i, reported)
			}
			if c.Left == "" {
				continue
			}
			conn, ctx := pagedPosts(t)
			// A case that is about rows that were seen starts with them seen.
			if c.Left == "select count(*) from paged_posts where seen_at is not null" {
				if _, err := conn.Exec(ctx, "update paged_posts set seen_at = '2026-01-01 00:00:00'"); err != nil {
					t.Fatal(err)
				}
			}
			if err := c.Run(ctx); err != nil {
				t.Fatalf("%s[%d]: %v", name, i, err)
			}
			left, err := db.Select[int64](ctx, c.Left)
			if err != nil {
				t.Fatal(err)
			}
			if skipped := left[0] > 0; skipped != reported {
				t.Errorf("%s[%d] leaves %d rows, and has a want: %t", name, i, left[0], reported)
			}
			if err := conn.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// pagedPosts opens a database with five posts.
func pagedPosts(t *testing.T) (*db.DB, context.Context) {
	t.Helper()
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	ctx := conn.Context(context.Background())
	for _, statement := range []string{
		"create table paged_notes (id integer primary key, notified integer)",
		"create table paged_posts (id integer primary key, status text, notified integer, seen_at datetime, votes integer)",
		"insert into paged_posts values (1, 'pending', 0, null, 1), (2, 'pending', 0, null, 1), (3, 'pending', 0, null, 1), (4, 'pending', 0, null, 1), (5, 'pending', 0, null, 1)",
	} {
		if _, err := conn.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	return conn, ctx
}

// TestAReportedLoopOverChunkDoesNotReadEachRow runs each loop of package paged that
// tells what it reads, with a second database of the same five rows. One with a report
// must miss a row, and one without must read all five, but for those of Missed.
func TestAReportedLoopOverChunkDoesNotReadEachRow(t *testing.T) {
	for name, loops := range map[string][]paged.Loop{"Skips": paged.Skips, "Reads": paged.Reads, "Missed": paged.Missed} {
		for i, loop := range loops {
			file, line := placeOf(loop)
			reported := len(wantsWithin(t, file, line)) > 0
			if reported != (name == "Skips") {
				t.Errorf("%s[%d] has a want: %t", name, i, reported)
			}
			conn, ctx := pagedPosts(t)
			second, other := pagedPosts(t)
			seen := map[int64]bool{}
			if err := loop(ctx, other, func(id int64) { seen[id] = true }); err != nil {
				t.Fatalf("%s[%d]: %v", name, i, err)
			}
			if skipped := len(seen) < 5; skipped != (name != "Reads") {
				t.Errorf("%s[%d] reads %d rows of 5, and has a want: %t", name, i, len(seen), reported)
			}
			for _, conn := range []*db.DB{conn, second} {
				if err := conn.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
