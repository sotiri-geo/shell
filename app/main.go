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
		"exit": nil,
		"echo": handleEcho,
		"type": handleType,
		"pwd":  func(args []string, out io.Writer) error { return handlePwd(out) },
		"cd":   func(args []string, out io.Writer) error { return handleCd(args[0], out) },
	}
}

// execute accepts the unparsed user input text and routes to the requested command.
// It returns to the caller a shouldExit boolean which is true if
// the exit command was requested and any errors when writing output to writer.
func execute(line string, out io.Writer) (shouldExit bool, err error) {
	cmd, err := ParseLine(line)
	if err != nil {
		return false, err
	}

	if builtinCmd, found := builtinByID[cmd.Name]; found {
		if cmd.Name == "exit" {
			return true, nil
		}
		err = builtinCmd(cmd.Args, out)
		return false, err
	}
	found, err := runCommand(cmd.Name, out, cmd.Args...)

	if !found {
		fmt.Fprintf(out, "%v: command not found\n", strings.TrimSpace(cmd.Name))
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("executing command: %w", err)
	}
	return false, err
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
		shouldExit, execErr := execute(line, out)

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

		if shouldExit || err == io.EOF {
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
