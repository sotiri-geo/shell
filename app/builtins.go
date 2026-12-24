package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	PermExecutable = 0o755
	PermReadWrite  = 0o666
)

var errExit = errors.New("signal to exit program")

type userError struct {
	msg string
	err error
}

func (e *userError) Error() string {
	return e.msg
}

func (e *userError) Unwrap() error {
	return e.err
}

// handleExit returns exit error
func handleExit(_ []string, _ io.Writer) error {
	return errExit
}

// handleEcho will write args directly to out
func handleEcho(args []string, out io.Writer) error {
	// Using Fprintf for consistency so its obvious when printing a new line
	_, err := fmt.Fprintf(out, "%s\n", strings.Join(args, " "))
	return err
}

// handleType will separate args by whitespace
// and loop over each string, writing cmd output writer
// each time identifying if an arg element is a builtin
// or is an external executable found in PATH
func handleType(args []string, out io.Writer) error {
	var err error
	for _, arg := range args {
		if _, found := builtinByID[arg]; found {
			_, err = fmt.Fprintf(out, "%s is a shell builtin\n", arg)
			if err != nil {
				return err
			}
		} else {
			// This needs expanding to search across dir's listed in PATH
			if path, found := findExecutable(arg, "PATH"); found {
				if _, err = fmt.Fprintf(out, "%s is %s\n", arg, path); err != nil {
					return err
				}
				continue
			}
			fmt.Fprintf(out, "%s: not found\n", arg)
		}
	}
	return err
}

// handlePwd will write to out the current working directory of the process
func handlePwd(_ []string, out io.Writer) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s\n", cwd)

	return nil
}

// handleCd changes to the path defined in the first index of args, the
// rest are ignored. When args is nil or empty, path is defaulted to $HOME
func handleCd(args []string, _ io.Writer) error {
	if args == nil || len(args) == 0 {
		return os.Chdir(os.Getenv("HOME"))
	}
	dir := args[0]
	// reroute to $HOME path
	if dir == "~" {
		return os.Chdir(os.Getenv("HOME"))
	}
	if err := os.Chdir(dir); err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, fs.ErrPermission) {
			return &userError{msg: dir + ": No such file or directory", err: err}
		}
		return err
	}
	return nil
}

// findExecutable returns the first executable path for `name`.
// For example if the first executable path of `mytool` in PATH is `file/to/bin` then
// execPath would return file/to/bin/mytool. For relative path ".", we join the file separator
// i.e. `./mytool`.
func findExecutable(name, pathEnv string) (execPath string, found bool) {
	path := os.Getenv(pathEnv)

	// Order matters, we return the first found executable path for name
	for _, dir := range filepath.SplitList(path) {
		execPath := filepath.Join(dir, name)
		// Explictly constructing path for relative path as
		// its not handled in filepath.Join
		if dir == "." {
			execPath = strings.Join([]string{dir, name}, "/")
		}
		fi, err := os.Stat(execPath)

		if err == nil && fi.Mode().Perm() == PermExecutable {
			return execPath, true
		}
	}

	return "", false
}
