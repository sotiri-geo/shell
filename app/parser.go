package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrUnclosedSingleQuote = errors.New("closing single quote not found")
	ErrUnclosedDoubleQuote = errors.New("closing double quote not found")
	ErrEndingInBackslash   = errors.New("last character cannot end in backslash")
	ErrEndOfInputArg       = errors.New("at end of input arg")
	ErrEmptyCommand        = errors.New("empty input provided")
	ErrSyntax              = errors.New("illegal syntax provided")
	ErrRedirect            = errors.New("cannot redirect")
)

const (
	SingleQuote = '\''
	DoubleQuote = '"'
	WhiteSpace  = ' '
	Backslash   = '\\'
	DollarSign  = '$'
	Backtick    = '`'
)

type Redirect struct {
	fileDiscriptor int
	operator       string
	file           string
}

func NewRedirect(fileDiscriptor int, operator, file string) *Redirect {
	return &Redirect{fileDiscriptor, operator, file}
}

type tokenizer struct {
	input            string
	pos              int
	word             strings.Builder
	args             []string
	backslashEscapes map[byte]bool
}

func (t *tokenizer) eof() bool {
	return t.pos >= len(t.input)
}

func (t *tokenizer) peek() (byte, bool) {
	if t.eof() {
		return 0, false
	}
	return t.input[t.pos], true
}

func (t *tokenizer) advance() {
	t.pos++
}

// readSingleQuoted iterates the cursor until closing quote or EOF, writing each byte
// to the word buffer.
func (t *tokenizer) readSingleQuoted() error {
	t.advance()
	for char, found := t.peek(); found; char, found = t.peek() {
		// Early exit when finding corresponding closing quote
		if char == SingleQuote {
			t.advance()
			return nil
		}
		t.word.WriteByte(char)
		t.advance()
	}
	// Move cursor
	t.advance()
	return ErrUnclosedSingleQuote
}

func (t *tokenizer) readDoubleQuoted() error {
	t.advance()

	for char, found := t.peek(); found; char, found = t.peek() {
		// Early exit when finding corresponding closing quote
		if char == DoubleQuote {
			t.advance()
			return nil
		}
		// Non backslash - write byte to word buffer
		if char != Backslash {
			t.word.WriteByte(char)
			t.advance()
			continue
		}

		// Only backslash char reaches this point, so we can
		// inspect next element
		t.advance()
		nChar, found := t.peek()

		// Unclosed quotes take priority over backslash last character error
		if !found {
			return ErrUnclosedDoubleQuote
		}

		// Ignore backslash and flush next char only
		if t.backslashEscapes[nChar] {
			t.word.WriteByte(nChar)
			t.advance()
			continue
		}
		// flush backslash to word buffer
		t.word.WriteByte(char)
	}

	// Move cursor
	t.advance()
	return ErrUnclosedDoubleQuote
}

func (t *tokenizer) readEscape() error {
	t.advance()
	if t.eof() {
		return ErrEndingInBackslash
	}
	if char, found := t.peek(); found {
		t.word.WriteByte(char)
	}
	t.advance()
	return nil
}

func (t *tokenizer) flushWord() {
	if t.word.Len() > 0 {
		t.args = append(t.args, t.word.String())
		t.word.Reset()
	}
}

func (t *tokenizer) skipSpaces() {
	for char, found := t.peek(); found && char == WhiteSpace; char, found = t.peek() {
		t.advance()
	}
}

func (t *tokenizer) tokenize() ([]string, error) {
	var err error
	for char, found := t.peek(); found; char, found = t.peek() {
		switch char {
		case Backslash:
			err = t.readEscape()
		case SingleQuote:
			err = t.readSingleQuoted()
		case DoubleQuote:
			err = t.readDoubleQuoted()
		case WhiteSpace:
			t.flushWord()
			t.skipSpaces()
		default:
			// ordinary chars
			t.word.WriteByte(char)
			t.advance()
		}

		if err != nil {
			return nil, err
		}
	}

	if t.word.Len() > 0 {
		t.args = append(t.args, t.word.String())
		t.word.Reset()
	}

	return t.args, nil
}

func NewTokenizer(args string) *tokenizer {
	backslashEscapes := map[byte]bool{
		DollarSign:  true,
		Backtick:    true,
		DoubleQuote: true,
		Backslash:   true,
	}
	return &tokenizer{input: args, backslashEscapes: backslashEscapes}
}

func tokenizeLine(args string) ([]string, error) {
	t := NewTokenizer(args)

	return t.tokenize()
}

type Command struct {
	Name string
	Args []string
	// TODO: extend to identify builtins
}

func ParseLine(line string) (Command, *Redirect, error) {
	tokens, err := tokenizeLine(line)
	// Every error returned here describes an invalid input on the current line
	if err != nil {
		return Command{}, nil, fmt.Errorf("%w: %w", ErrSyntax, err)
	}
	if len(tokens) == 0 {
		return Command{}, nil, fmt.Errorf("%w: %w", ErrSyntax, ErrEmptyCommand)
	}

	cmd := Command{
		Name: tokens[0],
		Args: tokens[1:],
	}

	// We will need to make this more robust - but identifying the second to last token as the operator and last token as file
	if len(tokens) > 2 && tokens[len(tokens)-2] == ">" {
		r := NewRedirect(1, tokens[len(tokens)-2], tokens[len(tokens)-1])
		// We do not want to keep the pipe operator in the args
		cmd.Args = tokens[1 : len(tokens)-2]
		return cmd, r, nil
	}

	return cmd, nil, nil
}
