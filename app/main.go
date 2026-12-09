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
		"exit": func(args []string, out io.Writer) error { return handleExit() },
		"echo": handleEcho,
		"type": handleType,
		"pwd":  func(args []string, out io.Writer) error { return handlePwd(out) },
		"cd":   func(args []string, out io.Writer) error { return handleCd(args[0], out) },
	}
}

// execute parses a line and dispatches the requested command.
// It returns errExit to signal a normal shell exit.
func execute(line string, out io.Writer) error {
	cmd, r, err := ParseLine(line)
	if err != nil {
		return err
	}
	// This point inspect if a redirect is returned and write stdout to file
	// This is where the interception happens (TODO)
	if r != nil {
		// Redirect for now assume stdout
		// Assume redirect operator is > for now which by the contract creates a new
		// file each time and overwrites the content
		f, err := os.Create(r.file)
		defer f.Close()
		if err != nil {
			return err
		}
		out = f
	}

	if builtinCmd, found := builtinByID[cmd.Name]; found {
		err = builtinCmd(cmd.Args, out)
		return err
	}
	found, err := runCommand(cmd.Name, out, cmd.Args...)

	if !found {
		fmt.Fprintf(out, "%v: command not found\n", strings.TrimSpace(cmd.Name))
		return nil
	}

	if err != nil {
		return fmt.Errorf("executing command: %w", err)
	}
	return err
}

// run will read from in and write to out. We accept both the io.Reader and io.Writer interfaces
// for this as it means the dependecy injection allows swapping values making testing easier.
func run(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	for {
		// Routes the prompt through the out (writer)
		if _, err := fmt.Fprint(out, "$ "); err != nil {
			fmt.Fprintf(out, "prompt error: %v", err)
		}

		// Will block until user enters input and presses enter
		line, err := reader.ReadString('\n')

		if err != nil && err != io.EOF {
			fmt.Fprintf(out, "reading input: %s", err)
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
		execErr := execute(line, out)

		// Exit signal by user
		if errors.Is(execErr, errExit) {
			return nil
		}

		// Recoverable errors
		if errors.Is(execErr, ErrSyntax) {
			if _, writeErr := fmt.Fprintf(out, "error: %v\n", execErr); writeErr != nil {
				return writeErr
			}
			continue
		}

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
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "running shell program: %v\n", err)
		// Exit with non-zero status code to indicate failure
		os.Exit(1)
	}
}
