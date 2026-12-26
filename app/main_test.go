package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRedirect(t *testing.T) {
	t.Run("WritesFromDifferentStreamsToSeparateFiles", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		writeFixture(t, dir, "f2", "first\n", PermReadWrite) // existing file f2
		writeFixture(t, dir, "partial", "#!/bin/sh\necho first\necho second >&2\nexit 1\n", PermExecutable)
		// GIVEN input redirecting stdout > to f1 and stderr >> to f2
		input := "partial > f1 2>> f2\n"
		// WHEN running REPL
		stdout, stderr := mustRunShell(t, input)
		// THEN
		if want := "$ $ "; stdout != want {
			t.Fatalf("cmd incorrectly written to stdout: got %q, want %q", stdout, want)
		}
		if want := ""; stderr != want {
			t.Fatalf("cmd incorrectly written to stderr: got %q, want %q", stdout, want)
		}
		// stdout writes to f1
		got, err := os.ReadFile("f1")
		if err != nil {
			t.Fatalf("should not error when opening file: %v", err)
		}

		if want := "first\n"; string(got) != want {
			t.Errorf("f1: got %q, want %q", string(got), want)
		}

		// stderr writes to f2
		got, err = os.ReadFile("f2")
		if err != nil {
			t.Fatalf("should not error when opening file: %v", err)
		}
		if want := "first\nsecond\n"; string(got) != want {
			t.Errorf("f2: got %q, want %q", string(got), want)
		}
	})
	t.Run("CreatesTwoFilesAndWritesFromSameStream", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		writeFixture(t, dir, "f1", "first\n", PermReadWrite) // existing file f1
		// GIVEN input redirecting stdout > to f1 and f2
		input := "echo hello > f1 > f2\n"
		// WHEN running REPL
		stdout, stderr := mustRunShell(t, input)
		// THEN
		if want := "$ $ "; stdout != want {
			t.Fatalf("cmd incorrectly written to stdout: got %q, want %q", stdout, want)
		}
		if want := ""; stderr != want {
			t.Fatalf("cmd incorrectly written to stderr: got %q, want %q", stdout, want)
		}
		// f1 is truncated as it exists but content is not written to
		got, err := os.ReadFile("f1")
		if err != nil {
			t.Fatalf("should not error when opening file: %v", err)
		}

		if want := ""; string(got) != want {
			t.Errorf("f1: got %q, want %q", string(got), want)
		}

		// stdout writes to f2
		got, err = os.ReadFile("f2")
		if err != nil {
			t.Fatalf("should not error when opening file: %v", err)
		}
		if want := "hello\n"; string(got) != want {
			t.Errorf("f2: got %q, want %q", string(got), want)
		}
	})
}

