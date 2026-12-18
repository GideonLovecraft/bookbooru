//go:build windows

package ao3

import (
	"fmt"

	"golang.org/x/sys/windows"
)

var user32ShowWindow = windows.NewLazySystemDLL("user32.dll").NewProc("ShowWindow")

// hideBrowserWindow hides the app-owned Chrome window at the OS level. Unlike
// minimizing, SW_HIDE removes it from the taskbar while CDP keeps working.
func hideBrowserWindow(port, pid int) error {
	if pid <= 0 {
		return fmt.Errorf("browser process has no pid")
	}
	found := false
	cb := windows.NewCallback(func(hwnd windows.HWND, lparam uintptr) uintptr {
		var owner uint32
		if _, err := windows.GetWindowThreadProcessId(hwnd, &owner); err != nil || int(owner) != pid {
			return 1
		}
		if !windows.IsWindowVisible(hwnd) {
			return 1
		}
		previous, _, _ := user32ShowWindow.Call(uintptr(hwnd), uintptr(windows.SW_HIDE))
		if previous != 0 {
			found = true
		}
		return 1
	})
	if err := windows.EnumWindows(cb, nil); err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("no visible window found for browser process %d", pid)
	}
	return nil
}
