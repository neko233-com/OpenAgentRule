//go:build !windows

package update

import (
	"os"
	"os/exec"
	"syscall"
)

// spawnStager launches the detached downloader in its own session.
func spawnStager(exe string) error {
	cmd := exec.Command(exe, HiddenStageCommand)
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
