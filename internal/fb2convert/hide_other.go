//go:build !windows

package fb2convert

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}
