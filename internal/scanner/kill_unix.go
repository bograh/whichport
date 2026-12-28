//go:build !windows

package scanner

import (
	"os"
	"syscall"
)

// ElevateHint tells the user how to get full visibility on this platform.
const ElevateHint = "run with sudo"

// Terminate asks a process to exit (SIGTERM).
func Terminate(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Signal(syscall.SIGTERM)
}
