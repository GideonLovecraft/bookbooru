package webui

import "testing"

func TestMascotURLsUseAssetVersion(t *testing.T) {
	ts := &Themes{
		Faces:   []string{"lost", "sleep"},
		Art:     map[string]string{"dark": "/static/"},
		Version: "asset123",
	}
	got := ts.Mascots(Theme{Name: "dark"})
	if got["lost"] != "/static/mascot-lost.png?v=asset123" || got["sleep"] != "/static/mascot-sleep.png?v=asset123" {
		t.Fatalf("static mascots = %v", got)
	}
	got = ts.Mascots(Theme{Name: "custom", Mascots: map[string]string{"lost": "custom.png"}})
	if got["lost"] != "/theme.mascot/lost?v=asset123" {
		t.Fatalf("themed mascot = %v", got)
	}
}
