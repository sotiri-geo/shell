# Personal Log

This contains any tips and tricks that I've learnt in order to handle issues more effectively.

* Break the problem down into compontents
* Try to write up a small contract that will hold regardless of the implementation e.g. "when a user does X, then Y happens"
* Try and get one complete behaviour working early before building out every handler
* Write a small failing test on the boundary between the components. Keep distinction between the responsibilites
* Add a small helper to make test path
* Keep feedback loop short and get a single behaviour running as early as possible


## Testing

When refactoring tests after you've refactored code, be mindful that the boundary of existing tests may change. In relation to what
we've done in this project:

* Initially execute() contained the logic for routing so we tested how we handle `type` in there i.e. main_test.go
* Then we extracted this logic into its own handler `handleType`
* Tested this through builtins_test.go, for the builtin and external command paths
* Now decided that the existing tests in main_test.go are no longer relevant to test the behaviour of the type handler through there
* We should instead focus that the routing is done correctly, i.e. make sure the responsibilites are being tested:
    * Does the user input reach the right handler with the right args


### Extending table tests vs t.Run()

A good measure of whether we should extend an existing table test vs creating another sub-test using t.Run() is whether the subject under
test requires a different setup/assertion pattern to the existing test cases. If you need a different env setup (or assertion pattern) but 
the test is closely related to the other tests, just add another t.Run() under that test group.

## Refactoring

* Let the test cases guide you on potential areas that may need refactoring 
* We've initially seen early during the dispatching of builtin handlers in the `execute()` func, that builtin names are managed in two places: One in the `execute()` body and another in `handleType` map. This risk of drift causes refactoring pressure, that is visible when writing tests across the boundaries. Because these lists of builtin names may become difficult to keep consistent.

## Identifying responsiblities

* When working on parsing single quotes, the question came up as to where this responsibility belonged.
* What should the command handler need to know about how the user wrote its original args. Should it need to be able to understand how to parsing single quotes, or is this agnositic to all commands. In this case, does the responsibility belong to the caller?
* Big question: How can you test that the shell ACTUALLY preserved the boundary within single quotes. Doing thing inside echo command can mask the underlinning operations. i.e. echo 'helloworld' and echo hello''world would return the same response, so it doesn't PROVE that the parsing actually occurred.
  * We are more concerned with WHAT was passed into echo i.e. did 'helloworld' and hello''world both resolve as helloworld before being
    dipatched to the echoHandler?

## Terminology

With reference to the execute command, we've discussed this difference in the switch statement part whether to call it a router or a dispatcher:
* Router - emphasises choosing the desitination (where is should go based off the command name)
* Dispatcher - emphasises handing off the work to the designated handler to be invoked i.e. "echo" matches to the "echoHandler"

Both of these often happen at the same time. If you split these two into separaet functions - a lookup could return the handler (router) and the dispatcher could call that handler. However, in this codebase I would say "execute dispatches commands", the term describes what the code does, regardless of the implementation.

## Effectively naming tests

Name each table case after the behaviour you’d want to see in the failure log. The input shows how you trigger it, and the assertion shows the exact result. The name tells the reader why the case exists.

For your parser tests:

| Less helpful | Better | What the better name tells you |
|---|---|---|
| WithThreeBackslashes | KeepsEscapedSpacesInOneArgument | The test checks whether escaped spaces split an argument. |
| WithAdjacentQuotes | ConcatenatesAdjacentQuotedFragments | The fragments should form a single argument. |
| WithUnclosedSingleQuote | RejectsUnclosedSingleQuote | The parser should return an error. |
| WithUnclosedSingleQuote under TestRun | ContinuesAfterUnclosedSingleQuote | The shell should execute the next command. |
| WithWhitespace | PreservesWhitespaceInsideDoubleQuotes | Both the kind of whitespace behaviour and where it applies are clear. |

The two unmatched quote cases are a good example. The same input can exercise different responsibilities. A parser test can prove the error is returned. A REPL test earns ContinuesAfterUnclosedSingleQuote by sending a second command and checking its output. If it only checks the diagnostic, ReportsUnclosedSingleQuote is the more accurate name.

