package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type builtin func(args []string, out io.Writer) error

var builtinByID map[string]builtin

func init() {
	builtinByID = map[string]builtin{
		"exit": handleExit,
		"echo": handleEcho,
		"type": handleType,
		"pwd":  handlePwd,
		"cd":   handleCd,
	}
}

// isRecoverable signals whether an error value is recoverable
// in the REPL
func isRecoverable(err error) bool {
	return errors.Is(err, ErrSyntax) || errors.Is(err, ErrRedirect) || errors.Is(err, ErrExternalCommand)
}

// openRedirect handles creating/opening files with the correct perms as
// well as forwarding the Append restriction from Redirect to the returned file
func openRedirect(r Redirect) (*os.File, error) {
	flags := os.O_CREATE | os.O_WRONLY

	if r.Append {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	return os.OpenFile(r.Path, flags, PermReadWrite)
}

func applyRedirects(rs []Redirect, stdout, stderr io.Writer) (outW, errW io.Writer, cleanup func(), err error) {
	if len(rs) == 0 {
		return stdout, stderr, func() {}, nil
	}
	files := make([]*os.File, 0, len(rs))
	cleanup = func() {
		for _, f := range files {
			f.Close()
		}
	}
	for _, redirect := range rs {
		f, err := openRedirect(redirect)
		// Ownership of cleanup when error is returned should not be
		// fowarded to the caller - handled within this helper prior to returning
		if err != nil {
			cleanup()
			return stdout, stderr, func() {}, fmt.Errorf("%w: %w", ErrRedirect, err)
		}
		files = append(files, f)
		switch redirect.FD {
		case 1:
			stdout = f
		case 2:
			stderr = f
		}
	}

	return stdout, stderr, cleanup, nil
}

// execute parses a line and dispatches the requested command.
// It accepts both a writer to stdout and stderr. It returns errExit
// to signal a normal shell exit.
func execute(line string, stdout, stderr io.Writer) error {
	cmd, err := ParseLine(line)
	if err != nil {
		return err
	}
	for _, redirect := range cmd.Redirects {
		f, err := openRedirect(redirect)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrRedirect, err)
		}
		defer f.Close()
		switch redirect.FD {
		case 1:
			stdout = f
		case 2:
			stderr = f
		}
	}

	if builtinCmd, found := builtinByID[cmd.Name]; found {
		if err := builtinCmd(cmd.Args, stdout); err != nil {
			if errors.Is(err, errExit) {
				return err
			}
			// Any errors returned from builtins should be redirected to stderr
			if _, writeErr := fmt.Fprintf(stderr, "%s: %s\n", cmd.Name, err); writeErr != nil {
				return writeErr
			}
		}
		return nil
	}
	found, err := runCommand(cmd.Name, stdout, stderr, cmd.Args...)

	if !found {
		fmt.Fprintf(stderr, "%v: command not found\n", strings.TrimSpace(cmd.Name))
		return nil
	}

	if err != nil {
		return fmt.Errorf("executing command: %w", err)
	}
	return err
}

// run will read from in and write to out. We accept both the io.Reader and io.Writer interfaces
// for this as it means the dependecy injection allows swapping values making testing easier.
func run(in io.Reader, stdout, stderr io.Writer) error {
	reader := bufio.NewReader(in)
	for {
		// Routes the prompt through the out (writer)
		if _, err := fmt.Fprint(stdout, "$ "); err != nil {
			fmt.Fprintf(stdout, "prompt error: %v", err)
		}

		// Will block until user enters input and presses enter
		line, err := reader.ReadString('\n')

		if err != nil && err != io.EOF {
			fmt.Fprintf(stdout, "reading input: %s", err)
			return err
		}
		// Early return if we reach EOF and no more bytes to read
		if err == io.EOF && len(line) == 0 {
			return nil
		}

		// This is reached when there is text to be printed regardless
		// of if we recieved an io.EOF
		line = strings.TrimSpace(line)
		// When nothing is parsed it should continue for another prompt
		if len(line) == 0 {
			continue
		}
		execErr := execute(line, stdout, stderr)

		// Exit signal by user
		if errors.Is(execErr, errExit) {
			return nil
		}

		// Recoverable errors
		if isRecoverable(execErr) {
			if _, writeErr := fmt.Fprintf(stderr, "error: %v\n", execErr); writeErr != nil {
				return writeErr
			}
			continue
		}

		// Unrecoverable errors
		if execErr != nil {
			return execErr
		}

		if err == io.EOF {
			return nil
		}
	}
}

func main() {
	// We need to create the loop phase of this execution
	if err := run(os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "running shell program: %v\n", err)
		// Exit with non-zero status code to indicate failure
		os.Exit(1)
	}
}
