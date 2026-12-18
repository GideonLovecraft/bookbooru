package web

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func ffnCheckpointDir(dataPath string, storyID int64) string {
	return filepath.Join(dataPath, "ffn", "downloads", strconv.FormatInt(storyID, 10))
}

func ffnCheckpointChapterPath(dir string, number int) string {
	return filepath.Join(dir, fmt.Sprintf("%04d.html", number))
}

// readFFNChapterCheckpoint returns os.ErrNotExist when the chapter has not
// completed yet. Empty files are treated as not completed.
func readFFNChapterCheckpoint(dir string, number int) (string, error) {
	raw, err := os.ReadFile(ffnCheckpointChapterPath(dir, number))
	if err != nil {
		return "", err
	}
	if len(raw) == 0 {
		return "", os.ErrNotExist
	}
	return string(raw), nil
}

func writeFFNChapterCheckpoint(dir string, number int, html string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return writeFileAtomic(ffnCheckpointChapterPath(dir, number), []byte(html))
}

func isFFNCheckpointMissing(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}
