package book

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"html"
	"net/http"
	"os"
	"regexp"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const (
	mobiExthAuthor      = 100
	mobiExthPublisher   = 101
	mobiExthSummary     = 103
	mobiExthISBN        = 104
	mobiExthSubject     = 105
	mobiExthDate        = 106
	mobiExthCoverOffset = 201
	mobiExthThumbOffset = 202
	mobiExthTitle       = 503
	mobiExthLanguage    = 524
	mobiExthBoundary    = 121
)

var mobiYearRE = regexp.MustCompile(`\b(\d{4})\b`)

// mobiHeader holds only the parts of a PalmDB/MOBI header used for library
// metadata and cover lookup. Text decompression stays in the browser reader.
type mobiHeader struct {
	encoding      uint32
	version       uint32
	titleOffset   uint32
	titleLength   uint32
	resourceStart uint32
	localeRegion  uint8
	localeLang    uint8
	title         string
	exth          map[uint32][][]byte
}

func (h *mobiHeader) values(id uint32) [][]byte {
	if h == nil {
		return nil
	}
	return h.exth[id]
}

func (h *mobiHeader) text(id uint32) string {
	values := h.values(id)
	if len(values) == 0 {
		return ""
	}
	return decodeMobiText(values[0], h.encoding)
}

func (h *mobiHeader) texts(id uint32) []string {
	var out []string
	for _, raw := range h.values(id) {
		if text := decodeMobiText(raw, h.encoding); text != "" {
			out = append(out, text)
		}
	}
	return out
}

func (h *mobiHeader) uintValue(id uint32) (uint32, bool) {
	values := h.values(id)
	if len(values) == 0 || len(values[0]) < 4 {
		return 0, false
	}
	return binary.BigEndian.Uint32(values[0]), true
}

func decodeMobiText(raw []byte, encoding uint32) string {
	raw = bytes.TrimRight(raw, "\x00")
	if encoding == 1252 {
		if decoded, err := charmap.Windows1252.NewDecoder().Bytes(raw); err == nil {
			raw = decoded
		}
	}
	return strings.TrimSpace(html.UnescapeString(string(raw)))
}

func u32At(raw []byte, offset int) uint32 {
	if offset < 0 || offset+4 > len(raw) {
		return 0
	}
	return binary.BigEndian.Uint32(raw[offset : offset+4])
}

func parseMobiHeader(record []byte) (*mobiHeader, error) {
	if len(record) < 20 || string(record[16:20]) != "MOBI" {
		return nil, fmt.Errorf("book: not a MOBI header")
	}
	h := &mobiHeader{
		encoding:      u32At(record, 28),
		version:       u32At(record, 36),
		titleOffset:   u32At(record, 84),
		titleLength:   u32At(record, 88),
		localeRegion:  byteAt(record, 94),
		localeLang:    byteAt(record, 95),
		resourceStart: u32At(record, 108),
		exth:          map[uint32][][]byte{},
	}
	titleStart, titleEnd := int(h.titleOffset), int(h.titleOffset)+int(h.titleLength)
	if h.titleLength > 0 && titleStart >= 0 && titleEnd <= len(record) {
		h.title = decodeMobiText(record[titleStart:titleEnd], h.encoding)
	}
	headerLen := u32At(record, 20)
	exthStart := 16 + int(headerLen)
	if u32At(record, 128)&0x40 != 0 && exthStart+12 <= len(record) &&
		string(record[exthStart:exthStart+4]) == "EXTH" {
		exthLen := int(u32At(record, exthStart+4))
		if exthLen < 12 || exthStart+exthLen > len(record) {
			exthLen = len(record) - exthStart
		}
		end := exthStart + exthLen
		count := int(u32At(record, exthStart+8))
		offset := exthStart + 12
		for i := 0; i < count && offset+8 <= end; i++ {
			id := u32At(record, offset)
			length := int(u32At(record, offset+4))
			if length < 8 || offset+length > end {
				break
			}
			h.exth[id] = append(h.exth[id], record[offset+8:offset+length])
			offset += length
		}
	}
	return h, nil
}

func byteAt(raw []byte, offset int) uint8 {
	if offset < 0 || offset >= len(raw) {
		return 0
	}
	return raw[offset]
}

func mobiRecords(raw []byte) ([][]byte, error) {
	if len(raw) < 78 || string(raw[60:68]) != "BOOKMOBI" {
		return nil, fmt.Errorf("book: not a MOBI/AZW3 file")
	}
	count := int(binary.BigEndian.Uint16(raw[76:78]))
	if count == 0 || count > (len(raw)-78)/8 {
		return nil, fmt.Errorf("book: invalid MOBI record table")
	}
	records := make([][]byte, 0, count)
	for i := 0; i < count; i++ {
		entry := 78 + i*8
		start := int(binary.BigEndian.Uint32(raw[entry : entry+4]))
		end := len(raw)
		if i+1 < count {
			end = int(binary.BigEndian.Uint32(raw[entry+8 : entry+12]))
		}
		if start < 0 || start > end || end > len(raw) {
			return nil, fmt.Errorf("book: invalid MOBI record %d", i)
		}
		records = append(records, raw[start:end])
	}
	return records, nil
}

