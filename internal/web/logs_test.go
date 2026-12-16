package web

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadLogFrom(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookbooru.log")
	if err := os.WriteFile(path, []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	text, next, reset, size, err := readLogFrom(path, 0)
	if err != nil || text != "one\n" || next != 4 || reset || size != 4 {
		t.Fatalf("first read: text=%q next=%d reset=%v size=%d err=%v", text, next, reset, size, err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("two\n"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	text, next, reset, size, err = readLogFrom(path, next)
	if err != nil || text != "two\n" || next != 8 || reset || size != 8 {
		t.Fatalf("incremental read: text=%q next=%d reset=%v size=%d err=%v", text, next, reset, size, err)
	}
	text, _, reset, _, err = readLogFrom(path, 100)
	if err != nil || text != "one\ntwo\n" || !reset {
		t.Fatalf("truncated read: text=%q reset=%v err=%v", text, reset, err)
	}
	if text, next, reset, _, err = readLogFrom(filepath.Join(t.TempDir(), "missing.log"), 0); err != nil || text != "" || next != 0 || reset {
		t.Fatalf("missing read: text=%q next=%d reset=%v err=%v", text, next, reset, err)
	}
}
