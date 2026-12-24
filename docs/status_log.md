# Status log

Recording where I was up to and what needs to be done.


## 15-10-26

* Extracted core prompt logic into run() helper which accepts both a io.Reader, io.Writer to leverage dependecy injection pattern for testing
* Currently the test is forever looping with the "$ " prompt literal. Investigate whether we are correctly exiting the function upon io.EOF being 
  returned when we read a new line.
* Add another test to show multi word commands also return the correct error message.

## 17-10-26

### Completed

* Changed from using `fmt.Print()` to `fmt.Fprint(writer, line)`. By using dependency injection with an io.Writer it 
  allowed me to use a `bytes.Buffer` for testing to write to and when using the application switch to stdout. By default fmt.Print() would write to 
  stdout causing issues with always printing out the `$ ` prompt to stdout.
* Termintating at `io.EOF` and writing remaining bytes to writer such that it renders correctly
* Added tests for cli to test entrypoint.
* Implemented test that builds and runs the binary and invokes the `exit` command checking that the subshell exits with status 0 (successful).

### Context

**Exit builtin**
The exit utility shall cause the shell to exit from its current execution environment with the exit status specified by the unsigned decimal integer n. If the current execution environment is a subshell environment, the shell shall exit from the subshell environment with the specified exit status and continue in the environment from which that subshell environment was invoked; otherwise, the shell utility shall terminate with the specified exit status. If n is specified, but its value is not between 0 and 255 inclusively, the exit status is undefined.

**Inspecting executables**

We can check which executables are builtin or external by using `type` command. To see all matches (both builtin and external) use `-a` flag

```sh
type -a echo
echo is a shell builtin
echo is /bin/echo
```

## 18-10-26

### Context

* The echo builtin command writes its args to stdout followed by a new line. If no args sent by user, it just writes a new line `\n`.
* See here for full description https://pubs.opengroup.org/onlinepubs/9699919799/utilities/echo.html

Note: Remember that we need to maintain the prompt on a loop, so echo commands when successful executed cannot exit the program.

### Completed

* Implement the echo builtin command with non empty args

### Refactor

* When the setup, execution and assertions are the same, but the only thing thats different is the input/output, convert to table tests.
* The run() helper is where the responsibilities are accumulating.
* Keep the run() function managing the REPL loop and have a separate execute() func that manages the switching between different commands.
* Have main() just managing the IO i.e. stdin and stdout
* A useful reference here is to separate the loops lifecycle in run() to the individual command behaviour. This gives smaller pieces to understand and test. The latter can be managed in a separate helper.
* Handling io.EOF in two ways: if it returns this err with line length of zero, means we have nothing left to read, so early return to caller. Also, we may end up with a situation where the reader returns io.EOF with some text read prior, which will need to be written to out. Then execute() gets called.
* Handle empty command, should loop back and allow the user to type another command

## 24-10-26

## Context

Ref: https://app.codecrafters.io/courses/shell/stages/ez5

We are required to implement the `type` command in our interpreter.

docs: https://pubs.opengroup.org/onlinepubs/9799919799/utilities/type.html

definition: The type utility shall indicate how each argument would be interpreted if used as a command name. Typically identifies the operand as either shell builtin, function, alias, or keyword, and where applicable, display its pathname.

## Example 

For builtin commands (like echo, exit, and type), print <command> is a shell builtin.
For unrecognized commands that don't match any builtin, print <command>: not found.

$ type echo
echo is a shell builtin
$ type exit
exit is a shell builtin
$ type type
type is a shell builtin
$ type invalid_command
invalid_command: not found
$

## Completed

* Implemented type command
* Extacted command handlers out into separate file builtin, but kept under the same package main importing and testing under same build.
* Duplication exists: command names between the switch statement in `execute` and the handler `handleType` have both got references to builtin. Decide how to sync the two. Maybe use a map to iterate and have that source centralised as a constant.
* Add tests for builtin handlers like `echo`, `type` that will focus on command behaviour. Keep existing run tests as the integration test, checking loop behaviour.


## 25-10-26

## Context

We need to extend the interpreter to use the environment variable `PATH`, which contains a list of directories to search for executable programs. Normally what happens, when a user enters a command that is not a builtin command, a shell searches the directories in `PATH` for an executable file with that name.

## Example of what PATH prints to stdout

# Print the PATH variable
$ echo $PATH
/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin


Note: directory paths are separated with colon `:`.

A Shell will search through the paths defined from left to right (ordering is important). It will stop at the first directory that it discovers the named executable the user requests. When a shell exhausts every directory path and cannot find the executable command, then the following error is returned:

$ myprogram
bash: myprogram: command not found

Usually indicating to the user that the binary isn't installed or is in a directory not included in `PATH` variable.

GNU docs: https://www.gnu.org/software/bash/manual/bash.html#index-PATH

## Completed

We are required to extend the type command such that:

* When we encounter builtin command, report it as builtin (<commad> is a shell builtin) and stop.
* If the command is not a builtin, the shell should go through every directory in `PATH`:
  * Check if a file with the command name exists
  * Check if the file has execute permissions 
  * If the file exists and has execute permissions, print <command> is <full_path> and stop
  * If the file exists but lacks execute permissions, skip it and continue to the next directory
  * If no executable is found in any directory for the given command name, then print <command>: not found

$ type grep
grep is /usr/bin/grep
$ type invalid_command
invalid_command: not found
$ type echo
echo is a shell builtin

1. Small contract:
   - Builtins take precedence over executables in PATH.
   - Search directories in their listed order.
   - Return the first matching executable file.
   - Skip unsuitable candidates and continue searching.
   - When nothing matches, print the existing “not found” response and continue the shell.


## Refactor (optional)

* Add test coverage for user calling type on a executable command through run() in main_test.go


## 28-10-26

## Completed

* Refactor the tests found for run() and execute() in main_test.go to now test the responsibilities of the routing 
* Remove any redundtant tests found already in the builtin_test.go
* Added files external.go and external_test.go to extract helper to separate the responibility of running external command
* Running end to end test through run() to prove behaviour works - I.e. Running external command

## Context

Next, we need to extend our project to handle running external programs. When a command isn't a builtin, the shell should:

* Determine if a given command is executable
* If so, execute the command
* Pass any user args from the commandline to the program

E.g. `custom_exec arg1 arg2` should eval: `custom_exec` check under `PATH` if its an executable. Then run this with `arg1`, `arg2`.

