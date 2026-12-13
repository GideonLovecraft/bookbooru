//go:build !windows

package gallery

import "os"

func fileCreatedUnix(info os.FileInfo) int64 {
	return info.ModTime().Unix()
}
