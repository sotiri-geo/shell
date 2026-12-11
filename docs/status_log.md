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

The `>` operator redirecctst the standard output of a command to a file. The `>` normally appears in the terminal and not written to the file. If the file doesn't exist, it is created. If it does exist then it is overwritten.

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

## TODO 

* Currently we have an issue in that the parser can't identify the difference between a quoted literal of ">" and > redirect operator.
    * Add tests for various edge cases
* We also have the issue that `cmd, _, err := ParseLine(...)` where we have to silence the `Redirect` struct to not break existing tests that don't depend on a `Redirect` i.e. in `TestParseLine`. This is a codesmell for the design, and normally when a change forces unrelated callers to ignore the newly returned value, its usually an indicator that data usually belongs in the existing struct.
* Be mindful that we will need to handle multiple operators for a given input line, so lets bake that into the design from now in order to minimise the blast radius later on.
* We will need a handler `openRedirect` which will redirect stdout or stderr to the target file. Test this such that it both writes to the file and not to the other buffers.

**Acceptance (CodeCrafters examples)**
* `ls /tmp/baz > /tmp/foo/baz.md`, then `cat` of the file shows the listing
* `echo Hello James 1> /tmp/foo/foo.md`, `1>` behaves the same as `>`
* `cat /tmp/baz/blueberry nonexistent 1> /tmp/foo/quz.md`: stdout goes to the file, `cat: nonexistent: ...` is the only thing on the console (no extra shell error line)

**Fixes: parser**
* `NewCommand`: `redirects = []Redirect{...}` replaces the slice, so `echo a > f1 > f2` loses `f1`. Use `append`. Failing test first.
* `NewCommand`: the first token is not checked, so `> f` makes `>` the command name. Decide the contract (bash accepts `> f` and creates an empty file) and test it.
* `1>` / `2>`: currently `echo Hello James 1> f` makes `1` an argument, so the file gets `Hello James 1`.
  * When the tokenizer hits `>` and the word buffer is exactly `1` or `2`, emit the operator lexeme with the digit (`1>`, `2>`) instead of flushing `1` as a word.
  * The parser maps the lexeme to `Redirect{FD, Append}`. `>` and `1>` must be identical.
  * Edge case, note only: a quoted digit (`'1'> f`) should not count.
* Make `args` and `redirects` consistently nil when empty so tests can compare against `Command{Name: "echo"}`.
* Small: `"%w:%w"` in the `ErrNoFileDefined` error is missing a space, and the comment "Only two types of redirect operators" is stale.

**Fixes: execute and streams**
* A non-zero exit from an external command is not a shell error. Treat `*exec.ExitError` (`errors.As`) as a normal result (record it for `$?` later) and keep `ErrExternalCommand` for failing to start the command. Required by the `cat ... nonexistent 1> f` example. Failing test first.
* `execute` ignores `redirect.FD`. Use `switch redirect.FD { case 1: stdout = f; case 2: stderr = f }`.
* Pass `stderr` to builtins (`func(args []string, stdout, stderr io.Writer) error`) so `cd /missing > f` prints its error to the console and not into the file.
* `run()` prints `error: ...` lines to stdout. Move them to stderr, then give the `TestRun` table a `wantStderr` field (zero value means nothing expected).

Tests to add at the boundary:
* `output` buffer is empty after a redirect (nothing leaks to the terminal)
* `>` overwrites an existing file
* builtin and external commands both redirect
* `echo ">" out.txt` (currently failing)
* `echo >` returns `ErrSyntax`
* Fixture-based stream test: `partial 1> f.txt`, where `partial` prints `out` to stdout, `err` to stderr and exits 1. Expect the file to be `"out\n"`, stdout `"$ $ "` and stderr `"err\n"`. Add the same row with `>`.
* Fix `ShouldWritesStdoutToFileAndStdErrToConsole`: the file for `ls` should be `""` (the `error:` line was compared against the file by mistake), and replace `ls /nonexistant` with the fixture. `ls` wording differs between GNU and macOS, and it exits non-zero.
* A redirected command followed by a normal command: the output must not leak into the next one.
* `echo hi > f world`: args are `hi world` and the redirect is `f`
* `echo a > f1 > f2`: both files are created and the output goes to `f2`
* `> f` and `echo > > f` return the contract's result / a syntax error



Responsibility split is right: the parser describes the redirect (data only), `execute` opens the file, builtins only see an `io.Writer`.

**Correctness (fix first)**

* Parser can't tell an operator from a quoted literal. `echo ">" out.txt` should print `> out.txt` and create no file. The tokenizer owns quoting, so it should recognise `>` (typed tokens: Word / Operator).
* `ParseLine` edge cases:
  * `echo hi 1> f` leaves `1>` as an arg
  * `echo >` should return `ErrNoFileDefined` (wrapped in `ErrSyntax`)
  * redirect not at the end of the line (`echo hi > f world`) - should append to words to args after filename
* Pre-existing, check: `runCommand` errors on a non-zero exit and `run()` treats that as fatal. Try `ls /nonexistent`.
  * Meaning: a non-zero exit (`ls /nonexistent` exits 2) came back as an error from `runCommand`, so the shell reported it as its own failure. Real shells treat it as the command's result (`$?`), so nothing extra is printed. See "A non-zero exit..." under Fixes: execute and streams.

**Design**

* `Redirect{FD int, Path string, Append bool}`: parse the operator into meaning so the executor never compares `">"`. Fix the `fileDiscriptor` typo, export the fields (avoids `cmp.AllowUnexported`) and use struct literals in tests instead of `NewRedirect`.
* Handler: `openRedirect(r Redirect) (io.WriteCloser, error)`, tested in isolation with `t.TempDir()`:
  * creates a new file
  * truncates an existing file
  * errors on a missing directory
  * command does not run if the open fails

**Questions to carry forward**

* What does the tokenizer know that the parser has lost?
* When the open fails, what state is the shell in and what does the user see?

**Suggested order:** failing test for quoted `">"`, then the `Redirects []Redirect` refactor, then `openRedirect`.
