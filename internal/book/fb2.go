package book

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"io"
	"os"
	"strings"
)

type fb2Doc struct {
	Description struct {
		TitleInfo struct {
			BookTitle string `xml:"book-title"`
			Authors   []struct {
				FirstName  string `xml:"first-name"`
				MiddleName string `xml:"middle-name"`
				LastName   string `xml:"last-name"`
				Nickname   string `xml:"nickname"`
			} `xml:"author"`
			Genres     []string `xml:"genre"`
			Annotation struct {
				Inner string `xml:",innerxml"`
			} `xml:"annotation"`
			Lang      string `xml:"lang"`
			Date      string `xml:"date"`
			Coverpage struct {
				Image struct {
					Href string `xml:"href,attr"`
				} `xml:"image"`
			} `xml:"coverpage"`
			Sequences []struct {
				Name   string `xml:"name,attr"`
				Number string `xml:"number,attr"`
			} `xml:"sequence"`
		} `xml:"title-info"`
		DocumentInfo struct {
			Date struct {
				Value string `xml:"value,attr"`
			} `xml:"date"`
		} `xml:"document-info"`
	} `xml:"description"`
	Binaries []struct {
		ID          string `xml:"id,attr"`
		ContentType string `xml:"content-type,attr"`
		Data        string `xml:",chardata"`
	} `xml:"binary"`
}

func readFB2(file string) (Result, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return Result{}, err
	}
	var doc fb2Doc
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		data, readErr := io.ReadAll(input)
		if readErr != nil {
			return nil, readErr
		}
		if strings.EqualFold(strings.TrimSpace(charset), "windows-1251") {
			return bytes.NewReader(decodeCP1251(data)), nil
		}
		return bytes.NewReader(data), nil
	}
	if err := dec.Decode(&doc); err != nil {
		return Result{}, err
	}

	ti := doc.Description.TitleInfo
	var m Metadata
	m.Title = strings.TrimSpace(ti.BookTitle)
	var authors []string
	for _, a := range ti.Authors {
		name := strings.TrimSpace(strings.Join(nonEmpty([]string{a.FirstName, a.MiddleName, a.LastName}), " "))
		if name == "" {
			name = strings.TrimSpace(a.Nickname)
		}
		if name != "" {
			authors = append(authors, name)
		}
	}
	m.Author = strings.Join(authors, " & ")
	m.Summary = plain(ti.Annotation.Inner)
	m.Language = strings.TrimSpace(ti.Lang)
	m.Published = strings.TrimSpace(ti.Date)
	if m.Published == "" {
		m.Published = strings.TrimSpace(doc.Description.DocumentInfo.Date.Value)
	}
	for _, g := range nonEmpty(ti.Genres) {
		m.Tags = append(m.Tags, Tag{Name: g, Category: "genre"})
	}
	if len(ti.Sequences) > 0 {
		m.Series = strings.TrimSpace(ti.Sequences[0].Name)
		m.SeriesIndex = strings.TrimSpace(ti.Sequences[0].Number)
	}

	res := Result{Meta: m}
	href := strings.TrimSpace(ti.Coverpage.Image.Href)
	if href != "" {
		id := strings.TrimPrefix(href, "#")
		for _, b := range doc.Binaries {
			if b.ID != id {
				continue
			}
			data, decodeErr := base64.StdEncoding.DecodeString(strings.TrimSpace(b.Data))
			if decodeErr == nil && len(data) > 0 {
				res.Cover = data
				res.CoverMIME = strings.TrimSpace(b.ContentType)
			}
			break
		}
	}
	return res, nil
}

// decodeCP1251 maps single-byte Windows-1251 text to UTF-8. FB2 files from
// Russian archives are frequently declared and encoded this way.
func decodeCP1251(data []byte) []byte {
	var b strings.Builder
	b.Grow(len(data))
	for _, c := range data {
		switch {
		case c < 0x80:
			b.WriteByte(c)
		case c >= 0xC0:
			b.WriteRune(rune('А') + rune(c-0xC0))
		default:
			r := cp1251High[c-0x80]
			if r == 0 {
				r = '?'
			}
			b.WriteRune(r)
		}
	}
	return []byte(b.String())
}

var cp1251High = [64]rune{
	'Ђ', 'Ѓ', '‚', 'ѓ', '„', '…', '†', '‡', '€', '‰', 'Љ', '‹', 'Њ', 'Ќ', 'Ћ', 'Џ',
	'ђ', '‘', '’', '“', '”', '•', '–', '—', 0, '™', 'љ', '›', 'њ', 'ќ', 'ћ', 'џ',
	'\u00a0', 'Ў', 'ў', 'Ј', '¤', 'Ґ', '¦', '§', 'Ё', '©', 'Є', '«', '¬', '\u00ad', '®', 'Ї',
	'°', '±', 'І', 'і', 'ґ', 'µ', '¶', '·', 'ё', '№', 'є', '»', 'ј', 'Ѕ', 'ѕ', 'ї',
}
