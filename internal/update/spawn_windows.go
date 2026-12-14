//go:build windows

package update

import (
	"os"
	"os/exec"
	"syscall"
)

// spawnStager launches the detached downloader. DETACHED_PROCESS and
// CREATE_NEW_PROCESS_GROUP keep it alive after a short-lived command exits.
func spawnStager(exe string) error {
	cmd := exec.Command(exe, HiddenStageCommand)
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x00000008 | 0x00000200,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
