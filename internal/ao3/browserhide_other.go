//go:build !windows

package ao3

// Other platforms keep the existing minimize-based background session.
func hideBrowserWindow(port, pid int) error {
	return minimizeBrowserWindow(port)
}
