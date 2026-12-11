package main

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
)

var ErrExternalCommand = errors.New("external command")

func runCommand(name string, stdout, stderr io.Writer, arg ...string) (found bool, err error) {
	if execPath, found := findExecutable(name, "PATH"); found {

		command := filepath.Base(execPath)
		cmd := exec.Command(command, arg...)
		cmd.Stdout = stdout
		cmd.Stderr = stderr

		if err = cmd.Run(); err != nil {
			// Ignore grouping ExitErros to ErrExternalCommand
			if _, ok := errors.AsType[*exec.ExitError](err); ok {
				return true, nil
			}
			return true, fmt.Errorf("runnning command %v: %w: %w", name, ErrExternalCommand, err)
		}
		return true, nil
	}
	return false, nil
}
