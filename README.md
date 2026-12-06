# Shell Project

A small interactive shell written in Go as part of the CodeCrafters Shell challenge. I’m using it to learn how shells parse input, find and run commands, and recover from errors without ending the session.

## Run it

From the repository root, use Go 1.27 or later to start the shell:

```sh
go run ./app
```

Run the tests with `go test ./...`.

## Try it

```text
$ type echo
echo is a shell builtin
$ echo 'hello world'
hello world
$ echo hi\
error: illegal syntax provided: last character cannot end in backslash
$ echo still running
still running
$ exit
```

## How it works

`run()` reads input and manages the prompt. `ParseLine()` turns each line into a command name and arguments, applying quoting and escape rules. `execute()` dispatches to a builtin or looks for an executable on `PATH`. [Shell loop and dispatch](app/main.go) · [Parser](app/parser.go)

## Development notes

I record design decisions, trade-offs, and follow-up work in the [status log](docs/status_log.md).