Contract: 

* If the first arg is an executable it should execute it with any subsequent user args
* Skip if first arg is not an executable found in PATH

## 30-10-26

## Completed

* Add test to check when external command doesn't exist - fallback
* Add a test to check external command exists but not on PATH - fallback
* Add a test to check multiple args are accepted with helper - Do implementation with TDD
* findExecutable to handle relative paths "." with "./executable" 
* Add findExectuable with leading and trailing path list separators i.e. ":file/to/path" and "file/to/path:"
* Wire it up with the router in execute()
* fetch the base in runCommand to only run cmd() with the executable name rather than full path. This is because the dir 
  already lives in PATH env variable.

## 31-10-26

## Completed

* fetch the base in runCommand to only run cmd() with the executable name rather than full path. This is because the dir 
  already lives in PATH env variable.
* Add a failing test on the boundary - in execute - handle the logic when a user calls `pwd`
* Add a test on handleType to ensure `pwd` is recognised as a builtin.
* Consider refactoring this out as a handler to manage the logic of discovering working directory 
  * Consider starting with a failing test
  * Then write a test for handlePwd in isolation
  * Wire it up into the router
* Test to validate that when we have a competeing pwd as an external executable, we still pick the builtin - validates builtin takes priority

## Context

We require to implement the `pwd` builtin command which prints the full absolute path of the current working directory. Normally, 
when a shell starts, its current working dir is typically the dir from which is was executed. The `pwd` implementation needs to 
retrieve this info from the operating system and print it.

## Example

$ pwd
/home/user/projects
$ pwd
/usr/local/bin

## Contract

* When a user executes pwd command then abs path of the current working dirctory should be returned
* This is a builtin command and should be prioritised over external executables

## 06-11-26

## Context

We now need to implement the builtin `cd` command to handle absolute paths. This command changes directory.

The cd command can handle different types of arguments:

* Abs paths, like /usr/local/bin
* Relative paths, like ./, ../, ./dir 
* ~ character, which represents the user's home directory

For this stage we'll focus on abs paths. This starts with "/" and specifes a location from the root of the filesystem.

## Contract

* If the directory exists, change to that directory
* If the directory doesn't exist, print cd: <directory>: No such file or directory
* If cd fails to execute, should be a no-op


## Example

$ pwd
/home/user
$ cd /usr/local/bin
$ pwd
/usr/local/bin
$ cd /does_not_exist
cd: /does_not_exist: No such file or directory
$ pwd
/usr/local/bin

## Completed

* Add failing test on the boundary to where we dispatch builtin commands for `cd` i.e. in TestRoutingCommand
* Implement the failing test - happy path


## 08-11-26

## Completed 
* Add test for cd handler on path existing
* Implement handler in builtin file
* Extend test to non existent paths: This should verify the behaviour of writing the error msg to output. Current path should be unchanged.
* Implement that hanlding of non-existent paths
* Wire up into the dispatcher in the execute() helper
* Debug why $ prompt is missing in output: returning errors stops execution/exits shell. 
* non-existent directories when calling `cd` should be graceful and not exit program. Perhaps only failing to write error to output causes exit.
* Add tests for "./", "../" , "./dir" - relative paths 

## 09-11-26

## Contract

* When a user passing the "~" tilder character, `cd` should switch to the users home directory
* The home directory is defined by the `$HOME` env variable

## Completed
* Test that "~" changes dir to the default home directory
* Test when changing the $HOME variable, this still obeys


## 10-11-26

## Shell quoting

In bash, quoting is used to control how the shell interprets characters and words. Its mainly used to remove the special meaning of certain characters or words to the shell. This can include special treatment for special characters, to prevent reserved words from being recognised as such and prevent parameter expansion.

To highlight:
* Single quotes '' preseve all characters including variable expansion like $1, $2 etc
* Double quotes "" preserve most characters but allow certain special characters like $ and \ to be intepreted

## The backslash escape character

The backslash character `\` can escape a single character, removing its special meaing, example:

$ echo three   spaces
three spaces
$ echo three\ \ \ spaces
three   spaces

Here, the backslash escapes each space, making them part of the string instead of a separator. This means the backslash preseves the literal value of the next character that follows, removing any special meaning it has, with the exception of newline.

## 12-11-26

Tests will verify with the echo command. So we can do manual user testing to verify behaviour.

## Contract

* when parsing a command with single quotes, all characters are preseved
* when parsing a command with spaces and tabs within single quotes, they are not collapsed or used as delimiters
* when parsing a command with quoted strings next to each other, they are concatenated to a single argument

## Notes

My issue here is that we are dealing with parsing the argument rather than the command. So whilst we are going to be testing for echo 'hello  world', to preseve space, this can occur for every commands argument. 


## 13-11-26

## Completed
* Write a failing test that shows single quotes preserves whitespace during an echo command 

## 15-11-26

## Completed
* Expand the failing test to include other special characters like $, \, %, !, ~.
* Add a test to show that two quoted strings next to eachother collapse into one i.e. 'hello''world' and 'hello' 'world'
* Add test that shows empty quotes are ignored hello''world goes to helloworld
* Create one integration test that proves the command handlers are recieving the parsed args before processing
* Wire it all up to the execute

## 18-11-26

## Completed
* Parser preserves whitespace with single quotes 
* Parser concatenates empty single quotes between characters
* Parser ignores empty single quotes
* Refactor command handlers to accept pargs (parsed args as an array)
* Stop the parser from hanging. echo 'unclosed currently leaves the shell stuck. Decide what it should do for this stage, then check that it returns promptly. As you trace the loop, ask whether every branch advances the input or stops parsing. The end desition was to return early and return an error with no closing quote found.
* make the closing quote graceful and log out error but not exit program
* Currently hello'''world prints hello'world instead of returning early
* Test edgecase empty quote at end of args

## 19-11-26

## Completed

* Refactor parseArgs and simplify the logic. Adding description where behaviour is not obvious.

## Context - Double Quotes

GNU docs: https://www.gnu.org/software/bash/manual/bash.html#Double-Quotes

* Most characters with "" (Double-Quotes) are treated literally
* Some characters get interpreted - $, \ (escaping)

## Contract - Within Double-Quotes

* Consecutive whitespace (inc. spaces, tabs) must be preserved
* Characters that act as delimiters or special characters lose their special meaning inside double quotes and are treated literally.
* Double-Quoted strings placed adjacent to each other are concatenated to form a single argument.
* Double-Quoted and unquoted strings placed next to eachother are also concatenated

## 20-11-26

## Completed

**Double-Quotes**

* WithMulipleWhiteSpacePreserved - "hello   world"
* WithAdjacentQuotesConcatenated - hello""world
* WithQuotedAndUnquotedAdjacent - "hello"world
* WithUnquotedAndQuotedAdjacent - hello"world"
* WithQuotedSeparatedByWhitespace - "hello" "world"
* ContainingSingleQuotes - "sotiri's test"


## Context - Backslash Escaping

* When using `\` outised of quotes, it acts as an escape character.
* The backslash removes any special meaning to the next character and treats it as a literal character
* Also note after escaping, the backslash itself is removed by the parser 
* This is useful when you want to interpret special characters literally like \' or \$ or \" and othe delimiters etc
* Also includes without special meaning like `n`, `t` etc

## Contract - Backslash outside quotes

* ANY character which follows from a backslash '\' is escaped - meaning its literal characte is preserved.


## 21-11-26

## Completed

**Backslash**

* WithMultilpeWhitespacePreserved - "three\ \ \ spaces"
* WithSingleWhitespaceNotEscapedAndRemainingEscaped- "three \ \ \ spaces" -> "three", "   spaces"
* WithSingleWhitespacePreservedAndRemainingCollapsed - "before\   after"
* WithAlphaCharacterNoOp - "test\nexample"
* WithEscapingBackslash - "hello\\world"
* WithEscapingSpecialCharacters - "\'\"\$\*\&\?"

**Backslash within single quotes**

* WithBackslashIgnoresEscapeWithAlphaCharacter - "'shell\\\nscrpit'"

## Context - Backslash escaping within single quotes

* Backslashing within single quotes '\\\' have no special behaviour. 
* This means every character, including the backslashes within quotes is treated literally and not interpretted. 
* WithBackslashIgnoresEscapeWithDoubleQuote - `'example\"test'`

## Contract

* Within single quotes, backslash escape behaviour is ignored.

## Context - Backslash escaping within Double-Quotes

GNU docs: https://www.gnu.org/software/bash/manual/bash.html#Double-Quotes

Specification:

Enclosing characters within double quotes "", preserves the literal values of all character within the quotes with the EXCEPTION of
some special characters: $, `, \ and when history expansion is enabled '!'.


