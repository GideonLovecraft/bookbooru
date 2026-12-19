package web

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var ficbookPartPathRE = regexp.MustCompile(`^/readfic/[0-9A-Za-z-]+/([0-9]+)$`)
var ficbookCheckpointIDRE = regexp.MustCompile(`^[0-9A-Za-z-]+$`)

func ficbookCheckpointDir(dataPath, storyID string) string {
	id := strings.TrimSpace(storyID)
	if id == "" || !ficbookCheckpointIDRE.MatchString(id) {
		id = "unknown"
	}
	return filepath.Join(dataPath, "ficbook", "downloads", id)
}

// Ficbook chapter URLs end in the stable numeric part id. Fall back to a
// negative list-position key only when a single-chapter work has no part URL.
func ficbookChapterCheckpointKey(chapterURL string, number int) int {
	if u, err := url.Parse(strings.TrimSpace(chapterURL)); err == nil {
		if m := ficbookPartPathRE.FindStringSubmatch(strings.TrimSuffix(u.Path, "/")); len(m) == 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
				return n
			}
		}
	}
	if number > 0 {
		return -number
	}
	return -1
}
