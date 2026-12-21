package web

import "bookbooru/internal/library"

type libraryFolderStat struct {
	Folder string
	Books  int
	Bytes  int64
}

type libraryBookStats struct {
	Books   int
	Bytes   int64
	Folders []libraryFolderStat
}

// collectLibraryBookStats summarizes present book files only. Ghosts and missing
// files have no weight, and images are not books.
func (s *Server) collectLibraryBookStats(cx *library.Gallery) libraryBookStats {
	var out libraryBookStats
	if cx == nil || cx.DB == nil {
		return out
	}
	rows, err := cx.DB.Read.Query(`SELECT
		CASE WHEN instr(folder_path, '/') > 0
		     THEN substr(folder_path, 1, instr(folder_path, '/') - 1)
		     ELSE folder_path END AS top_folder,
		COUNT(*), COALESCE(SUM(file_size), 0)
		FROM files
		WHERE is_missing = 0 AND is_ghost = 0
		  AND file_type IN ('epub', 'pdf', 'fb2', 'html', 'mobi', 'azw3')
		GROUP BY top_folder
		ORDER BY CASE WHEN top_folder = '' THEN 0 ELSE 1 END, top_folder COLLATE NOCASE`)
	if err != nil {
		return out
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var f libraryFolderStat
		if rows.Scan(&f.Folder, &f.Books, &f.Bytes) != nil {
			continue
		}
		out.Folders = append(out.Folders, f)
		out.Books += f.Books
		out.Bytes += f.Bytes
	}
	return out
}
