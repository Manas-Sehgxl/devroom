//go:build !unix

package agents

import "os/exec"

func ownGroup(*exec.Cmd) {}
