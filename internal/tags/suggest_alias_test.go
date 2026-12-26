package tags

import (
	"path/filepath"
	"testing"

	"bookbooru/internal/db"
)

func TestSuggestTagsViaAlias(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	svc := New(database, nil)
	general, ok, err := CategoryIDByName(database, "general")
	if err != nil || !ok {
		t.Fatalf("general category: %v %v", ok, err)
	}
	character, ok, err := CategoryIDByName(database, "character")
	if err != nil || !ok {
		t.Fatalf("character category: %v %v", ok, err)
	}
	canonical, err := svc.GetOrCreateTag("feline", character)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateAlias("kitty", general, canonical.ID); err != nil {
		t.Fatal(err)
	}
	got, err := svc.SuggestTags("kit", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range got {
		if tag.Name == "feline" && tag.CategoryName == "character" && tag.ViaAlias == "kitty" {
			return
		}
	}
	t.Fatalf("alias suggestion missing: %#v", got)
}
