package book

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func testMOBI(t *testing.T, version uint32) string {
	t.Helper()
	cover := testPNG(t)
	entries := [][]byte{
		testMOBIEXTH(100, []byte("Jane Doe")),
		testMOBIEXTH(100, []byte("John Smith")),
		testMOBIEXTH(101, []byte("Test Press")),
		testMOBIEXTH(103, []byte("A summary.")),
		testMOBIEXTH(104, []byte("9780000000000")),
		testMOBIEXTH(105, []byte("Fantasy")),
		testMOBIEXTH(106, []byte("2020-01-02")),
		testMOBIEXTH(201, []byte{0, 0, 0, 0}),
		testMOBIEXTH(503, []byte("Embedded MOBI Title")),
		testMOBIEXTH(524, []byte("en")),
	}
	exth := make([]byte, 12)
	copy(exth, "EXTH")
	for _, entry := range entries {
		exth = append(exth, entry...)
	}
	binary.BigEndian.PutUint32(exth[4:8], uint32(len(exth)))
	binary.BigEndian.PutUint32(exth[8:12], uint32(len(entries)))

	title := []byte("Header Title")
	const headerLength = 232
	titleOffset := 16 + headerLength + len(exth)
	header := make([]byte, titleOffset+len(title))
	copy(header[16:20], "MOBI")
	binary.BigEndian.PutUint32(header[20:24], headerLength)
	binary.BigEndian.PutUint32(header[28:32], 65001) // UTF-8
	binary.BigEndian.PutUint32(header[36:40], version)
	binary.BigEndian.PutUint32(header[84:88], uint32(titleOffset))
	binary.BigEndian.PutUint32(header[88:92], uint32(len(title)))
	header[95] = 9 // English locale
	binary.BigEndian.PutUint32(header[108:112], 2)
	binary.BigEndian.PutUint32(header[128:132], 0x40) // EXTH present
	copy(header[16+headerLength:], exth)
	copy(header[titleOffset:], title)

	records := [][]byte{header, []byte("text"), cover}
	start := 78 + len(records)*8
	offsets := make([]int, len(records))
	for i, record := range records {
		offsets[i] = start
		start += len(record)
	}
	raw := bytes.Repeat([]byte{0}, 78)
	copy(raw[60:68], "BOOKMOBI")
	binary.BigEndian.PutUint16(raw[76:78], uint16(len(records)))
	for i, offset := range offsets {
		entry := make([]byte, 8)
		binary.BigEndian.PutUint32(entry[:4], uint32(offset))
		raw = append(raw, entry...)
		_ = i
	}
	for _, record := range records {
		raw = append(raw, record...)
	}
	path := filepath.Join(t.TempDir(), "embedded.mobi")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func testMOBIEXTH(id uint32, data []byte) []byte {
	entry := make([]byte, 8, 8+len(data))
	binary.BigEndian.PutUint32(entry[0:4], id)
	binary.BigEndian.PutUint32(entry[4:8], uint32(8+len(data)))
	return append(entry, data...)
}

func TestReadMOBIMetadataAndCover(t *testing.T) {
	for _, version := range []uint32{6, 8} {
		path := testMOBI(t, version)
		res, err := Read(path, "mobi")
		if err != nil {
			t.Fatalf("version %d: %v", version, err)
		}
		m := res.Meta
		if m.Title != "Embedded MOBI Title" || m.Author != "Jane Doe, John Smith" ||
			m.Publisher != "Test Press" || m.Summary != "A summary." ||
			m.ISBN != "9780000000000" || m.Year != "2020" || m.Language != "en" {
			t.Fatalf("version %d: meta=%+v", version, m)
		}
		if len(m.Tags) != 1 || m.Tags[0].Name != "Fantasy" {
			t.Fatalf("version %d: tags=%+v", version, m.Tags)
		}
		if !bytes.Equal(res.Cover, testPNG(t)) || res.CoverMIME != "image/png" {
			t.Fatalf("version %d: cover len=%d mime=%q", version, len(res.Cover), res.CoverMIME)
		}
	}
}

func TestReadMOBIRejectsNonMOBI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fake.mobi")
	if err := os.WriteFile(path, []byte("not a mobi"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path, "mobi"); err == nil {
		t.Fatal("expected an error for non-MOBI bytes")
	}
}
