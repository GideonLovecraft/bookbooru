package tags

import (
	"path/filepath"
	"slices"
	"testing"

	"bookbooru/internal/db"
	"bookbooru/internal/models"
)

func TestRejectedTagsLeaveConflictsAndSameNameChoices(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	svc := New(database, nil)
	category := func(name string) int64 {
		t.Helper()
		id, ok, err := CategoryIDByName(database, name)
		if err != nil || !ok {
			t.Fatalf("category %q: ok=%v err=%v", name, ok, err)
		}
		return id
	}
	create := func(name, categoryName string) *models.Tag {
		t.Helper()
		tag, err := svc.GetOrCreateTag(name, category(categoryName))
		if err != nil {
			t.Fatal(err)
		}
		return tag
	}
	tagIDs := func(tags []models.Tag) []int64 {
		out := make([]int64, 0, len(tags))
		for _, tag := range tags {
			out = append(out, tag.ID)
		}
		return out
	}

	author := create("kirin", "author")
	character := create("kirin", "character")
	general := create("kirin", "general")
	if _, _, err := svc.MarkDistinct([]int64{author.ID, character.ID}); err != nil {
		t.Fatal(err)
	}

	if err := svc.RejectTag(author.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.ConflictsCount(); err != nil || got != 2 {
		t.Errorf("conflicts after rejecting the author tag = %d, %v; want 2", got, err)
	}
	if got, err := svc.DistinctCount(); err != nil || got != 0 {
		t.Errorf("distinct pairs after rejecting the author tag = %d, %v; want 0", got, err)
	}
	if got, err := svc.SameNameTags(author.ID); err != nil || len(got) != 0 {
		t.Errorf("same-name choices for a rejected tag = %v, %v; want none", tagIDs(got), err)
	}
	if got, err := svc.SameNameTags(general.ID); err != nil || !slices.Equal(tagIDs(got), []int64{character.ID}) {
		t.Errorf("same-name choices for the live tag = %v, %v; want [%d]", tagIDs(got), err, character.ID)
	}

	if err := svc.RejectTag(character.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.ConflictsCount(); err != nil || got != 0 {
		t.Errorf("conflicts after rejecting the second tag = %d, %v; want 0", got, err)
	}
	if err := svc.RejectTag(general.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{author.ID, character.ID} {
		if err := svc.UnrejectTag(id); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := svc.ConflictsCount(); err != nil || got != 0 {
		t.Errorf("conflicts after restoring the distinct pair = %d, %v; want 0", got, err)
	}
	if got, err := svc.DistinctCount(); err != nil || got != 2 {
		t.Errorf("distinct count after restoring the pair = %d, %v; want 2", got, err)
	}
}
