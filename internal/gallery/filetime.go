package gallery

import (
	"os"

	"bookbooru/internal/db"
)

// FileCreatedUnix reports the filesystem creation time, falling back to mtime
// where the platform does not expose one.
func FileCreatedUnix(info os.FileInfo) int64 { return fileCreatedUnix(info) }

// BackfillCreatedTimes fills the creation timestamp for rows ingested before
// the column existed.
func BackfillCreatedTimes(database *db.DB) {
	rows, err := database.Read.Query(`SELECT id, path FROM image_paths WHERE created_unix = 0`)
	if err != nil {
		return
	}
	type pending struct {
		id      int64
		created int64
	}
	var work []pending
	for rows.Next() {
		var id, created int64
		var path string
		if err := rows.Scan(&id, &path); err != nil {
			break
		}
		if info, err := os.Stat(path); err == nil {
			created = FileCreatedUnix(info)
			work = append(work, pending{id: id, created: created})
		}
	}
	_ = rows.Close()
	for _, p := range work {
		if p.created == 0 {
			continue
		}
		_, _ = database.Write.Exec(`UPDATE image_paths SET created_unix = ? WHERE id = ?`, p.created, p.id)
	}
}