func TestStandardErrorRedirectOperator(t *testing.T) {
	t.Run("WritesOnlyStderrToFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		writeFixture(t, dir, "partial", "#!/bin/sh\necho out\necho err >&2\nexit 1\n", PermExecutable)
		// GIVEN input cmd with stderr redirect to file f1
		input := "partial 2> output.txt\n"
		// WHEN executing line
		stdout, stderr := mustRunShell(t, input)
		// THEN
		// - stderr not written to FD 1
		if len(stderr) != 0 {
			t.Fatalf("stderr content not redirected to file: %q", stderr)
		}

		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("cannot open file: %v", err)
		}

		// - stderr gets redirected to f1
		want := "err\n"
		if string(got) != want {
			t.Errorf("file content: got %q, want %q", string(got), want)
		}

		// - stdout doesn't leak to file
		wantStdout := "$ out\n$ "
		if stdout != wantStdout {
			t.Errorf("stdout: got %q, want %q", stdout, wantStdout)
		}
	})
	t.Run("CreatesNonExistentFileAndAppends", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		// GIVEN command c1
		writeFixture(t, dir, "partial", "#!/bin/sh\necho hello\necho world >&2\nexit 1\n", PermExecutable)
		t.Chdir(dir)
		// GIVEN an input line cmd with redirect operator 2>> and file f1 that does not exist
		input := "partial 2>> stderr.txt\n"

		// WHEN executing line
		stdout, stderr := mustRunShell(t, input)

		if stderr != "" {
			t.Fatalf("stderr should be empty: got %q", stderr)
		}
		// THEN file is created and stderr is written to f1
		got, err := os.ReadFile("stderr.txt")
		want := "world\n"

		if err != nil {
			t.Fatalf("could not open file: %v", err)
		}

		// Check the content
		if string(got) != want {
			t.Errorf("file content: got %q, want %q", got, want)
		}

		if wantOut := "$ hello\n$ "; stdout != wantOut {
			t.Errorf("stdout: got %q, want %q", stdout, wantOut)
		}
	})
	t.Run("AppendsOnlyStdErrContentToExistingFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		// GIVEN file f1
		writeFixture(t, dir, "output.txt", "hello\n", PermReadWrite)
		// GIVEN command c1
		writeFixture(t, dir, "partial", "#!/bin/sh\necho hello\necho world >&2\nexit 1\n", PermExecutable)
		wantWritten := "hello\nworld\n"
		// GIVEN input c1 with `2>>` redirect operator stderr to existing file f1
		input := "partial 2>> output.txt\n"

		// WHEN running REPL
		stdout, stderr := mustRunShell(t, input)

		// THEN
		// - stderr should append to f1
		// - stdout should write to console
		// - neither leak
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}

		if string(got) != wantWritten {
			t.Errorf("incorrect data written to file: got %q, want %q", string(got), wantWritten)
		}

		// REPL output includes prompt
		if wantOut := "$ hello\n$ "; stdout != wantOut {
			t.Errorf("stdout = %q, want %q", stdout, wantOut)
		}

		if wantErr := ""; stderr != wantErr {
			t.Errorf("stderr = %q, want %q", stderr, wantErr)
		}
	})
	t.Run("IgnoredAsOperatorWhenAdjoiningCharacter", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		// GIVEN a cmd with FD 2 not at start of word redirected to file f1
		input := "echo hello2> output.txt\n"
		// WHEN running REPL
		stdout, stderr := mustRunShell(t, input)
		// THEN
		// - 1 is parsed as a word rather than part of the operator
		// - stdout redirected to f1
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}
		if stderr != "" {
			t.Fatalf("stderr should be empty: got %q", stderr)
		}
		if stdout != "$ $ " {
			t.Fatalf("stdout should be empty: got %q", stdout)
		}

		if want := "hello2\n"; want != string(got) {
			t.Errorf("stdout: got %q, want %q", string(got), want)
		}
	})
	t.Run("WritesBuiltinErrorToFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		// GIVEN a builtin `cd` with a redirect stderr to file f1
		input := "cd missing 2> err.txt\n"

		// WHEN running shell
		stdout, stdin := mustRunShell(t, input)

		// THEN stderr written to f1
		got, err := os.ReadFile("err.txt")
		if err != nil {
			t.Fatalf("could not read file: %v", err)
		}

		if stdout != "$ $ " {
			t.Fatalf("stdout should be empty: got %q", stdout)
		}

		if stdin != "" {
			t.Fatalf("stdin not empty: %q", stdin)
		}

		if want := "cd: missing: No such file or directory\n"; string(got) != want {
			t.Errorf("got %q, want %q", string(got), want)
		}
	})
}

