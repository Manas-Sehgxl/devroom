//go:build unix

package agents

import (
	"os/exec"
	"syscall"
)

// ownGroup lets Devroom stop the agent together with the programs that it started.
func ownGroup(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGTERM) }
}