$ and ` - retain their special meaning within double quotes (see shell expansion). The important bit here is to focus on the backslash, which within double quotes, retains its special meaning only when followed by one of the following characters: $, `, ", \ or newline.

Within double quotes, backslashes that follow those characters are removed. However, backslashes that do not follow the above characters are left unmodified (noop).

## Contract

* Within double quotes, backslash behaves as an escape character only when followed by any of the following characters: $, `, ", \ or newline. Otherwise its literal is left unmodified.

## 22-11-26

## Completed 
* KeepsBackslashWithinDoubleQuotes - "A \\ escapes itself"
* KeepsDoubleQuoteWithinDoubleQuotes - "A \" inside double quotes"
* OnClosingQuoteErr - `"hello\"`

## TODO Tests followed by implementation (TDD) 

## Bug 

[your-program] $ echo "shell'hello'\\'test"
[your-program] shell'hello'\\'test
[tester::#GU3] ^ Line does not match expected value.
[tester::#GU3] Expected: "shell'hello'\'test"
[tester::#GU3] Received: "shell'hello'\\'test"
[your-program] $ 
[tester::#GU3] Test failed

I've identified an issue with how we parses double quotes. We normally search for the closing quote index, but as \ backslash escapes a double quote within two double quotes, it shouldn't be illegal for this to be a user input. So our logic of fetching the closing index breaks the checking mechanism to escape a double quote within double quotes. 

A potential way around this is to iterate line by line and check that we end up with a closing quote if the quote itself is not escaped and treated at a literal.

Notes:

* Consider now refactoring parseArgs into an object with methods to mutate the buffer. The logic is getting complex within the parser, espcially the conditions depending on if the pointer is already inside a double quote or not.


## 23-11-26

## Completed

* PreservesBackslashBeforeOrdinaryCharacter - `pre\qpost`
* Add regression tests in `app/parser_test.go` for trailing-backslash edge cases that currently panic (unquoted `hello\` and double-quoted `"hello\`).

## 26-11-26

## Completed
* Refactor `parseArgs` internals into an unexported scanner struct (`argParser`) owning `input`, `pos`, `buf`, and `args`, keeping the `parseArgs(input string) ([]string, error)` signature unchanged.

## 30-11-26
* Add small bounds-safe cursor primitives (`eof()`, `peek()`, `advance()`) and extract one helper method per segment (`readSingleQuoted`, `readDoubleQuoted`, `readEscape`, `skipSpaces`).
* Simplify `readDoubleQuoted` by writing byte-by-byte to `strings.Builder` instead of tracking two indices (`end` and `i`) with slice flushing, and remove `getClosingIndex` (along with its white-box test `TestClosingIndex`) once superseded.
* Handle `ErrUnclosedDoubleQuote` gracefully in `run()` in `app/main.go` (matching `ErrUnclosedSingleQuote`) so unclosed double quotes print an error instead of exiting the REPL.
* Run `go test ./...` to verify all tests pass after the refactor.
* Fix the logic that escapes special characters within double quotes - this is not working correctly and is exiting on the case where \" inside double quotes
* Keep the REPL running after an unclosed double quote. Add a `ContinuesAfterUnclosedDoubleQuote` case alongside `ContinuesAfterUnclosedSingleQuote` in `app/main_test.go`. Feed `echo "hello\"` followed by `echo still running` and check that `run()` prints `error: closing double quote not found`, then runs the second command. The escaped quote is literal, so this input still needs a closing quote. Verified that `echo "A \" inside double quotes"` prints the literal quote and continues when a closing quote is present.
* Consolidate quote error handling in `run()`. Use a `switch` with `errors.Is` to match `ErrUnclosedSingleQuote` or `ErrUnclosedDoubleQuote` through the parser's `%w` wrapper. Print the matched error and continue from one shared block. Return other execution errors and any write error directly, and remove the debug print that logs the earlier read error. Rerun both quote recovery tests to verify the messages and the next command's output.
* Remove the `found backslash` debug print in `app/parser.go`. Running `echo first\ second` should print `first second` as the command output. The debug print writes directly to stdout and bypasses the writer used by the current `run()` tests.


## Context - For next time

The next task that needs completing is "executing a quoted executable"

Currently, executable names (first word in command), has been a simple string. But executable names can be quoted, just like args. This iuseful when an executable has spaces, quotes, or special characters in its name.

Quoting the executable name lets you execute programs that would otherwise be difficult to reference.

## Example

```sh
$ 'my program' argument1
# Runs an executable named "my program"

$ "exe with spaces" file.txt
# Runs an executable named "exe with spaces"
```

## Contract

* The parser must inperpret the quoted command as is. E.g. "my 'program'" is executed as my 'program'
* Correctly sepearate the quoted command from its args
* The shell must search path for the unquoted name

## Other examples

➜  codecrafters-shell-go git:(master) ✗ "echo" hello
hello
➜  codecrafters-shell-go git:(master) ✗ "echo " hello
zsh: command not found: echo

## 04-12-26

## Completed

1. **Red.** Add `'my program' 'x y'` to `TestParserFull`. Expect `Cmd` to be `"my program"` and `Args` to be `[]string{"x y"}`. Run the test to confirm that `strings.Cut` splits at the space inside the quoted command name.
2. **Green.** Pass the whole line to the existing cursor parser. Check for zero tokens before using the first token as `Cmd` and the rest as `Args`. Keep `echo` valid with no arguments. Keep builtin dispatch in `execute()`.
3. **Wire it up.** Reuse the external-command test pattern with a fixture named `my program` and `PATH` set to its directory. Call `execute()` with `'my program' 'x y'` and expect `<x y>\n`. Confirm the test fails with the old split, then switch `execute()` to the full-line parser and rerun `go test ./...`.
* `argParser` -> `tokenizer`, `parseArgs` -> `tokenize`, `NewArgParser` -> `newTokenizer`. Why: it splits the whole line into words, not just args. Lexing (string -> words, quoting rules) is a different job to parsing (words -> command + args), and the names should say which one it is.
* `Parser` struct -> `parseLine(line) (Command, error)`. Why: it only holds `input` and has no state, so it is a function in disguise. `argParser` stays a struct because it genuinely has state (`pos`, `buff`, `args`).
* `ExecutableRequest{Cmd, Args}` -> `Command{Name, Args}`, and `exr` -> `cmd`. Why: "Request" implies client/server, and `Cmd` actually holds the name.
* `ErrNoArgsFound` -> `ErrEmptyCommand`. Why: it now means "tokenising gave zero words" i.e. a blank line, not "no args".
* `skipSpaces()` -> split into `flushWord()` and `skipSpaces()`. Why: the name hides that it also appends the current word to `args`.
* `buff` -> `word`. Why: says what it holds, not what it is.
* Delete `ErrEndingInBacksreturnlash`. Why: typo, and the only reference I could see was its definition (grep to confirm).
* Make `advance()` return nothing. Why: it returns an error that is ignored in about eight places, and the two places that check it are unreachable because `parse()` has already peeked the quote byte.
* `parse()` should return on the first error, not overwrite `err` and check after the loop. Why: the current version only works because every error path happens to hit EOF. A new error path that doesn't would silently lose earlier errors.
* Hoist the `canEscapeWithBackslash` map in `readDoubleQuoted` to package level. Why: it is rebuilt on every call.

**3. Error taxonomy (highest value)**

* Problem: `run()` lists the two unclosed-quote errors by name and returns on anything else, which exits the shell. By tracing, `''` (-> `ErrEmptyCommand`) and `echo hi\` (-> `ErrEndingInBackslash`) both exit it. Same class of bug as 08-11-26 ("returning errors stops execution/exits shell").
* Failing test first: `run()` with `''` then `echo after`, and `echo hi\` then `echo after`. Expect "after" in the output.
* Fix: add `ErrSyntax` as a parent and wrap with `fmt.Errorf("%w: %w", ErrSyntax, ErrUnclosedSingleQuote)` (Go 1.20+). `run()` then checks `errors.Is(err, ErrSyntax)`, prints, and continues. Only real failures (e.g. the writer failing) end the loop. Why: `run()` currently has to learn about every new error one by one.


## 06-12-26

## Completed
**4. Builtin registry**

* One `map[string]builtin` with `type builtin func(args []string, out io.Writer) error`. `execute()` looks up in it and `type` checks membership. Why: this is the "Duplication exists" note from 24-10-26, and `handleType` has a comment saying its table "must be consistent" with `execute()`. A comment warning about that means two sources of truth.
* A uniform signature also fixes `cd` with no args: `exr.Args[0]` panics when `Args` is empty. Failing test first: `execute("cd", out)`. Let `handleCd` validate its own args.
* Gotcha: `handleType` references the map and the map references `handleType`, which is a compile-time "initialization cycle". Populate the map in `init()`.
* `exit` has to signal the loop to stop. Usual trick is a sentinel error (`errExit`). Change the design so that we don't return a boolean check `shouldExit` rather, the sentinel error `errExit` is checked during the REPL for an early exit. This makes the upstream handler in
  execute() not resposible for knowing when to signal an early exit, and allows the run() to check for sentinel. This reduces the number of values execute() returns to just a single error value rather than (shouldExit, err).

## 08-12-26

## Completed 

## Context - the `>` Operator 

This section covers redirecting a command output to file - specifically a commands "standard output" aka stdout.

The `>` operator redirects the standard output of a command to a file. The `>` normally appears in the terminal and not written to the file. If the file doesn't exist, it is created. If it does exist then it is overwritten.

### Example: Piping out hello to file 

```shell
$ echo hello > output.txt
$ cat output.txt
hello
```

**File descriptor notation**

In unix:

* Standard output is identified as `1`
* Standard error is identified as `2`

So we could more explictly write:

```shell
$ echo hello 1> output.txt
```

But redirecting standard output is so common the shell allows you to omit `1` and just write `>`.

Note: The `>` operator does not redirect standard error - This is discussed later.

```sh
$ cat nonexistent > output.txt
cat: nonexistent: No such file or directory
$ cat output.txt
$ 
```

Also, the output.txt is still created here but nothing is persisted because standard out is empty. The error message apprears in the terminal only.

## Contract 

* When an input line contains an operator `>` followed by a filename - the content of standard output is written to a new file if the file doesn't exist or overwritten if it does.
* Any content that is not standard output such as standard error is written to the terminal and not written to file.
* If there is no file defined to the right of the operator - ErrNoFileDefined
* Using the file descriptor `1>` or `>` should execute identical behaviour


## Personal Investigation

* All our builtin/external handlers accept a writer that we write to
* We initially pass run(os.Stdin, os.Stdout) so we already pass in a writer that writes to stdout.
* A potential way would be to intercept whats been written when we see a redirect operator `>` and write directly to the proposed file.
* Question: how should we extend the current data structures to support it. If we add this to Command{} is the redirect operator part of the commands responsibility? - No once execute has returned it should tell run where to write to. Means that execute needs to return this information.
    * That should be the boundary we test - extending execute
* Whatever design we go with, the ParseLine(line) needs to return a redirect which should hold some state such as fileDescriptor, operator and file.

## 09-12-12

* Quick investigation as to how to data structure of the parsed command might look like when extending to redirect operators
* Add a small test on the boundary of ParseLine to return a Redirect if exists
* Quick end to end on a simple > out pipe - Test around the execute can redirect - Creates a file and writes to it
* Close the redirect file with `defer f.Close()` where it is opened in `execute()`. It currently leaks a descriptor per redirect.
* A failed open (`echo hi > /no/such/dir/f`) exits the shell because `run()` returns any non-`ErrSyntax` error. Add a recoverable error (e.g. `ErrRedirect`), print it and continue. Failing test first.
* "command not found" is written to `out`, so it lands in the file. It should go to stderr. `execute` will need separate stdout and stderr writers (ties into the `2>` stage).
* Move redirects into `Command{Name, Args, Redirects []Redirect}` instead of a third return value from `ParseLine`. Stdout and stderr redirects can appear together, and the `_` I had to add in `TestParseLine` is a smell.

## 11-12-12

## Completed

* should write stdout to file and std err to console
* Non zero exit errors from sh scripts are not written to shells stdout (i.e. not reported)
* crash on input ending in `1` (regression from `1>`)

## Note

* Rejected the idea of separating handler for redirect as we only handle one redirect operator to stdout. 
* This may grow out organically as we handle in later sections different redirect operators.


## 12-12-26

## Redirecting a commands stderr to file

## The 2> Operator

* This `2>` redirects the standard error of a command to a file.
* The standard error is where programs write error messagse and diagnositics
* In `Unix` standard error is identified by the number `2`.
* Explicitly when you are writing `2>`, you're essentially saying redirect file descriptor 2 (stderr) to a file.

## Example

```sh
$ cat nonexistent 2> errors.txt
$ cat errors.txt
cat: nonexistent: No such file or directory
```

## Reasoning 

* When Parser seeing `2>` we need to be able to reroute stderr FD to the target file
* Stdout FD should continue to write to the FD 1
* Tracing all the way shows that we hardcode FD 1 in `readRedirects`, so this will need be extended for FD `2`
* What happens when we chain them up like `echo hello 1> out.txt 2> err.txt` - maybe leave this for when we look at append. Currently cant handle this

## Completed

* Single failing test at boundary - WritesStandardErrorToFile - Test parser correctly handles FD 2
* Inspect other edgecases and write tests for those
* Add coverage that stderr writes to file - similar to stdout
    * Check that `2>` ONLY redirects stderr and leaves stdout untouched
* Test tokenizer with operators as inputs: try various edgecases `1>`, `>`, `2>`, `N>`
* Wire it up in execute - Write a test on that boundary - Do some further reasoning/investigation as to what we might want to check here
* Wire this up in execute - Potentially another test


## 13-12-26

## Context - The `>>` Operator

The `>>` operator "appends" the standard output of a command to a file. 

* Unlike `>` which overwrites the file, `>>` adds the output to the end of the file and preseves any existing content.
* If the file does not exist, then the file is created (as with `>`), if it does exist then it adds the content to the end.


## Example 

$ echo first >> output.txt
$ echo second >> output.txt
$ cat output.txt
first
second

In this first implementation, we will handle redirecting `>>` standard output, so `1>>` and `>>` are equivalent operations.


## Contract

* Commands with `>>` operator appends the commands stdout to file
* Commands with `1>>` and `>>` are equivalent operations
* `>>` will append to an existing file 
* `>>` will create a file if it does not exist

## Reasoning/Exploration

* The tokenizer doesn't know about `>>` as an operator, so we will need to add identification logic here
* The Parser (ParseLine), will forward the tokens to NewCommand, which is responsible for constructing Redirects from tokens
* The caller (NewCommand) - Knows nothing about specific types of operators, it just knows to check tokens.Kind == Operator, which it uses to constructe Redirects from - but totally ignores the `Append` field.
* I would think that being able to signal to downstream callers that the token is a different type of Operator, i.e. `AppendOperator`.
* This would then need a refactor of the existing Operator - So the existing one could be named `OverwriteOperator`
* Cautious this is becoming bloated in the construction of the redirect within NewCommand - this will need refatoring into smaller testable components
* Start from the closest boundary, write a failing test. Work your way up, with a goal to get a simple end to end behaviour which would be `>>` appending to an already existing file.

## Completed

1a. Boundary failing test, with `echo hello >> output.txt`. Check tokenizer identifies `>>` as an `AppendOperator`
1b. Boundary failing test, with `echo hello 1>> output.txt`. Check tokenizer identifies `1>>` as an `AppendOperator`
2. Bubble up with your tests, check the Parser can interpret the `AppendOperator` correctly - This will verify the NewCommand
3c. Test REPL appends to new file when exists and appends to it with `>>`
3b. Test REPL creates new file when not exists and appends to it with `>>`
3a. Test at the boundary of the executer, should check that only redirects for stdout are landing in the file rather than stderr

With `2>>` implementation:
* Start with Tokenizer tests
* Then Parser tests
* Then REPL tests

## Context - The `2>>` Operator

The `2>>` operator appends the standard error of a command to a file. Unlike `2>` which overwrites the file, `2>>` adds error messages to the end of the file and preserves any existing content.

## Contract 

* Commands with `2>>` operator append the commands stderr to file
* `>>` will append to an existing file 
* `>>` will create a file if it does not exist


## 16-12-26

We have identified further refactoring needing to be completed after a review.

## Todo 

Source: a read-through of `app/*.go` on 16-12-26. The bugs below were confirmed by running the built shell, not just by reading.

**How to work each step**

1. Predict what the test will do, then write it and run it. A red test that fails for the wrong reason is worse than none (see 11-12 and the missing `\n` on test input).
2. Make the smallest change that turns it green.
3. Run `go test ./...` and `go vet ./...`, then commit.
4. Refactor steps are different: the *behaviour* tests must stay green throughout. Only tests that pin internals (e.g. token kinds) may change, and you change those first.

Use bash as the oracle for expected behaviour, e.g. `printf 'echo x > f1 2> f2\n' | bash`.

## Part 1: Bugs (fix first, one red test each, smallest first)

Why first: refactoring means changing structure while keeping behaviour. You can only prove that for behaviour a test pins down. These six are places where behaviour is currently wrong.

### Step 1: `type` stops after the first executable

* Context: `type ls echo` prints `ls is /usr/bin/ls` and never reports `echo`. In `handleType` the executable branch does `return err` inside the loop, so the remaining arguments are skipped. The builtin branch correctly carries on.
* Red (`builtins_test.go`, extend `TestType` or add a case): fixture `mytool` on `PATH`, `handleType([]string{"mytool", "echo"})`. Expect `mytool is <path>\necho is a shell builtin\n`. It should fail with only the first line.
* Green: write the line and keep looping instead of returning. Return only on a write error.
* [x] Done

### Step 2: `echo hi >>` prints `hi 1>>`

* Context: in `NewCommand` the `AppendOperator` branch only returns when a filename follows. With no filename it falls through to `args = append(args, ...)`, so the operator becomes an argument. The `OverwriteOperator` branch returns `ErrNoFileDefined`, so the two branches disagree.
* Red (`parser_test.go`, next to `RejectsOverwriteOperatorWithNoFile`): `ParseLine("echo hello >>")` returns an error where `errors.Is(err, ErrNoFileDefined)`. Also `2>>` and `1>>`.
* Green: return `ErrSyntax`/`ErrNoFileDefined` from the append branch too. (Step 7 removes the duplication; do not wait for it.)
* [x] Done

### Step 3: a second redirect replaces the first

* Context: both branches do `redirects = []Redirect{{...}}`, which builds a new slice each time. `echo x > f1 2> f2` loses `f1`: `x` prints to the terminal and `f1` is never created. This is the usual `cmd > out 2> err` form.
* Red (two levels):
  * `ParseLine("echo x > f1 2> f2")` returns two redirects, FD 1 to `f1` and FD 2 to `f2` << Do this first - Done
  * REPL: `partial > out.txt 2> err.txt` with a fixture that writes to both streams. `out.txt` is `"out\n"`, `err.txt` is `"err\n"`, stdout is `"$ $ "`. << Done
* Green: `redirects = append(redirects, Redirect{...})`.
* Also test `echo a > f1 > f2`. Bash creates both files and writes to `f2`, and ours should match.
* [x] Done

### Step 4: `cd` with no arguments panics

* Context: the registry in `init()` has `handleCd(args[0], out)`, so `cd` alone is an index out of range and kills the shell. This is the "let `handleCd` validate its own args" note from 06-12.
* Decide the contract first. In bash, `cd` with no arguments goes to `$HOME`, and you already handle `~`.
* Red: `mustRunShell(t, "cd\necho after\n")` does not panic and `echo after` runs. Add the `HOME` case: `t.Setenv("HOME", dir)`, then `cd`, then `pwd` prints `dir`.
* Green: the minimal fix is to check `len(args)` in the closure. The better fix is Step 9, where `handleCd` takes `args []string` itself.
* [x] Done

### Step 5: `cd` to a file exits the whole shell

* Context: `handleCd` handles only `os.ErrNotExist`. `cd /etc/passwd` gives `ENOTDIR`, which is returned as a raw error, and `run()` treats unknown errors as fatal: `running shell program: chdir /etc/passwd: not a directory`. This is the same class of bug as 08-11 and 04-12 ("returning errors exits the shell").
* The question to ask: is this a user mistake or a shell failure? A user mistake gets a message and a new prompt. Only a failure of the shell itself ends the loop.
* Red: create a regular file in `t.TempDir()`, run `cd <file>\necho after\n`. Expect `cd: <file>: Not a directory` and `after`. A table case in `TestCd` covers the handler too. Also permission denied (`0o000` directory).
* Green: handle other errors in `handleCd`: print `cd: <dir>: <reason>` and return `nil`. Go's messages are lowercase (`not a directory`), so decide whether to map `ENOTDIR` and `EACCES` to bash's wording like you did for `ENOENT`. Step 9 moves this message to stderr.
* [x] Done

### Step 6: a digit in the middle of a word is treated as an fd

* Context: `echo a1> f` writes `a` to `f`. `readRedirects` takes any `1` or `2` followed by `>` as an fd, even when it ends a word. `echo file2>out` would redirect *stderr*. An fd digit only counts at the start of a word.
* Red: the tokenizer gives `echo`, `a1` (Word), `>` (operator), `f` for `echo a1> f`. REPL: `echo a1> f` gives `f` containing `"a1\n"`. Also `echo 1>f` and `echo x 2>f` still redirect (digit at the start of a word).
* Green: only match the digit forms when `t.word.Len() == 0`. Step 8 builds this rule into the table-driven version.
* Known edge case, note only: a quoted digit (`'1'> f`) should not count, but the word buffer does not remember quoting.
* [x] Done

## Part 2: Refactors (behaviour stays the same)

### Step 7: one `Operator` kind, parse the lexeme once

* Context: `OverwriteOperator` and `AppendOperator` make `NewCommand` repeat the same branch twice, and `FDbyRedirectOperator` plus `int(fd - '0')` add a second conversion. `digitByteToInt` already exists and is unused. `ErrFileDescriptorNotFound` guards a state the tokenizer can never produce; the types should make it impossible instead.
* Red: this changes tokens, so tests that pin token *kinds* change first. In `TestTokenizationOperators` expect `Kind: Operator` for every operator. Add a table test for a new helper:
  ```go
  func parseOperator(lexeme string) (fd int, appendMode bool)
  // ">" -> 1,false  "1>" -> 1,false  "2>" -> 2,false  ">>" -> 1,true  "2>>" -> 2,true
  ```
* Green: collapse the kinds, add `parseOperator` (use `digitByteToInt`) and shrink the loop:
  ```go
  if tok.Kind != Operator { args = append(args, tok.Value); continue }
  if i+1 >= len(tokens) || tokens[i+1].Kind != Word { return Command{}, fmt.Errorf("%w: %w", ErrSyntax, ErrNoFileDefined) }
  fd, app := parseOperator(tok.Value)
  redirects = append(redirects, Redirect{FD: fd, Path: tokens[i+1].Value, Append: app})
  i++
  ```
  Delete `FDbyRedirectOperator`, `ErrFileDescriptorNotFound`, `AppendOperator` and `OverwriteOperator`. All the `ParseLine` and REPL behaviour tests must stay green without edits.
* [x] Done

## 24-12-26

### Step 8: make `readRedirects` data-driven

* Context: six near-identical `if` blocks with index arithmetic (`t.pos+2 < len(t.input)`). Matching the longest operator first with `strings.HasPrefix` removes the arithmetic, and a new operator becomes one entry in a slice.
  ```go
  var operators = []string{"1>>", "2>>", ">>", "1>", "2>", ">"} // longest first

  func (t *tokenizer) readOperator() bool {
      rest := t.input[t.pos:]
      for _, op := range operators {
          if !strings.HasPrefix(rest, op) { continue }
          if op[0] != '>' && t.word.Len() > 0 { continue } // a digit is an fd only at the start of a word
          t.flushWord()
          t.tokens = append(t.tokens, Token{Value: op, Kind: Operator})
          t.pos += len(op)
          return true
      }
      return false
  }
  ```
* Red: none needed. This is a pure refactor, so the tokenizer table (including `echo 1`, `echo a1> f` and `>>` cases from Steps 1 to 6) is the safety net. If a case you care about is missing, add it first.
* Green: replace `readRedirects`, rerun everything.
* [x] Done

### Step 9: uniform builtin signature, and the executor reports builtin errors (revised 22-12)

**Decision (changed from the first version of this step):** builtins keep the signature `(args []string, out io.Writer) error`. They *return* errors, and `execute` prints them to stderr as `<name>: <error>` and carries on. They do not get a `stderr` parameter.

* Why this is not "drift" from `runCommand(name, stdout, stderr, args...)`: an external command is a separate process that writes its own diagnostics to the stderr stream we hand it. A builtin is a Go function in our process, so it reports failure the Go way, by returning an error. Because the executor owns `stderr`, `cd /missing 2> err.txt` works with no extra code.
* `errExit` is a control signal, not a failure. `execute` returns it untouched before the generic "print to stderr" path (same idea as `io.EOF` and `fs.SkipAll`).
* Rule for handlers: the returned error describes *what* went wrong and never includes the command name. The executor adds the "who" (`cd: `).

**Already done:** the executor prints builtin errors to stderr, `errExit` passes through, `handleCd(args)` returns its errors, and the suite is green.

**Still to do, in this order**

* [x] **9a. Contract wording (do this first, it affects the course tests).** Today the shell prints `cd: chdir /x: no such file or directory`. The course and bash expect `cd: /x: No such file or directory`. `CdReportsMissingDirectory` (main_test.go ~line 597) currently pins Go's wording, so it passes while the behaviour is wrong against the contract in the 06-11 entry.
  * Red: change that test to expect `"cd: " + missingDir + ": No such file or directory\n"`. It should fail with Go's `chdir ...: no such file or directory`.
  * Green: control the text but keep the error chain, so tests can still match with `errors.Is`. A tiny type does this:
    ```go
    // userError separates what we print from what callers can match on.
    type userError struct {
        msg string
        err error
    }
    func (e *userError) Error() string { return e.msg }
    func (e *userError) Unwrap() error { return e.err }
    ```
    In `handleCd`: if `errors.Is(err, fs.ErrNotExist)` return `&userError{dir + ": No such file or directory", err}`. Do the same for `syscall.ENOTDIR` ("Not a directory") and `fs.ErrPermission` ("Permission denied"). A small table of `{target error, text}` and a loop with `errors.Is` avoids a chain of `if`s once there are three.
  * The handler test `TestCd` keeps asserting the *value* (`fs.ErrNotExist`, `syscall.ENOTDIR`), which still passes because `Unwrap` exposes the original error. Only the REPL test asserts the *text*.
  * Note: `fmt.Errorf("%s: No such file or directory", dir)` would print correctly but loses the chain (no `%w`), and adding `%w` would print the Go message too. That is why the small type is worth it.
* [x] **9b. Prove the executor owns stderr.** New test: `cd /missing 2> err.txt` leaves stdout as `"$ $ "`, stderr empty, and `err.txt` containing the message. It should pass straight away (characterisation), so confirm it can fail by temporarily printing to `os.Stderr` instead of `stderr`.
* [x] **9c. Uniform signature.** Make `handleExit`, `handlePwd` and `handleCd` all `func(args []string, out io.Writer) error` (use `_ io.Writer` where unused) and delete the three closure adapters in `init()`. Pure refactor: the dispatch tests are the safety net. The map literal itself enforces the type.
* [x] **9d. `handlePwd` prefix.** It wraps with `"executing pwd: %w"`, so a failure prints `pwd: executing pwd: ...`. Drop the prefix.
* [x] **9e. Tidy the builtin branch in `execute`.** It ends with `return err`, which is the *outer* `err` (nil) because the inner one is scoped to the `if`. Write `return nil`. Decide what to do if writing the message to `stderr` itself fails (today it is ignored).

**Questions to ask**

* Is this value an error, or a signal the caller must act on? (`errExit`)
* Who owns the command name in the message: the handler or the caller?
* What do I assert in each layer: the error *value* in the handler test, the *text* in the REPL test?
* What would I lose if I used `%w` here, and what if I didn't?


### Step 10: one place for "can the REPL recover?"

* Context: `run()` lists `ErrSyntax`, `ErrRedirect` and `ErrExternalCommand` inline. That is the third one, which is the point you said you would abstract at.
* Red: none (pure refactor). The `Continues...` rows in `TestRun` cover it.
* Green: `func isRecoverable(err error) bool` using `errors.Is`. Consider moving the `error: ...` print to stderr in the same change (then give the `TestRun` table a `wantStderr` field).
* [ ] Done

### Step 11: extract `applyRedirects` from `execute`

* Context: `execute` parses, opens files, wires streams and dispatches. A `defer` in the loop keeps every file open until the function returns, and the `Close` error is ignored.
* Red: unit tests on the new function with `t.TempDir()`: creates a file, truncates an existing one, appends, FD 2 replaces the stderr writer, error on a missing directory (and the earlier files are closed).
  ```go
  func applyRedirects(rs []Redirect, stdout, stderr io.Writer) (outW, errW io.Writer, cleanup func(), err error)
  ```
* Green: move the loop, call `defer cleanup()` once in `execute`. Also tidy: `return builtinCmd(...)`, and `return nil` instead of the trailing `return err`.
* This revisits the 11-12 decision not to separate the redirect handler. That was right then because only `>` existed. With `2>`, `>>` and `2>>` it is now justified.
* [ ] Done

### Step 12: `runCommand` and `findExecutable`

* Context:
  * `findExecutable` resolves the path, then `exec.Command(filepath.Base(execPath))` makes Go search `PATH` again and ignores your result. Since Go 1.19, running a command found through a relative `PATH` entry such as `.` fails with `exec.ErrDot`.
  * The permission check `Perm() == 0o755` accepts only that exact mode (so `0o775` and `0o700` scripts are "not found"), and it accepts a *directory* with mode `0o755`.
* Red (predict each result, then confirm it fails): fixtures with modes `0o700` and `0o775` are found; a directory named like the command is skipped; `PATH="."` with a fixture runs through `runCommand`.
* Green:
  ```go
  execPath, ok := findExecutable(name, "PATH")
  if !ok { return false, nil }                      // guard clause, happy path unindented
  cmd := exec.Command(execPath, arg...)
  cmd.Args[0] = name                                // argv[0] as typed, like bash
  ```
  and `!fi.IsDir() && fi.Mode()&0o111 != 0` in the check. Move `findExecutable` from `builtins.go` to `external.go`, where it is used.
* [ ] Done

## Part 3: Polish (small, do after the above)

* [ ] `errors.Is(err, io.EOF)` instead of `err != io.EOF` in `run()`
* [ ] The `"prompt error"` branch writes to the writer that just failed. Return the error instead.
* [ ] `fmt.Errorf("%w:%w", ...)` is missing a space in two places (message reads `illegal syntax provided:no file defined`)
* [ ] `backslashEscapes` is rebuilt per tokenizer but is constant: package-level var, or `strings.IndexByte("$`\"\\", c) >= 0`
* [ ] `readEscape` checks `eof()` and then `found` from `peek()` again, which can never be false. Remove the second check.
* [ ] The `t.advance()` after the unclosed-quote loops does nothing useful
* [ ] Rename `tokenizer.args` to `tokens`, and the `args` parameter of `tokenizeLine` to `line`
* [ ] Remove unused identifiers (`staticcheck` will list them): `ErrEndOfInputArg`, `digitByteToInt` if it is still unused
* [ ] Exported names in `package main` (`ParseLine`, `NewCommand`, `Token`, `NewTokenizer`) cannot be imported by anything. Either unexport them, or move the parser into its own package (e.g. `app/parser`) where exported names mean something. `NewTokenizer` also returns an unexported type.
* [ ] `PermReadWrite` and `PermExecutable` live in `builtins.go` but serve `main.go`, `findExecutable` and the test fixtures. Name them by purpose (`defaultFileMode`) and put them next to their use.
* [ ] Typos in output and comments: "runnning", "recieved", "dependecy", "Explictly". The comment "Ignore grouping ExitErros to ErrExternalCommand" says the opposite of what the code does.
* [ ] `ErrRedirect` is an execution error but lives in `parser.go`. Group each sentinel error with the code that returns it.

## Questions to ask at each step

* What test pins the current behaviour before I move this code?
* Is this a user mistake or a shell failure? (decides recoverable vs fatal)
* Which layer owns this decision: tokenizer, parser or executor?
* Can this state actually exist? If not, make the types prevent it instead of defending against it.
* Is this chain of `if`s really a table?
* What does bash do with the same line?
* Is scanning bytes safe here? Yes: UTF-8 continuation bytes never equal ASCII, and every special character you match is ASCII, so multi-byte characters pass through `WriteByte` intact.
* What is the blast radius if I change this signature?

## Further reading (mapped to the steps)

**Errors (Steps 5, 9, 10, 12)**
* Go blog, Working with Errors in Go 1.13: https://go.dev/blog/go1.13-errors (`errors.Is` / `errors.As`, wrapping)
* `errors` package docs, including `AsType` and wrapping with several `%w`: https://pkg.go.dev/errors
* Go Code Review Comments, error strings and handling errors: https://go.dev/wiki/CodeReviewComments

**Writing idiomatic Go (Parts 2 and 3)**
* Effective Go: https://go.dev/doc/effective_go (control structures, naming, interfaces)
* Go Code Review Comments: https://go.dev/wiki/CodeReviewComments (package names, receiver names, `Is`/`As`, avoiding stutter)
* Go Proverbs: https://go-proverbs.github.io/

**Tokenizers and parsers (Steps 6 to 8)**
* Crafting Interpreters, "Scanning": https://craftinginterpreters.com/scanning.html (the same lexer and parser split you have; look at how it handles two-character operators like `>=`)
* Rob Pike, Lexical Scanning in Go (talk): https://go.dev/talks/2011/lex.slide
* Go blog, Strings, bytes, runes and characters in Go: https://go.dev/blog/strings (why byte scanning is safe for UTF-8)

**Shell behaviour (Steps 2, 3, 5, 6)**
* POSIX Shell Command Language, 2.7 Redirection: https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html#tag_18_07
* Bash manual, Redirections: https://www.gnu.org/software/bash/manual/bash.html#Redirections

**Running commands (Step 12)**
* `os/exec` docs (`ErrDot`, `ExitError`, what happens when `Stdout` is an `*os.File`): https://pkg.go.dev/os/exec
* Go blog, Command PATH security in Go: https://go.dev/blog/path-security

**Testing and refactoring (all steps)**
* Go blog, Using Subtests and Sub-benchmarks: https://go.dev/blog/subtests
* Go wiki, Table Driven Tests: https://go.dev/wiki/TableDrivenTests
* Book: Michael Feathers, *Working Effectively with Legacy Code* (the chapters on characterisation tests: pin what the code does *now* before you change it)
* Book: Martin Fowler, *Refactoring* (small steps, one structural change at a time, tests green throughout)
