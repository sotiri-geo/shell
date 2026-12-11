package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandardOutRedirectOperator(t *testing.T) {
	t.Run("ShouldStdOutWriteToFile", func(t *testing.T) {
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

	t.Run("IgnoresWritingStdErrToFile", func(t *testing.T) {
		// GIVEN an a command not found input with > file f1
		t.Chdir(t.TempDir())
		t.Setenv("PATH", t.TempDir())
		input := "unknown hello > stdout.txt"
		var stdout, stderr bytes.Buffer

		// WHEN executing
		err := execute(input, &stdout, &stderr)
		// THEN file f1 is created with no data
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}

		got, err := os.ReadFile("stdout.txt")

		if len(got) != 0 {
			t.Errorf("file = %q, want empty", got)
		}
	})
	// TODO:Writes stdout to file and stderr to console
	t.Run("ShouldWritesStdoutToFileAndStdErrToConsole", func(t *testing.T) {
		t.Chdir(t.TempDir())

		stdout, stderr := mustRunShell(t, "ls /nonexistant > output.txt")

		got, err := os.ReadFile("output.txt")
		if err != nil {
			t.Fatalf("file should exist: %v", err)
		}

		if len(stdout) != 0 {
			t.Fatalf("should be empty buffer: got %q", stdout)
		}

		if wantOut := "$ error: executing command: runnning command ls: external command: exit status 2\n$ "; string(got) != wantOut {
			t.Errorf("output.txt data: %q, want %q", got, wantOut)
		}

		if wantErr := "ls: cannot access '/nonexistant': No such file or directory\n"; stderr != wantErr {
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
	writeFixture(t, dir, "print_args", "#!/bin/sh\nprintf '<%s>\\n' \"$@\"\n", 0o755)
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
		writeFixture(t, binDir, "pwd", "#!/bin/sh\necho EXTERNAL\n", 0o755)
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
		writeFixture(t, dir, "print_message", "#!/bin/sh\necho external\n", 0o755)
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

		stdout, stderr := mustRunShell(t, "ls /nonexistant")

		if wantOut := "$ error: executing command: runnning command ls: external command: exit status 2\n$ "; stdout != wantOut {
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
