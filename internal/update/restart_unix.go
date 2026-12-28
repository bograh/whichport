//go:build !windows

package update

import (
	"os"
	"syscall"
)

// Restart replaces the current process with the (updated) binary, keeping
// the same arguments.
func Restart() error {
	exe, err := Executable()
	if err != nil {
		return err
	}
	return syscall.Exec(exe, os.Args, os.Environ())
}