func TestStandardOutRedirectOperator(t *testing.T) {
	t.Run("WritesStdoutToFile", func(t *testing.T) {
		t.Chdir(t.TempDir())
		// GIVEN an input line cmd with redirect operator > and file f1 that does not exist
		input := "echo hello > stdout.txt\n"

		// WHEN running line
		stdout, _ := mustRunShell(t, input)

		// THEN file is created and stdout is written to f1
		got, err := os.ReadFile("stdout.txt")
		if err != nil {
			t.Fatalf("could not open file: %v", err)
		}

		if want := "hello\n"; string(got) != want {
			t.Errorf("file content: got %q, want %q", got, want)
		}

		// - nothing leaks to the console and the shell reports no error
		if want := "$ $ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})
	t.Run("CreatesNonExistentFileAndAppends", func(t *testing.T) {
		t.Chdir(t.TempDir())
		// GIVEN an input line cmd with redirect operator >> and file f1 that does not exist
		input := "echo hello >> stdout.txt\n"

		// WHEN running line
		stdout, _ := mustRunShell(t, input)

		// THEN file is created and stdout is written to f1
		got, err := os.ReadFile("stdout.txt")
		if err != nil {
			t.Fatalf("could not open file: %v", err)
		}

		if want := "hello\n"; string(got) != want {
			t.Errorf("file content: got %q, want %q", got, want)
		}

		// - nothing leaks to the console and the shell reports no error
		if want := "$ $ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("WritesStdoutToFileAndStdErrToConsole", func(t *testing.T) {
		// GIVEN a script s1 which writes to both stdout and stderr
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		// First command will write to stdout and the second to stderr '>&2'
		writeFixture(t, dir, "partial", "#!/bin/sh\necho out\necho err >&2\n", PermExecutable)
		wantWritten := "out\n"

		// WHEN executing s1 and redirecting stdout to file f1
		stdout, stderr := mustRunShell(t, "partial > output.txt\n")

		// THEN
		// - neither leak
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}

		// - stdout should write to f1
		if string(got) != wantWritten {
			t.Errorf("incorrect data written to file: got %q, want %q", string(got), wantWritten)
		}

		// REPL output includes prompt but cmd stdout not included
		if wantOut := "$ $ "; stdout != wantOut {
			t.Errorf("stdout = %q, want %q", stdout, wantOut)
		}

		// - stderr should write to console
		if wantErr := "err\n"; stderr != wantErr {
			t.Errorf("stderr = %q, want %q", stderr, wantErr)
		}
	})

	t.Run("ShouldNotReportNonZeroExitAsShellError", func(t *testing.T) {
		// GIVEN a script that writes to both streams and exits non-zero, like `cat good missing`
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		writeFixture(t, dir, "partial", "#!/bin/sh\necho out\necho err >&2\nexit 1\n", PermExecutable)

		// WHEN redirecting its stdout with the explicit 1> form
		stdout, stderr := mustRunShell(t, "partial 1> output.txt\n")

		// THEN stdout is in the file, stderr holds only the command's own message,
		// and the shell adds nothing of its own to stdout
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}

		if want := "out\n"; string(got) != want {
			t.Errorf("output.txt = %q, want %q", got, want)
		}

		if want := "$ $ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}

		if want := "err\n"; stderr != want {
			t.Errorf("stderr = %q, want %q", stderr, want)
		}
	})

	t.Run("AppendsOnlyStdOutContentToExistingFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		// GIVEN file f1
		writeFixture(t, dir, "output.txt", "hello\n", PermReadWrite)
		// GIVEN command c1
		writeFixture(t, dir, "partial", "#!/bin/sh\necho world\necho err >&2\nexit 1\n", PermExecutable)
		wantWritten := "hello\nworld\n"
		// GIVEN input c1 with `>>` redirect operator to existing file f1
		input := "partial >> output.txt\n"

		// WHEN running REPL
		stdout, stderr := mustRunShell(t, input)

		// THEN
		// - stdout should append to f1
		// - stderr should write to console
		// - neither leak
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}

		if string(got) != wantWritten {
			t.Errorf("incorrect data written to file: got %q, want %q", string(got), wantWritten)
		}

		// REPL output includes prompt
		if wantOut := "$ $ "; stdout != wantOut {
			t.Errorf("stdout = %q, want %q", stdout, wantOut)
		}

		if wantErr := "err\n"; stderr != wantErr {
			t.Errorf("stderr = %q, want %q", stderr, wantErr)
		}
	})
	t.Run("IgnoredAsOperatorWhenAdjoiningCharacter", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", dir)
		// GIVEN a cmd with FD 1 not at start of word redirected to file f1
		input := "echo hello1> output.txt\n"
		// WHEN running REPL
		stdout, stderr := mustRunShell(t, input)
		// THEN
		// - 1 is parsed as a word rather than part of the operator
		// - stdout redirected to f1
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}
		if stderr != "" {
			t.Fatalf("stderr should be empty: got %q", stderr)
		}
		if stdout != "$ $ " {
			t.Fatalf("stdout should be empty: got %q", stdout)
		}

		if want := "hello1\n"; want != string(got) {
			t.Errorf("stdout: got %q, want %q", string(got), want)
		}
	})
}

