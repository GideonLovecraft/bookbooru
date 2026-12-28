package main

import (
	"os"
	"regexp"
	"testing"
)

// Inno Setup compiles unknown {constants} without complaint and only fails
// when the installer starts. Catch that class of mistake in the test suite.
func TestInstallerUsesSupportedConstants(t *testing.T) {
	raw, err := os.ReadFile("../../packaging/windows/bookbooru.iss")
	if err != nil {
		t.Fatal(err)
	}
	supported := map[string]bool{
		"app": true, "autodesktop": true, "autopf": true, "group": true, "sys": true, "userdocs": true,
	}
	for _, match := range regexp.MustCompile(`\{([A-Za-z]+)\}`).FindAllSubmatch(raw, -1) {
		name := string(match[1])
		if !supported[name] {
			t.Errorf("installer uses unsupported Inno constant {%s}", name)
		}
	}
}