func mobiCover(records [][]byte, h *mobiHeader) []byte {
	if h == nil {
		return nil
	}
	offset, ok := h.uintValue(mobiExthCoverOffset)
	if !ok || offset == 0xffffffff {
		offset, ok = h.uintValue(mobiExthThumbOffset)
	}
	if !ok || offset == 0xffffffff || h.resourceStart == 0xffffffff {
		return nil
	}
	index := uint64(h.resourceStart) + uint64(offset)
	if index >= uint64(len(records)) || len(records[index]) == 0 {
		return nil
	}
	return records[index]
}

func mobiMetadata(h *mobiHeader) Metadata {
	if h == nil {
		return Metadata{}
	}
	m := Metadata{
		Title:     h.text(mobiExthTitle),
		Publisher: h.text(mobiExthPublisher),
		Summary:   plain(h.text(mobiExthSummary)),
		ISBN:      h.text(mobiExthISBN),
		Published: h.text(mobiExthDate),
		Language:  h.text(mobiExthLanguage),
	}
	if m.Title == "" {
		m.Title = h.title
	}
	if authors := h.texts(mobiExthAuthor); len(authors) > 0 {
		m.Author = strings.Join(authors, ", ")
	}
	if m.Published != "" {
		if match := mobiYearRE.FindStringSubmatch(m.Published); len(match) == 2 {
			m.Year = match[1]
		}
	}
	if m.Language == "" {
		m.Language = mobiLocaleLanguage(h.localeLang)
	}
	for _, subject := range h.texts(mobiExthSubject) {
		if subject != "" {
			m.Tags = append(m.Tags, Tag{Name: subject})
		}
	}
	return m
}

func mobiLocaleLanguage(code uint8) string {
	return map[uint8]string{
		1: "ar", 2: "bg", 3: "ca", 4: "zh", 5: "cs", 6: "da", 7: "de",
		8: "el", 9: "en", 10: "es", 11: "fi", 12: "fr", 13: "he", 14: "hu",
		15: "it", 16: "is", 17: "ja", 18: "ko", 19: "nl", 20: "no",
		21: "pl", 22: "pt", 24: "ro", 25: "ru", 27: "sk", 28: "sq",
		29: "sv", 30: "th", 31: "tr", 32: "ur", 33: "id", 34: "uk",
		35: "be", 36: "sl", 37: "et", 38: "lv", 39: "lt", 41: "fa",
		42: "vi", 57: "hi", 62: "ms", 63: "kk", 65: "sw", 69: "bn",
		73: "ta", 74: "te", 75: "kn", 76: "ml", 77: "as", 78: "mr",
		79: "sa", 97: "ne",
	}[code]
}

func mergeMobiMetadata(primary, fallback Metadata) Metadata {
	if primary.Title == "" {
		primary.Title = fallback.Title
	}
	if primary.Author == "" {
		primary.Author = fallback.Author
	}
	if primary.Publisher == "" {
		primary.Publisher = fallback.Publisher
	}
	if primary.Summary == "" {
		primary.Summary = fallback.Summary
	}
	if primary.ISBN == "" {
		primary.ISBN = fallback.ISBN
	}
	if primary.Published == "" {
		primary.Published = fallback.Published
	}
	if primary.Year == "" {
		primary.Year = fallback.Year
	}
	if primary.Language == "" {
		primary.Language = fallback.Language
	}
	if len(primary.Tags) == 0 {
		primary.Tags = fallback.Tags
	}
	return primary
}

func readMobiFile(file string) (Result, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return Result{}, err
	}
	records, err := mobiRecords(raw)
	if err != nil {
		return Result{}, err
	}
	base, err := parseMobiHeader(records[0])
	if err != nil {
		return Result{}, err
	}
	header := base
	// A combo MOBI/KF8 file has the newer header at the EXTH boundary
	// record. Its resource table points at the KF8 images (including cover).
	if base.version < 8 {
		if boundary, ok := base.uintValue(mobiExthBoundary); ok && boundary < uint32(len(records)) {
			if newer, parseErr := parseMobiHeader(records[boundary]); parseErr == nil {
				header = newer
			}
		}
	}
	meta := mergeMobiMetadata(mobiMetadata(header), mobiMetadata(base))
	res := Result{Meta: meta}
	for _, h := range []*mobiHeader{header, base} {
		cover := mobiCover(records, h)
		if len(cover) == 0 {
			continue
		}
		mime := http.DetectContentType(cover)
		if strings.HasPrefix(mime, "image/") {
			res.Cover, res.CoverMIME = cover, mime
			break
		}
	}
	return res, nil
}