func TestRunPassesParsedArgumentsToEcho(t *testing.T) {
	t.Run("JoinsFragmentsAroundEmptyQuotes", func(t *testing.T) {
		// GIVEN an echo command with empty quotes between two fragments

		// WHEN running the line
		stdout, _ := mustRunShell(t, "echo hello''world\n")

		// THEN the fragments are joined into a single argument
		if want := "$ helloworld\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("PreservesSpacesInsideSingleQuotes", func(t *testing.T) {
		// GIVEN an echo command with a single-quoted argument containing repeated spaces

		// WHEN running the line
		stdout, _ := mustRunShell(t, "echo 'hello   world'\n")

		// THEN the spaces are preserved
		if want := "$ hello   world\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})
}

func TestExecuteErrors(t *testing.T) {
	t.Run("RedirectToUnwritablePathReturnsErrRedirect", func(t *testing.T) {
		// GIVEN a redirect to a file in a directory that does not exist
		var stdout, stderr bytes.Buffer

		// WHEN executing the line
		err := execute("echo hi > /no/such/dir/f", &stdout, &stderr)

		// THEN it returns ErrRedirect and the command does not run
		if !errors.Is(err, ErrRedirect) {
			t.Errorf("err = %v, want ErrRedirect", err)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout = %q, want empty", stdout.String())
		}
	})

	t.Run("MalformedInputReturnsErrSyntax", func(t *testing.T) {
		// GIVEN an echo command with an unclosed single quote
		var stdout, stderr bytes.Buffer

		// WHEN executing the line
		err := execute("echo 'unclosed", &stdout, &stderr)

		// THEN it returns ErrSyntax
		if !errors.Is(err, ErrSyntax) {
			t.Errorf("err = %v, want ErrSyntax", err)
		}
	})
}

func TestRunDispatchesCommands(t *testing.T) {
	t.Run("DispatchesEcho", func(t *testing.T) {
		// GIVEN an echo command with two arguments

		// WHEN running the line
		stdout, _ := mustRunShell(t, "echo Hello World\n")

		// THEN the echo builtin prints the arguments after the prompt
		if want := "$ Hello World\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("DispatchesType", func(t *testing.T) {
		// GIVEN a type command for a builtin

		// WHEN running the line
		stdout, _ := mustRunShell(t, "type echo\n")

		// THEN the type builtin reports it as a shell builtin
		if want := "$ echo is a shell builtin\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("TypeReportsEachArgument", func(t *testing.T) {
		// GIVEN a type command with two builtin names and no trailing newline

		// WHEN running the line
		stdout, _ := mustRunShell(t, "type echo type")

		// THEN each name is reported, with a single prompt because the input ends at EOF
		if want := "$ echo is a shell builtin\ntype is a shell builtin\n"; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("ReportsUnknownCommand", func(t *testing.T) {
		// GIVEN an empty PATH, so no external command can be found
		t.Setenv("PATH", t.TempDir())

		// WHEN running a command that does not exist
		stdout, stderr := mustRunShell(t, "invalid_command\n")

		// THEN stdout holds only the two prompts (before and after the command)
		// and the "command not found" message goes to stderr
		if stdout != "$ $ " {
			t.Fatalf("stdout should have two empty prompts: got %q", stdout)
		}

		if want := "invalid_command: command not found\n"; stderr != want {
			t.Errorf("got %q, want %q", stderr, want)
		}
	})

	t.Run("DispatchesBuiltinPwd", func(t *testing.T) {
		// GIVEN a known working directory and an empty directory on PATH
		dir := resolvedTempDir(t)
		t.Chdir(dir)
		t.Setenv("PATH", t.TempDir())

		// WHEN we execute pwd
		stdout, _ := mustRunShell(t, "pwd\n")

		// THEN the builtin prints the working directory
		if want := "$ " + dir + "\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("PrefersBuiltinPwdOverExternalCommand", func(t *testing.T) {
		// GIVEN a known working directory and a competing pwd executable on PATH
		dir := resolvedTempDir(t)
		t.Chdir(dir)
		binDir := t.TempDir()
		writeFixture(t, binDir, "pwd", "#!/bin/sh\necho EXTERNAL\n", PermExecutable)
		t.Setenv("PATH", binDir)

		// WHEN we execute pwd
		stdout, _ := mustRunShell(t, "pwd\n")

		// THEN the builtin prints the working directory
		if want := "$ " + dir + "\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("CdPrintsNoOutputOnSuccess", func(t *testing.T) {
		// GIVEN an existing absolute path and a different working directory
		targetDir := resolvedTempDir(t)
		t.Chdir(t.TempDir())

		// WHEN we execute cd with the absolute path
		stdout, _ := mustRunShell(t, "cd '"+targetDir+"'\n")

		// THEN the shell prints only the prompts
		if want := "$ $ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("PwdPrintsDirectoryAfterCd", func(t *testing.T) {
		// GIVEN an existing absolute path and a different working directory
		targetDir := resolvedTempDir(t)
		t.Chdir(t.TempDir())

		// WHEN we execute cd followed by pwd
		stdout, _ := mustRunShell(t, "cd '"+targetDir+"'\n pwd\n")

		// THEN pwd prints the new working directory
		if want := "$ $ " + targetDir + "\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("CdReportsMissingDirectory", func(t *testing.T) {
		// GIVEN a known working directory and a path that does not exist
		startDir := resolvedTempDir(t)
		t.Chdir(startDir)
		missingDir := filepath.Join(startDir, "missing")

		// WHEN we execute cd with the missing path
		stdout, stderr := mustRunShell(t, "cd '"+missingDir+"'\n")

		if want := "$ $ "; want != stdout {
			t.Fatalf("prompt should be empty: got %q", stdout)
		}

		// THEN the shell reports that the directory does not exist
		if want := "cd: " + missingDir + ": No such file or directory\n"; stderr != want {
			t.Errorf("stderr = %q, want %q", stderr, want)
		}
	})

	t.Run("RunsExternalCommand", func(t *testing.T) {
		// GIVEN an external executable on PATH that prints a message
		dir := t.TempDir()
		writeFixture(t, dir, "print_message", "#!/bin/sh\necho external\n", PermExecutable)
		t.Setenv("PATH", dir)

		// WHEN we run the external command
		stdout, _ := mustRunShell(t, "print_message hello")

		// THEN its stdout appears after the prompt
		if want := "$ external\n"; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("ContinuesAfterInvalidExternalCommand", func(t *testing.T) {
		// GIVEN ls pointed at a path that does not exist, so it exits non-zero
		t.Chdir(t.TempDir())

		// WHEN running the line
		stdout, stderr := mustRunShell(t, "ls /nonexistant\n")

		// THEN stderr holds only ls's own message and the shell adds nothing to stdout
		if wantOut := "$ $ "; stdout != wantOut {
			t.Errorf("stdout = %q, want %q", stdout, wantOut)
		}

		if wantErr := "ls: /nonexistant: No such file or directory\n"; stderr != wantErr {
			t.Errorf("stderr = %q, want %q", stderr, wantErr)
		}
	})
}

func TestRun(t *testing.T) {
	testCases := []struct {
		name       string
		input      string
		wantStdout string
		wantStderr string
	}{
		{
			name:       "StopsAfterExit",
			input:      "exit\n",
			wantStdout: "$ ",
			wantStderr: "",
		},
		{
			name:       "PrintsPromptBeforeEOF",
			input:      "",
			wantStdout: "$ ",
			wantStderr: "",
		},
		{
			name:       "PromptsAgainAfterBlankLine",
			input:      "\n",
			wantStdout: "$ $ ",
			wantStderr: "",
		},
		{
			name:       "ExecutesFinalLineWithoutNewline",
			input:      "echo Hello World",
			wantStdout: "$ Hello World\n",
			wantStderr: "",
		},
		{
			name:       "ExecutesMultipleCommandsInOrder",
			input:      "echo Hello World\n type echo\n",
			wantStdout: "$ Hello World\n$ echo is a shell builtin\n$ ",
			wantStderr: "",
		},
		{
			// Tests graceful handling of unclosed single quote
			name:       "ContinuesAfterUnclosedSingleQuote",
			input:      "echo 'unclosed\necho still running\n",
			wantStdout: "$ $ still running\n$ ",
			wantStderr: "error: illegal syntax provided: closing single quote not found\n",
		},
		{
			// Tests graceful handling of unclosed double quote
			name:       "ContinuesAfterUnclosedDoubleQuote",
			input:      "echo \"hello\necho still running\n",
			wantStdout: "$ $ still running\n$ ",
			wantStderr: "error: illegal syntax provided: closing double quote not found\n",
		},
		{
			name:       "ContinuesAfterBackslashEnding",
			input:      "echo hi\\\necho again\n",
			wantStdout: "$ $ again\n$ ",
			wantStderr: "error: illegal syntax provided: last character cannot end in backslash\n",
		},
		{
			name:       "ContinuesAfterEmptyQuotedInput",
			input:      "''\necho again\n",
			wantStdout: "$ $ again\n$ ",
			wantStderr: "error: illegal syntax provided: empty input provided\n",
		},
		{
			name:       "ContinuesAfterFailedRedirect",
			input:      "echo hi > /no/such/dir/f\n echo again\n",
			wantStdout: "$ $ again\n$ ",
			wantStderr: "error: cannot redirect: open /no/such/dir/f: no such file or directory\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN the case's input lines

			// WHEN running the shell over them
			stdout, stderr := mustRunShell(t, tc.input)

			// THEN stdout & stderr is the expected prompts and output
			if stdout != tc.wantStdout {
				t.Errorf("run(%q) stdout = %q, want %q", tc.input, stdout, tc.wantStdout)
			}

			if stderr != tc.wantStderr {
				t.Errorf("run(%q) stderr = %q, want %q", tc.input, stderr, tc.wantStderr)
			}
		})
	}

	t.Run("ContinuesAfterCdWithNoArg", func(t *testing.T) {
		// GIVEN an input cmd cd with empty args, directly followed by pwd
		dir := resolvedTempDir(t)
		t.Setenv("HOME", dir)
		input := "cd\npwd\n"
		// WHEN running shell
		stdout, stderr := mustRunShell(t, input)
		// THEN REPL should default to HOME and print out that path

		if stderr != "" {
			t.Fatalf("stderr not empty: got %q", stderr)
		}

		want := fmt.Sprintf("$ $ %s\n$ ", dir)
		if stdout != want {
			t.Errorf("got %q, want %q", stdout, want)
		}
	})
	t.Run("ContinuesAfterCdWithFilename", func(t *testing.T) {
		// GIVEN an input cmd cd with filename args, directly followed by echo
		dir := t.TempDir()
		t.Chdir(dir)
		input := "cd unknown\necho again\n"
		// WHEN running shell
		stdout, stderr := mustRunShell(t, input)
		// THEN REPL should default to HOME and print out that path

		if want := "cd: unknown: No such file or directory\n"; stderr != want {
			t.Errorf("stderr: got %q, want %q", stderr, want)
		}

		if want := "$ $ again\n$ "; stdout != want {
			t.Errorf("stdout: got %q, want %q", stdout, want)
		}
	})
	t.Run("PreservesExternalArgBoundaries", func(t *testing.T) {
		// GIVEN an external executable on PATH that prints each argument in angle brackets
		dir := t.TempDir()
		writeFixture(t, dir, "print_args", "#!/bin/sh\nprintf '<%s>\\n' \"$@\"\n", PermExecutable)
		t.Setenv("PATH", dir)

		// WHEN running it with a quoted argument containing a space and a plain argument
		stdout, _ := mustRunShell(t, "print_args 'x y' z\n")

		// THEN the quoted argument is passed as one argument and the plain one as another
		if want := "$ <x y>\n<z>\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})
}

func TestApplyRedirects(t *testing.T) {
	t.Run("WithoutRedirects", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		outW, errW, cleanup, err := applyRedirects(nil, &stdout, &stderr)
		if err != nil {
			t.Fatal(err)
		}
		defer cleanup()

		if outW != &stdout {
			t.Error("expected original stdout")
		}

		if errW != &stderr {
			t.Error("expected original stderr")
		}
	})

	t.Run("CreatesFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		// GIVEN an input cmd that redirects stdout to created file f1
		var stdout, stderr bytes.Buffer
		redirects := []Redirect{{FD: 1, Path: "output.txt"}}

		// WHEN applying redirects
		outW, errW, cleanup, err := applyRedirects(redirects, &stdout, &stderr)
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}
		defer cleanup()

		// THEN writes to stdout are redirected to f1
		if _, err := io.WriteString(outW, "hello"); err != nil {
			t.Fatalf("writing to file: %v", err)
		}
		// Confirm the write persisted to file
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("opening file: %v", err)
		}
		if want := "hello"; string(got) != want {
			t.Errorf("content not written to file: got %q, want %q", string(got), want)
		}
		if errW != &stderr {
			t.Error("expected original stderr")
		}
	})

	t.Run("TruncatesFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		writeFixture(t, dir, "output.txt", "hello", PermReadWrite)
		// GIVEN an input cmd that redirects stdout to existing file f1
		var stdout, stderr bytes.Buffer
		redirects := []Redirect{{FD: 1, Path: "output.txt"}}
		// WHEN applying redirects
		outW, errW, cleanup, err := applyRedirects(redirects, &stdout, &stderr)
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}
		defer cleanup()

		// THEN existing file f1 is truncated and new contents written
		if _, err := io.WriteString(outW, "bye"); err != nil {
			t.Fatalf("writing to file: %v", err)
		}
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("opening file: %v", err)
		}
		if want := "bye"; string(got) != want {
			t.Errorf("file not truncated before written to file: got %q, want %q", string(got), want)
		}
		if errW != &stderr {
			t.Error("expected original stderr")
		}
	})

	t.Run("AppendsToFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		writeFixture(t, dir, "output.txt", "hello", PermReadWrite)
		// GIVEN an input cmd that redirects stdout to existing file f1 with append mode
		var stdout, stderr bytes.Buffer
		redirects := []Redirect{{FD: 1, Path: "output.txt", Append: true}}
		// WHEN applying redirects
		outW, errW, cleanup, err := applyRedirects(redirects, &stdout, &stderr)
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}
		defer cleanup()

		// THEN existing file f1 has content appended to EOF
		if _, err := io.WriteString(outW, " world"); err != nil {
			t.Fatalf("writing to file: %v", err)
		}
		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("opening file: %v", err)
		}
		if want := "hello world"; string(got) != want {
			t.Errorf("file not truncated before written to file: got %q, want %q", string(got), want)
		}
		if errW != &stderr {
			t.Error("expected original stderr")
		}
	})
	t.Run("RedirectsStderr", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		// GIVEN an input cmd that redirects stderr to file f1
		var stdout, stderr bytes.Buffer
		redirects := []Redirect{{FD: 2, Path: "err.txt"}}
		// WHEN applying redirects
		outW, errW, cleanup, err := applyRedirects(redirects, &stdout, &stderr)
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}
		defer cleanup()

		// THEN content of stderr is written to file
		if _, err := io.WriteString(errW, "mistake"); err != nil {
			t.Fatalf("writing to file: %v", err)
		}
		got, err := os.ReadFile("err.txt")
		if err != nil {
			t.Fatalf("opening file: %v", err)
		}
		if want := "mistake"; string(got) != want {
			t.Errorf("file not truncated before written to file: got %q, want %q", string(got), want)
		}
		if outW != &stdout {
			t.Error("expected original stdout")
		}
	})
	t.Run("FailedRedirect", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		// GIVEN an input cmd that redirects stdout to filepath that is non-existant
		var stdout, stderr bytes.Buffer
		redirects := []Redirect{{FD: 1, Path: "unknown/output.txt"}}
		// WHEN applying redirects
		outW, errW, cleanup, err := applyRedirects(redirects, &stdout, &stderr)
		// THEN error value returned matched ErrRedirect
		if !errors.Is(err, ErrRedirect) {
			t.Errorf("error value not ErrRedirect: got %v", err)
		}
		defer cleanup()
		if outW != &stdout {
			t.Error("expected original stdout")
		}

		if errW != &stderr {
			t.Error("expected original stderr")
		}
	})
	t.Run("ClosesFilesOnFailure", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		// GIVEN an input cmd that redirects stdout and stderr to file f1
		// under a path that exists and f2 under a path that is non-existant
		var stdout, stderr bytes.Buffer
		redirects := []Redirect{{FD: 1, Path: "output.txt"}, {FD: 2, Path: "unknown/err.txt"}}
		// WHEN applying redirects
		outW, errW, cleanup, err := applyRedirects(redirects, &stdout, &stderr)

		// THEN all open files are immediately closed with early return
		if !errors.Is(err, ErrRedirect) {
			t.Errorf("error value not ErrRedirect: got %v", err)
		}
		defer cleanup()
		// Test that outW is closed and can't be written to
		if _, err := io.WriteString(outW, "hello"); !errors.Is(err, os.ErrClosed) {
			t.Errorf("file not closed during cleanup: got %v", err)
		}
		// Test that f2 is never created
		if _, err := os.Stat(redirects[1].Path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("expected file not to exist, got %v", err)
		}
		if errW != &stderr {
			t.Error("expect original stderr")
		}
	})
}

func mustRunShell(t *testing.T, input string) (stdout, stderr string) {
	t.Helper()

	var o, e bytes.Buffer
	if err := run(strings.NewReader(input), &o, &e); err != nil {
		t.Fatalf("run(%q): %v", input, err)
	}

	return o.String(), e.String()
}
