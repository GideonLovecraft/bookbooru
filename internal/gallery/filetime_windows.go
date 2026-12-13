//go:build windows

package gallery

import (
	"os"
	"syscall"
	"time"
)

func fileCreatedUnix(info os.FileInfo) int64 {
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, data.CreationTime.Nanoseconds()).Unix()
	}
	return info.ModTime().Unix()
}
