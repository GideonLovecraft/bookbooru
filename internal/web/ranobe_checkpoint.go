package web

import (
	"path/filepath"
	"strconv"
	"strings"
)

func safeCheckpointPart(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "1"
	}
	var b strings.Builder
	for _, r := range raw {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func ranobeCheckpointVolumeDir(dataPath string, novelID int64, volume string) string {
	return filepath.Join(dataPath, "ranobelib", "downloads", strconv.FormatInt(novelID, 10), "v-"+safeCheckpointPart(volume))
}

func ranobeCheckpointBranchDir(volumeDir string, branchID int64) string {
	return filepath.Join(volumeDir, "branch-"+strconv.FormatInt(branchID, 10))
}

func ranobeCheckpointChapterKey(chapterID int64) (int, bool) {
	if chapterID <= 0 {
		return 0, false
	}
	key, err := strconv.Atoi(strconv.FormatInt(chapterID, 10))
	return key, err == nil
}
