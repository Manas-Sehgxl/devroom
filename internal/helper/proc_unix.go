//go:build unix

package helper

import (
	"os/exec"
	"syscall"
)

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
