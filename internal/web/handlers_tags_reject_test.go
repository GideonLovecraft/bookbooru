package web

import (
	"strings"
	"testing"

	"bookbooru/internal/tags"
)

func TestCanonicalInputSkipsRejectedSameNameTags(t *testing.T) {
	srv, cx := newStateTestServer(t)
	svc := cx.TagSvc
	author := func() int64 {
		t.Helper()
		id, ok, err := tags.CategoryIDByName(cx.DB, "author")
		if err != nil || !ok {
			t.Fatalf("author category: ok=%v err=%v", ok, err)
		}
		return id
	}()
	fox, err := svc.GetOrCreateTag("fox", cx.GeneralCategoryID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RejectTagName("fox", author); err != nil {
		t.Fatal(err)
	}
	for _, catID := range []int64{author, cx.GeneralCategoryID} {
		if _, err := svc.RejectTagName("wolf", catID); err != nil {
			t.Fatal(err)
		}
	}

	canonical, msg := srv.resolveCanonicalTagInput("fox", true)
	if msg != "" {
		t.Fatalf("resolving a name with one live tag: %s", msg)
	}
	if canonical.id != fox.ID {
		t.Errorf("resolved tag = %d, want live tag %d", canonical.id, fox.ID)
	}

	_, msg = srv.resolveCanonicalTagInput("wolf", true)
	for _, want := range []string{"author:wolf", "general:wolf"} {
		if !strings.Contains(msg, want) {
			t.Errorf("all-rejected ambiguity = %q, want it to mention %q", msg, want)
		}
	}
}
