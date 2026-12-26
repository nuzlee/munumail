//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func spawnBackground() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var args []string
	for _, a := range os.Args[1:] {
		if a == "--background" {
			continue
		}
		args = append(args, a)
	}
	cmd := exec.Command(exe, args...)
	return cmd.Start()
}
