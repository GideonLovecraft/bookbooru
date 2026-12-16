package tags

import (
	"path/filepath"
	"testing"

	"bookbooru/internal/db"
)

func TestAdoptOrigin(t *testing.T) {
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	svc := New(database, nil)
	catID, ok, err := CategoryIDByName(database, "general")
	if err != nil || !ok {
		t.Fatalf("general category: %v, %v", ok, err)
	}
	tag, err := svc.GetOrCreateTagFrom("Some Tag", catID, "book")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.AdoptOrigin(tag.ID, "ao3"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetTag(tag.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Origin != "ao3" {
		t.Fatalf("origin = %q", got.Origin)
	}
}
