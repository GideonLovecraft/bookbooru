//go:build !windows

package fsx

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

func TestCrossDeviceReadsEXDEV(t *testing.T) {
	rename := func(err error) error { return &os.LinkError{Op: "rename", Old: "/a", New: "/b", Err: err} }
	if !IsCrossDevice(rename(syscall.EXDEV)) {
		t.Error("EXDEV was not recognized")
	}
	if IsCrossDevice(rename(errors.New("other"))) {
		t.Error("an unrelated error was taken as a cross-device rename")
	}
}