When you’re stuck on a name, write this sentence first: “If this test fails, it means the parser no longer ___.” For three\ \ \ spaces, you might fill in “keeps escaped spaces in one argument.” That gives you KeepsEscapedSpacesInOneArgument. If you can only fill in “handles three backslashes,” ask what distinguishes the correct result from the likely bug. That distinction is what belongs in the name.


## Cursor based struct

Your Idea: Struct + Helper Methods (The Scanner / Lexer Pattern)

Your proposed refactor is a textbook idiomatic Go pattern: an unexported scanner/parser struct behind a plain function API.
```go
    // Public/package API stays identical — all existing tests remain your safety net.
    func parseArgs(input string) ([]string, error) {
        p := &argParser{input: input}
        return p.parse()
    }

    type argParser struct {
        input string
        pos   int
        buf   strings.Builder
        args  []string
    }
```
 
Why this is idiomatic in Go

 • Zero API churn: Callers don't need to construct a parser struct; it's purely an internal implementation detail to avoid threading (input, pos, &buf) through every helper (like getClosingIndex currently has to).
 • Single cursor + tiny bounds-safe primitives: Give the struct 2–3 tiny navigation methods:
 ```go
    func (p *argParser) eof() bool     { return p.pos >= len(p.input) }
    func (p *argParser) peek() byte    { return p.input[p.pos] } // or (byte, bool)
    func (p *argParser) advance() byte { ch := p.input[p.pos]; p.pos++; return ch }
```

Then each syntactic rule becomes a small, self-contained method:
• readSingleQuoted() error
• readDoubleQuoted() error
• readEscape() error
• flushArg() / skipSpaces()

## Refactoring Parser to take the whole input line 

Currenty design splits cmd, args prior to parser, and the parser only handles 
```go
func execute(line string, out io.Writer) (shouldExit bool, err error) {
	command, args, _ := strings.Cut(line, " ")
	pargs, err := parseArgs(args)
	if err != nil {
		return false, err
	}
```

* Issue occurs when we want the same parsing behaviour for the command (i.e. presevered space within quotes etc)
* Current setup would mean if we continued this way, our design would define similar behaviour in two places
* Refactoring the parser to now tokenise the entire line and have it responsible for handling both the `cmd` and args means logic lives in one place and the boundary is clear


## Naming: Parser vs Tokeniser vs Lexer

Hit a sticking point with the way I was naming my methods. The main issue was that the original `argParser` evolved into accepting the entire line as input and producing a list of strings, i.e. Tokens. 

```
"echo hello world" -> argParser:: []string{"echo", "hello", "world"}

```

This is more associated to `tokenising`, which by defininiton takes inputs and splits it into pieces, in this case `tokens`. This is the stricter defininiton of it.

**Lexer**

The lexer extends the tokeniser definition and classifies the tokens like `SPACE`, `WORD`, `REDIRECT`, so we can think of this as a `{text, classification}.` In practice, most codebases use these terms interchangably, but for the purpose of accuracy, we refrain from doing that and keep their strict definitio In practice, most codebases use these terms interchangably, but for the purpose of accuracy, we refrain from doing that and keep their strict definition.

**Parser**

Takes words and creates structure from it. We can think of it as constructing relationships between the tokens, like an AST.


## Recognising a func over a struct with methods

```go
// Parser consumes an input line, tokenising and parsing both the cmd and args.
type Parser struct {
	input string
}

func (p *Parser) Parse() (ExecutableRequest, error) {
	tokens, err := tokenize(p.input)
    ...
    }
```

The example above only holds input and has no state, so this should be a straight forward function. The naming is slightly incorrect as well as we are tokenzing the input line, so name it that!

## Classifying errors at the boundaries

Making a clear distinction about the types of errors that can be returned from each method allows downstream handlers to know how to classify them. The case example here was:

```go 
func ParseLine(line string) (Command, error) {
	tokens, err := tokenizeLine(line)
	// Every error returned here describes an invalid input on the current line
	if err != nil {
		return Command{}, fmt.Errorf("%w: %w", ErrSyntax, err)
	}
	if len(tokens) == 0 {
		return Command{}, fmt.Errorf("%w: %w", ErrSyntax, ErrEmptyCommand)
	}

    ...
}
```

Note: The format is the ("<recoverable-error>: <actual-upstream-error>"). This captures the chain effectively when debugging.

In the run() method we handle the error that run recognises, which is `ErrSyntax`:

