package fsx

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

func TestCrossDeviceReadsTheErrorOfARenameToAnotherDrive(t *testing.T) {
	rename := func(err error) error { return &os.LinkError{Op: "rename", Old: `D:\a`, New: `C:\a`, Err: err} }
	if !IsCrossDevice(rename(windows.ERROR_NOT_SAME_DEVICE)) {
		t.Error("a rename to another drive was not recognized")
	}
	if IsCrossDevice(rename(windows.ERROR_SHARING_VIOLATION)) {
		t.Error("a sharing violation was taken as a rename to another drive")
	}
}
