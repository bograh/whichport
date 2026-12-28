//go:build windows

package scanner

import "os"

// ElevateHint tells the user how to get full visibility on this platform.
const ElevateHint = "run as Administrator"

// Terminate ends a process. Windows has no SIGTERM, so this is a hard kill.
func Terminate(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}
