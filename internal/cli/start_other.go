//go:build !windows

package cli

func doubleClicked() bool { return false }

func hide(...string) error { return nil }
