package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
}

func TestStandardOutRedirectOperator(t *testing.T) {
	t.Run("WritesStdoutToFile", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		var stdout, stderr bytes.Buffer
		// GIVEN an input line cmd with redirect operator > and file f1 that does not exist
		input := "echo hello > stdout.txt"

		// WHEN executing line
		err := execute(input, &stdout, &stderr)
		// THEN file is created and stdout is written to f1
		if err != nil {
			t.Fatalf("should not error: %v", err)
		}

		got, err := os.ReadFile("stdout.txt")
		want := "hello\n"

		if err != nil {
			t.Fatalf("could not open file: %v", err)
		}

		// Check the content
		if string(got) != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("CreatesNonExistentFileAndAppends", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		var stdout, stderr bytes.Buffer
		// GIVEN an input line cmd with redirect operator >> and file f1 that does not exist
		input := "echo hello >> stdout.txt"

		// WHEN executing line
		err := execute(input, &stdout, &stderr)
		// THEN file is created and stdout is written to f1
		if err != nil {
			t.Fatalf("should not error: %v", err)
		}

		got, err := os.ReadFile("stdout.txt")
		want := "hello\n"

		if err != nil {
			t.Fatalf("could not open file: %v", err)
		}

		// Check the content
		if string(got) != want {
			t.Errorf("got %q, want %q", got, want)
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
		// - stdout should write to f1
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
}

func TestRunPassesParsedArgumentsToEcho(t *testing.T) {
	t.Run("JoinsFragmentsAroundEmptyQuotes", func(t *testing.T) {
		stdout, _ := mustRunShell(t, "echo hello''world\n")

		if want := "$ helloworld\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("PreservesSpacesInsideSingleQuotes", func(t *testing.T) {
		stdout, _ := mustRunShell(t, "echo 'hello   world'\n")

		if want := "$ hello   world\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})
}

func TestExecutePreservesExternalArgumentBoundaries(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "print_args", "#!/bin/sh\nprintf '<%s>\\n' \"$@\"\n", PermExecutable)
	t.Setenv("PATH", dir)

	var stdout, stderr bytes.Buffer
	err := execute("print_args 'x y' z", &stdout, &stderr)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if got, want := stdout.String(), "<x y>\n<z>\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestRunDispatchesCommands(t *testing.T) {
	t.Run("DispatchesEcho", func(t *testing.T) {
		stdout, _ := mustRunShell(t, "echo Hello World\n")

		if want := "$ Hello World\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("DispatchesType", func(t *testing.T) {
		stdout, _ := mustRunShell(t, "type echo\n")

		if want := "$ echo is a shell builtin\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("TypeReportsEachArgument", func(t *testing.T) {
		stdout, _ := mustRunShell(t, "type echo type")

		if want := "$ echo is a shell builtin\ntype is a shell builtin\n"; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("ReportsUnknownCommand", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		// We are not writing the prompt to stderr so ignore from check
		stdout, stderr := mustRunShell(t, "invalid_command\n")

		// Two empty prompts: First is the invalid command not written to stdout
		// second empty is the REPL doing the second loop
		if stdout != "$ $ " {
			t.Fatalf("stdout should be empty: got %q", stdout)
		}

		want := "invalid_command: command not found\n"

		if stderr != want {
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
		stdout, _ := mustRunShell(t, "cd '"+missingDir+"'\n")

		// THEN the shell reports that the directory does not exist
		if want := "$ cd: " + missingDir + ": No such file or directory\n$ "; stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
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
		t.Chdir(t.TempDir())

		stdout, stderr := mustRunShell(t, "ls /nonexistant\n")

		if wantOut := "$ $ "; stdout != wantOut {
			t.Errorf("stdout = %q, want %q", stdout, wantOut)
		}

		if wantErr := "ls: cannot access '/nonexistant': No such file or directory\n"; stderr != wantErr {
			t.Errorf("stderr = %q, want %q", stderr, wantErr)
		}
	})
}

func TestRun(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "StopsAfterExit",
			input: "exit\n",
			want:  "$ ",
		},
		{
			name:  "PrintsPromptBeforeEOF",
			input: "",
			want:  "$ ",
		},
		{
			name:  "PromptsAgainAfterBlankLine",
			input: "\n",
			want:  "$ $ ",
		},
		{
			name:  "ExecutesFinalLineWithoutNewline",
			input: "echo Hello World",
			want:  "$ Hello World\n",
		},
		{
			name:  "ExecutesMultipleCommandsInOrder",
			input: "echo Hello World\n type echo\n",
			want:  "$ Hello World\n$ echo is a shell builtin\n$ ",
		},
		{
			// Tests graceful handling of unclosed single quote
			name:  "ContinuesAfterUnclosedSingleQuote",
			input: "echo 'unclosed\necho still running\n",
			want:  "$ error: illegal syntax provided: closing single quote not found\n$ still running\n$ ",
		},
		{
			// Tests graceful handling of unclosed double quote
			name:  "ContinuesAfterUnclosedDoubleQuote",
			input: "echo \"hello\necho still running\n",
			want:  "$ error: illegal syntax provided: closing double quote not found\n$ still running\n$ ",
		},
		{
			name:  "ContinuesAfterBackslashEnding",
			input: "echo hi\\\necho again\n",
			want:  "$ error: illegal syntax provided: last character cannot end in backslash\n$ again\n$ ",
		},
		{
			name:  "ContinuesAfterEmptyQuotedInput",
			input: "''\necho again\n",
			want:  "$ error: illegal syntax provided: empty input provided\n$ again\n$ ",
		},
		{
			name:  "ContinuesAfterFailedRedirect",
			input: "echo hi > /no/such/dir/f\n echo again\n",
			want:  "$ error: cannot redirect: open /no/such/dir/f: no such file or directory\n$ again\n$ ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, _ := mustRunShell(t, tc.input)

			if stdout != tc.want {
				t.Errorf("run(%q) stdout = %q, want %q", tc.input, stdout, tc.want)
			}
		})
	}
}

func mustRunShell(t *testing.T, input string) (stdout, stderr string) {
	t.Helper()

	var o, e bytes.Buffer
	if err := run(strings.NewReader(input), &o, &e); err != nil {
		t.Fatalf("run(%q): %v", input, err)
	}

	return o.String(), e.String()
}
