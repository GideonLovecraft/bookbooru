package models

import "testing"

func TestMOBIAndAZW3FileTypes(t *testing.T) {
	for path, want := range map[string]string{
		"book.mobi":    FileTypeMOBI,
		"BOOK.PRC":     FileTypeMOBI,
		"book.azw3":    FileTypeAZW3,
		"book.ePub":    FileTypeEPUB,
		"book.unknown": "",
	} {
		if got := ExtFileType(path); got != want {
			t.Errorf("ExtFileType(%q)=%q want %q", path, got, want)
		}
	}
	for _, fileType := range []string{FileTypeMOBI, FileTypeAZW3} {
		if got := MediaKind(fileType); got != "book" {
			t.Errorf("MediaKind(%q)=%q want book", fileType, got)
		}
		if ft, ok := LookupFileType(fileType); !ok || ft.MIME == "" || len(ft.Exts) == 0 {
			t.Errorf("missing type definition for %q", fileType)
		}
	}
}
