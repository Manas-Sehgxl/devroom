//go:build !unix

package helper

import (
	"os"
	"os/exec"
)

func alive(pid int) bool {
	p, err := os.FindProcess(pid)
	if err == nil {
		p.Release()
	}
	return err == nil
}

func detach(*exec.Cmd) {}
