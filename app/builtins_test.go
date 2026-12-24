package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestEchoJoinsArguments(t *testing.T) {
	// GIVEN two arguments, hello and world
	var output bytes.Buffer
	// WHEN calling handleEcho with them
	if err := handleEcho([]string{"hello", "world"}, &output); err != nil {
		t.Fatalf("handleEcho: %v", err)
	}
	// THEN it prints them joined by a space and followed by a newline
	if got, want := output.String(), "hello world\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestType(t *testing.T) {
	// GIVEN an empty PATH, so only builtins can be found
	t.Setenv("PATH", t.TempDir())

	testCases := []struct {
		name string
		args []string
		want string
	}{
		{name: "IdentifiesEchoAsBuiltin", args: []string{"echo"}, want: "echo is a shell builtin\n"},
		{name: "IdentifiesExitAsBuiltin", args: []string{"exit"}, want: "exit is a shell builtin\n"},
		{name: "IdentifiesTypeAsBuiltin", args: []string{"type"}, want: "type is a shell builtin\n"},
		{name: "IdentifiesPwdAsBuiltin", args: []string{"pwd"}, want: "pwd is a shell builtin\n"},
		{name: "IdentifiesCdAsBuiltin", args: []string{"cd"}, want: "cd is a shell builtin\n"},
		{
			name: "ReportsMultipleBuiltinsInOrder",
			args: []string{"type", "echo"},
			want: "type is a shell builtin\necho is a shell builtin\n",
		},
		{
			name: "ReportsUnknownCommand",
			args: []string{"invalid_command"},
			want: "invalid_command: not found\n",
		},
		{
			name: "ReportsBuiltinThenUnknownCommand",
			args: []string{"echo", "invalid_command"},
			want: "echo is a shell builtin\ninvalid_command: not found\n",
		},
		{
			name: "ReportsUnknownCommandThenBuiltin",
			args: []string{"invalid_command", "echo"},
			want: "invalid_command: not found\necho is a shell builtin\n",
		},
		{
			name: "ReportsMultipleUnknownCommandsInOrder",
			args: []string{"invalid_command", "banana"},
			want: "invalid_command: not found\nbanana: not found\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			// WHEN calling handleType with the case's names
			if err := handleType(tc.args, &output); err != nil {
				t.Fatalf("handleType(%q): %v", tc.args, err)
			}
			// THEN each name is reported, in order, as a builtin or as not found
			if got := output.String(); got != tc.want {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTypeReportsExecutablePath(t *testing.T) {
	// GIVEN a directory on PATH with an executable named mytool
	dir := t.TempDir()
	executable := writeFixture(t, dir, "mytool", "#!/bin/sh\nexit 0\n", PermExecutable)
	t.Setenv("PATH", dir)

	testCases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "WithOneArg",
			args: []string{"mytool"},
			want: fmt.Sprintf("mytool is %s\n", executable),
		},
		{
			name: "FollowedByBuiltinCommand",
			args: []string{"mytool", "echo"},
			want: fmt.Sprintf("mytool is %s\necho is a shell builtin\n", executable),
		},
		{
			name: "FollowedByExternalCommand",
			args: []string{"mytool", "mytool"},
			want: fmt.Sprintf("mytool is %s\nmytool is %s\n", executable, executable),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			// WHEN calling handleType with mytool
			if err := handleType(tc.args, &output); err != nil {
				t.Fatalf("handleType: %v", err)
			}
			// THEN type prints the path to mytool
			if got := output.String(); got != tc.want {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFindExecutable(t *testing.T) {
	const command = "mytool"
	const script = "#!/bin/sh\nexit 0\n"
	separator := string(os.PathListSeparator)

	t.Run("FindsExecutableInFirstDirectory", func(t *testing.T) {
		// GIVEN the first directory on PATH contains mytool
		dir := t.TempDir()
		want := writeFixture(t, dir, command, script, PermExecutable)
		t.Setenv("PATH", dir)

		assertExecutablePath(t, command, want)
	})

	t.Run("SearchesNextDirectoryWhenCommandIsMissing", func(t *testing.T) {
		// GIVEN mytool is only in the second directory on PATH
		first, second := t.TempDir(), t.TempDir()
		want := writeFixture(t, second, command, script, 0o755)
		t.Setenv("PATH", strings.Join([]string{first, second}, separator))

		assertExecutablePath(t, command, want)
	})

	t.Run("SkipsNonExecutableWithSameName", func(t *testing.T) {
		// GIVEN PATH lists a non-executable mytool before an executable mytool
		first, second := t.TempDir(), t.TempDir()
		writeFixture(t, first, command, script, 0o644)
		want := writeFixture(t, second, command, script, 0o755)
		t.Setenv("PATH", strings.Join([]string{first, second}, separator))

		assertExecutablePath(t, command, want)
	})

	t.Run("ReturnsFirstExecutableOnPath", func(t *testing.T) {
		// GIVEN both directories on PATH contain an executable named mytool
		first, second := t.TempDir(), t.TempDir()
		want := writeFixture(t, first, command, script, 0o755)
		writeFixture(t, second, command, script, 0o755)
		t.Setenv("PATH", strings.Join([]string{first, second}, separator))

		assertExecutablePath(t, command, want)
	})

	t.Run("ReportsCommandMissingWhenFileIsNotExecutable", func(t *testing.T) {
		// GIVEN the only matching file on PATH is non-executable
		dir := t.TempDir()
		writeFixture(t, dir, command, script, 0o644)
		t.Setenv("PATH", dir)

		assertExecutablePath(t, command, "")
	})

	t.Run("SearchesPastLeadingEmptyPathEntry", func(t *testing.T) {
		// GIVEN PATH starts with an empty entry before the directory containing mytool
		t.Chdir(t.TempDir())
		dir := t.TempDir()
		want := writeFixture(t, dir, command, script, 0o755)
		t.Setenv("PATH", separator+dir)

		assertExecutablePath(t, command, want)
	})

	t.Run("FindsExecutableWithTrailingEmptyPathEntry", func(t *testing.T) {
		// GIVEN PATH ends with an empty entry after the directory containing mytool
		t.Chdir(t.TempDir())
		dir := t.TempDir()
		want := writeFixture(t, dir, command, script, 0o755)
		t.Setenv("PATH", dir+separator)

		assertExecutablePath(t, command, want)
	})

	t.Run("ReturnsDotSlashForCurrentDirectory", func(t *testing.T) {
		// GIVEN an executable in the current directory and a relative PATH entry of "."
		dir := t.TempDir()
		t.Chdir(dir)
		writeFixture(t, dir, command, script, 0o755)
		t.Setenv("PATH", ".")

		assertExecutablePath(t, command, "./"+command)
	})
}

func assertExecutablePath(t *testing.T, command, wantPath string) {
	t.Helper()

	// WHEN calling findExecutable with the command name and PATH
	got, found := findExecutable(command, "PATH")

	// THEN it reports whether the command was found and returns the expected path
	wantFound := wantPath != ""
	if got != wantPath || found != wantFound {
		t.Errorf("findExecutable(%q, \"PATH\") = (%q, %t), want (%q, %t)", command, got, found, wantPath, wantFound)
	}
}

func TestPwdPrintsWorkingDirectory(t *testing.T) {
	// GIVEN a known working directory
	dir := resolvedTempDir(t)
	t.Chdir(dir)

	var output bytes.Buffer
	// WHEN calling handlePwd
	if err := handlePwd(nil, &output); err != nil {
		t.Fatalf("handlePwd: %v", err)
	}
	// THEN it writes the current working directory followed by a newline
	if got, want := output.String(), dir+"\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestCd(t *testing.T) {
	// GIVEN a starting directory, a missing path, and a separate directory set as HOME
	startDir := resolvedTempDir(t)
	targetDir := resolvedTempDir(t)
	readableFile := "readableFile"
	writeFixture(t, startDir, readableFile, "hello world\n", PermReadWrite)
	missingDir := filepath.Join(startDir, "missing")
	t.Setenv("HOME", targetDir)

	testCases := []struct {
		name    string
		args    []string
		wantDir string
		err     error
	}{
		{name: "ChangesToAbsoluteDirectory", args: []string{targetDir}, wantDir: targetDir},
		{name: "ChangesToParentDirectory", args: []string{"../"}, wantDir: filepath.Dir(startDir)},
		{name: "StaysInCurrentDirectoryForDot", args: []string{"./"}, wantDir: startDir},
		{name: "ExpandsTildeToHome", args: []string{"~"}, wantDir: targetDir},
		{
			name:    "ReportsMissingDirectoryAndStaysInPlace",
			args:    []string{missingDir},
			wantDir: startDir,
			err:     fs.ErrNotExist,
		},
		{
			name:    "ReportsFilenameArgAndStaysInPlace",
			args:    []string{readableFile},
			wantDir: startDir,
			err:     syscall.ENOTDIR,
		},
		{name: "DefaultsToHomeWithNilArg", args: nil, wantDir: targetDir},
		{name: "DefaultsToHomeWithZeroLengthArg", args: []string{}, wantDir: targetDir},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(startDir)

			// WHEN changing directory using the case's argument
			if tc.err != nil {
				if err := handleCd(tc.args, io.Discard); !errors.Is(err, tc.err) {
					t.Errorf("handleCd(%q): incorrect error type: got %q, want %q", tc.args, err, tc.err)
				}
			} else {
				if err := handleCd(tc.args, io.Discard); err != nil {
					t.Fatalf("should not fail: %v", err)
				}
			}
			// THEN cd produces the expected output and leaves the shell in the expected directory
			got, err := os.Getwd()
			if err != nil {
				t.Fatalf("get working directory: %v", err)
			}
			if got != tc.wantDir {
				t.Errorf("working directory = %q, want %q", got, tc.wantDir)
			}
		})
	}
}
