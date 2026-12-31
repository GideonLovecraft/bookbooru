package search

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"bookbooru/internal/counts"
	"bookbooru/internal/db"
)

func TestAuthorSortOrdersByAuthorThenTitle(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	books := []struct{ author, title string }{
		{"Alice", "Zeta"},
		{"alice", "Aardvark"},
		{"Bob", "Beta"},
		{"", "Anonymous"},
		{"Alice", "Alpha"},
	}
	for i, book := range books {
		id := int64(i + 1)
		if _, err := database.Write.Exec(
			`INSERT INTO files (id, sha256, canonical_path, file_type, file_size, ingested_at)
			 VALUES (?, ?, ?, 'epub', 1, ?)`,
			id, fmt.Sprintf("sha-%d", id), fmt.Sprintf("/g/%d.epub", id), fmt.Sprintf("2026-01-%02dT00:00:00Z", id),
		); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Write.Exec(
			`INSERT INTO book_metadata (file_id, title, author) VALUES (?, ?, ?)`,
			id, book.title, book.author,
		); err != nil {
			t.Fatal(err)
		}
	}
	if got := DefaultOrder("author"); got != "asc" {
		t.Errorf("DefaultOrder(author) = %q, want asc", got)
	}
	src := Source{DB: database, Tallies: counts.New(database), Cache: NewAdjacencyCache()}
	for _, tc := range []struct {
		order string
		want  []int64
	}{
		{"asc", []int64{2, 5, 1, 3, 4}},
		{"desc", []int64{3, 1, 5, 2, 4}},
	} {
		result, err := Execute(context.Background(), src, Query{Sort: "author", Order: tc.order, Limit: 50})
		if err != nil {
			t.Fatalf("author sort %s: %v", tc.order, err)
		}
		got := make([]int64, 0, len(result.Results))
		for _, book := range result.Results {
			got = append(got, book.ID)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("author sort %s IDs = %v, want %v", tc.order, got, tc.want)
		}
	}
}
