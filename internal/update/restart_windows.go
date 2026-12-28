//go:build windows

package update

import (
	"errors"
	"os"
	"os/exec"
)

// Restart runs the (updated) binary with the same arguments and exits with
// its status. Windows has no exec(), so the new process runs as a child.
func Restart() error {
	exe, err := Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		os.Exit(ee.ExitCode())
	}
	if err != nil {
		return err
	}
	os.Exit(0)
	return nil
}