```go
func run(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	for {
        ...
		// Recoverable errors
		if errors.Is(execErr, ErrSyntax) {
			if _, writeErr := fmt.Fprintf(out, "error: %v\n", execErr); writeErr != nil {
				return writeErr
			}
			continue
		}
    }
```

Here we created a parent error ErrSyntax that would wrap with the existing behaviour error that was returned like ErrUnclosedSingleQuote which is internal to the parser. This makes classifying the error at each boundary well understood. What does that mean in practice: 

* run() knows `ErrSyntax`: a recoverable error that gets returned from ParseLine 
* ParseLine() knows err from tokenizeLine is because the input line is invalid. Then we wrap with ErrSyntax and return to the caller who now only needs to concern themselves with pattern matching on the ErrSyntax.

## Finding a usecase for init()

Package level initialization occurs during package imports, with the full breakdown [here](https://go.dev/ref/spec#Package_initialization). But I found a sticking point that had a usecase for the init() func. This func takes 0 params and return no values. Its sole purpose is to run during the initialization process after the package level initialization finishes. In my case, before main() starts.

```go
// main.go
var builtinByID = map[string]builtin{
        "type": handleType,
        ...
    }
}

// builtin.go
func handleType(args []string, out io.Writer) error {
	var err error
	for _, arg := range args {
		if _, found := builtinByID[arg]; found {
			_, err = fmt.Fprintf(out, "%s is a shell builtin\n", arg)
			if err != nil {
				return err
			}
		} else {

```


Here’s a small example using your registry. It shows just the entry involved in the cycle.

```go
var builtinByID map[string]builtin

func init() {
    builtinByID = map[string]builtin{
        "type": handleType,
    }
}
```

The declaration starts builtinByID as a nil map. Then init() assigns the map literal. Storing handleType in the map doesn’t call it. It just stores the function so execute() can call it later, when the registry is ready.

That timing explains why this solves your error. In your original declaration, Go checks the initializer and sees builtinByID → handleType → builtinByID. Moving the assignment into init() takes it out of package-variable initialization. The runtime relationship still makes sense. The registry stores handleType, and handleType reads the registry when someone runs type. 

When to use it: For a small predictable setup with no side effects. Static registry mapping fits well. If setup needs a different configuration/can fail, then a separate function that can easily be tested in isolation for its lifecycle is recommended.


## Extending the design - Making the difficult to change designs first - Operators


**When something is a codesmell**

Signal: adding a third return value forced got, _, err := into your existing TestParseLine. When a change makes unrelated callers ignore something, the data usually belongs in an existing struct.


**Principles to follow**

- Decide the expensive-to-change things first. The ParseLine signature, Command and execute's writer parameters touch every test. The handler internals touch one function. Spend your design time on the first group.
- Look one step ahead without building it. You know >> and 2> are coming, so choose representations that don't force a rewrite (FD, Append, a slice). Don't implement them yet.
- Sort errors into `fatal` and `recoverable` early. Redirect failure is a new recoverable case. Note that runCommand already returns an error on a non-zero exit, which run treats as fatal. Check that against ls /nonexistent.
- Parse, don't re-check later. Resolve the raw syntax in the parser so the executor never has to look at ">".
- The test you can't write is feedback. The quoted ">" case is awkward only because the tokenizer discards information.


**Tokenising**

Tip: Keep the tokenizer basic/dumb. It should only know if something is either a WORD or an OPERATOR type. Let the parser decide if the word is a File based on the WORD positioning i.e. after an OPERATOR. This keeps your tokenizer simple.


## Multiwriter

I was previously stuck on an issuse which involved trying to implement a multi write of a cmd's stdout to different files e.g.:

`echo hello > f1 > f2`

In this case we would want `hello` to be written to both f1 and f2. This turned out to be `zsh` behaviour which is not `bash` or `POSIX` which we are building for in this shell, but it was an interesting issue worth documenting. The issue we had is currently in the wiring of Redirects -> file descriptors -> Creating/Appending Files -> stdout, stderr io.Writers:


```go
	for _, redirect := range cmd.Redirects {
		f, err := openRedirect(redirect)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrRedirect, err)
		}
		defer f.Close()
		switch redirect.FD {
		case 1:
			stdout = f
		case 2:
			stderr = f
		}
	}
```

In the case of two `>`, we were overwriting the previous `stdout` file pointer with the next file pointer. I explored two options:

1. Bring in the cmd handlers into the loop. Problem: Mulpitle executions for non-idempotent operations would leave an inconsistent state.
2. Somehow change the contract with the cmd handlers: have an array of file pointers that could be consumed downstream by the cmd handlers to write to (or something similar). This would act like a dispatcher for writers.

For (2), it seems we can get this for free with the `io.Multiwriter`

```go
var outs, errs []io.Writer
for _, r := range cmd.Redirects {
    f, err := openRedirect(r)
    // ...
    switch r.FD {
    case 1: outs = append(outs, f)
    case 2: errs = append(errs, f)
    }
}
if len(outs) > 0 { stdout = io.MultiWriter(outs...) }
if len(errs) > 0 { stderr = io.MultiWriter(errs...) }
```

- io.MultiWriter(a, b) returns one io.Writer that writes to both, like tee. Handlers still just see an io.Writer, and the command runs once.
- It's the decorator idea in Go: wrap writers instead of changing who consumes them. It works because io.Writer has one method.

**Costs of MultiWriter**
- It stops at the first error. If one writer fails, the rest of the list never gets that write.
- External commands lose the direct handoff. cmd.Stdout is no longer an *os.File, so os/exec makes a pipe and a copying goroutine instead of giving the child the file descriptor. That's fine for correctness, but it's a different mechanism from the single-file case.


## Refactoring design ideas

I had initially overcomplicated the `NewCommand` helper by having a repeated the same branch logic twice in the loop to handle both types of operators: OverwriteOperator and AppendOperator. This lead to duplicate code. By collapsing the Token.Kind to just `Operator` I introduced a helper within this parser that parsed the operator Kind for me, because we know at this level we would be consuming a Token with Kind Operator. It also makes pattern matching as simple as this:

```go
func parseOperator(lexeme string) (fd int, appendMode bool) {
	switch lexeme {
	case ">":
		return 1, false
	case ">>":
		return 1, true
	case "1>":
		return 1, false
	case "1>>":
		return 1, true
	case "2>":
		return 2, false
	case "2>>":
		return 2, true
	default:
		// unknown
		return 0, false
	}
}
```

Then as a result, the NewCommand calls this within the for loop with a reduced no. checks and a removal of the hacky way of mapping FileDescriptor of type bytes to integer representation, then having to check whether its an acceptable FileDescriptor integer. This means we don't need the additional error `ErrFileDescriptorNotFound` which was guarding a state that the tokenizer can never produce. Instead we let the types make it impossible instead: 

```go
func NewCommand(tokens []Token) (Command, error) {
	if len(tokens) == 0 {
		return Command{}, fmt.Errorf("%w: %w", ErrSyntax, ErrEmptyCommand)
	}
	name := tokens[0]
	args := make([]string, 0, len(tokens))
	var redirects []Redirect

	for i := 1; i < len(tokens); i++ {
		if tokens[i].Kind != Operator {
			args = append(args, tokens[i].Value)
			continue
		}
		if i+1 >= len(tokens) || tokens[i+1].Kind != Word {
			return Command{}, fmt.Errorf("%w: %w", ErrSyntax, ErrNoFileDefined)
		}

		// Extract Redirect Operator Properties
		fd, am := parseOperator(tokens[i].Value)
		fp := tokens[i+1].Value
		redirects = append(redirects, Redirect{FD: fd, Path: fp, Append: am})
		i++
	}

	return Command{Name: name.Value, Args: args, Redirects: redirects}, nil
}

```

## Resource ownership 

This was discussed when refactoring the redirect operations within the executor. We extracted this responsibility into a helper `applyRedirects` and there was a question around ownership of resources. Specifically, when a helper acquires resources that partially fails, who's responsible for cleaning up those resources? Do you forward that back to the caller or handle it internally in the handler?

Whenever you're designing a function that can partially fail, ask yourself two questions:

1. Who owns the resources acquired before the failure?
2. What observable side effects remain after the failure?


## Wrapping errors 

Only add when you have meaningful information to add at the current layer that the layer below doesnt have. The rule of thumb is:

> What information do I have at this layer that the layer below doesn't have?

If there is no new information to add, just returning the error is perfectly acceptable.
