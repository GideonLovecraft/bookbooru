package ranobelib

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderDocXHTML(t *testing.T) {
	raw := json.RawMessage(`{"type":"doc","content":[
		{"type":"paragraph","content":[
			{"type":"text","text":"Hello ","marks":[{"type":"bold"}]},
			{"type":"text","text":"world & <x>"},
			{"type":"hardBreak"},
			{"type":"text","text":"line"}
		]},
		{"type":"image","attrs":{"images":[{"image":"pic"}]}},
		{"type":"horizontalRule"},
		{"type":"paragraph","content":[{"type":"text","text":"tail"}]}
	]}`)
	attachments := []Attachment{{Name: "pic", URL: "/uploads/pic.jpg"}}
	out := RenderDoc(raw, attachments, func(u string) string {
		if strings.HasPrefix(u, "/") {
			return SiteURL + u
		}
		return u
	})
	for _, want := range []string{
		`<p><b>Hello </b>world &amp; &lt;x&gt;<br/>line</p>`,
		`<img src="https://ranobelib.me/uploads/pic.jpg" alt=""/>`,
		`<hr/>`,
		`<p>tail</p>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered output missing %q:\n%s", want, out)
		}
	}
}

func TestSummaryPlain(t *testing.T) {
	raw := json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"A & B"}]}]}`)
	if got := SummaryPlain(raw); got != "A & B" {
		t.Fatalf("SummaryPlain = %q", got)
	}
}
