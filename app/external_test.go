package main

import (
	"bytes"
	"testing"
)

func TestRunCommand(t *testing.T) {
	t.Run("WritesCommandStdout", func(t *testing.T) {
		// GIVEN an executable on PATH that writes a message to stdout
		dir := t.TempDir()
		writeFixture(t, dir, "print_message", "#!/bin/sh\necho external\n", 0o755)
		t.Setenv("PATH", dir)

		// WHEN we run the command
		// THEN its message is written to the stdout buffer
		assertCommandOutput(t, "print_message", "external\n")
	})

	t.Run("ReportsMissingCommand", func(t *testing.T) {
		// GIVEN an empty PATH
		t.Setenv("PATH", t.TempDir())

		var stdout, stderr bytes.Buffer
		// WHEN we run a command that does not exist
		found, err := runCommand("invalid_command", &stdout, &stderr)
		// THEN it is reported as not found, without an error
		if err != nil {
			t.Fatalf("runCommand: %v", err)
		}
		if found {
			t.Error("found missing command")
		}
	})

	t.Run("IgnoresExecutableOutsidePath", func(t *testing.T) {
		// GIVEN an executable in a directory that is not on PATH
		dir := t.TempDir()
		writeFixture(t, dir, "mytool", "#!/bin/sh\nexit 0\n", 0o755)
		t.Setenv("PATH", t.TempDir())

		var stdout, stderr bytes.Buffer
		// WHEN we run it by name
		found, err := runCommand("mytool", &stdout, &stderr)
		// THEN it is reported as not found, without an error
		if err != nil {
			t.Fatalf("runCommand: %v", err)
		}
		if found {
			t.Error("found executable outside PATH")
		}
	})

	t.Run("PassesArgumentsInOrder", func(t *testing.T) {
		// GIVEN an executable on PATH that prints each argument on its own line
		dir := t.TempDir()
		writeFixture(t, dir, "print_args", "#!/bin/sh\nprintf '%s\\n' \"$@\"\n", 0o755)
		t.Setenv("PATH", dir)

		// WHEN we run it with the arguments hello and world
		// THEN it receives them in the same order
		assertCommandOutput(t, "print_args", "hello\nworld\n", "hello", "world")
	})

	t.Run("CatConcatenatesFilesInArgumentOrder", func(t *testing.T) {
		// GIVEN two files in the working directory
		dir := t.TempDir()
		t.Chdir(dir)
		writeFixture(t, dir, "file1", "mango chutney.", 0o644)
		writeFixture(t, dir, "file2", "blueberry pineapple.", 0o644)

		// WHEN we run cat with both file names
		// THEN their contents are concatenated in argument order
		assertCommandOutput(t, "cat", "mango chutney.blueberry pineapple.", "file1", "file2")
	})
}

func assertCommandOutput(t *testing.T, name, want string, args ...string) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	found, err := runCommand(name, &stdout, &stderr, args...)
	if err != nil {
		t.Fatalf("runCommand(%q, %q): %v", name, args, err)
	}
	if !found {
		t.Fatalf("command %q not found", name)
	}
	if got := stdout.String(); got != want {
		t.Errorf("command %q stdout = %q, want %q", name, got, want)
	}
}
