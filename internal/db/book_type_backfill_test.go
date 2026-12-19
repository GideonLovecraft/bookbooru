package db

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestBootstrapBackfillsDownloadedBookTypes(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Read.Close()
		_ = database.Write.Close()
	})
	if err := Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		extra, existing, want string
	}{
		{`{"ao3_id":1}`, "", "fanfiction"},
		{`{"ffn_id":2}`, "", "fanfiction"},
		{`{"wattpad_id":3}`, "", "fanfiction"},
		{`{"ficbook_id":4}`, "", "fanfiction"},
		{`{"ranobelib_id":5}`, "", "light_novel"},
		{`{"ao3_id":6}`, "novel", "novel"},
		{`{}`, "", ""},
	}
	for i, c := range cases {
		id := i + 1
		if _, err := database.Write.Exec(
			`INSERT INTO files (id, sha256, canonical_path, file_type, file_size) VALUES (?, ?, ?, 'epub', 1)`,
			id, fmt.Sprintf("sha-%d", id), fmt.Sprintf("/tmp/book-%d.epub", id),
		); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Write.Exec(
			`INSERT INTO book_metadata (file_id, title, book_type, extra) VALUES (?, 'Book', ?, ?)`,
			id, c.existing, c.extra,
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.Write.Exec(`PRAGMA user_version = 23`); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(database); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if !database.BookTypesBackfilled {
		t.Fatal("BookTypesBackfilled was not set")
	}
	for i, c := range cases {
		var got string
		if err := database.Read.QueryRow(`SELECT book_type FROM book_metadata WHERE file_id = ?`, i+1).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("book %d type = %q, want %q", i+1, got, c.want)
		}
	}
}
