package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrUnclosedSingleQuote     = errors.New("closing single quote not found")
	ErrUnclosedDoubleQuote     = errors.New("closing double quote not found")
	ErrEndingInBacksreturnlash = errors.New("character must follow an escaped backslash")
	ErrEndingInBackslash       = errors.New("last character cannot end in backslash")
	ErrEndOfInputArg           = errors.New("at end of input arg")
	ErrNoArgsFound             = errors.New("splitting input line revealed no args parsed")
)

const (
	SingleQuote = '\''
	DoubleQuote = '"'
	WhiteSpace  = ' '
	Backslash   = '\\'
	DollarSign  = '$'
	Backtick    = '`'
)

type tokeniser struct {
	input string
	pos   int
	buff  strings.Builder
	args  []string
}

func (t *tokeniser) eof() bool {
	return t.pos >= len(t.input)
}

func (t *tokeniser) peek() (byte, bool) {
	if t.eof() {
		return 0, false
	}
	return t.input[t.pos], true
}

func (t *tokeniser) advance() error {
	if t.eof() {
		return ErrEndOfInputArg
	}
	t.pos++
	return nil
}

// readSingleQuoted iterates the cursor until closing quote or EOF, writing each byte
// to the buffer.
func (t *tokeniser) readSingleQuoted() error {
	if err := t.advance(); err != nil {
		return fmt.Errorf("moving to next position when reading single quotes: %w", ErrUnclosedSingleQuote)
	}
	for char, found := t.peek(); found; char, found = t.peek() {
		// Early exit when finding corresponding closing quote
		if char == SingleQuote {
			t.advance()
			return nil
		}
		t.buff.WriteByte(char)
		t.advance()
	}
	// Move cursor
	t.advance()
	return ErrUnclosedSingleQuote
}

func (t *tokeniser) readDoubleQuoted() error {
	canEscapeWithBackslash := map[byte]bool{
		DollarSign:  true,
		Backtick:    true,
		DoubleQuote: true,
		Backslash:   true,
	}

	if err := t.advance(); err != nil {
		return fmt.Errorf("moving to next position when reading double quotes: %w", ErrUnclosedDoubleQuote)
	}

	for char, found := t.peek(); found; char, found = t.peek() {
		// Early exit when finding corresponding closing quote
		if char == DoubleQuote {
			t.advance()
			return nil
		}
		// Non backslash - write byte to buffer
		if char != Backslash {
			t.buff.WriteByte(char)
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
		if canEscapeWithBackslash[nChar] {
			t.buff.WriteByte(nChar)
			t.advance()
			continue
		}
		// flush backslash to buffer
		t.buff.WriteByte(char)
	}

	// Move cursor
	t.advance()
	return ErrUnclosedDoubleQuote
}

func (t *tokeniser) readEscape() error {
	t.advance()
	if t.eof() {
		return ErrEndingInBackslash
	}
	if char, found := t.peek(); found {
		t.buff.WriteByte(char)
	}
	t.advance()
	return nil
}

func (t *tokeniser) skipSpaces() {
	// Flush arg to buffer
	if t.buff.Len() > 0 {
		t.args = append(t.args, t.buff.String())
		t.buff.Reset()
	}

	// skip whitespaces
	for char, found := t.peek(); found && char == WhiteSpace; char, found = t.peek() {
		t.advance()
	}
}

func (t *tokeniser) parse() ([]string, error) {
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
			t.skipSpaces()
		default:
			// ordinary chars
			t.buff.WriteByte(char)
			t.advance()
		}
	}

	if t.buff.Len() > 0 {
		t.args = append(t.args, t.buff.String())
		t.buff.Reset()
	}
	if err != nil {
		return nil, err
	}

	return t.args, nil
}

func NewTokenizer(args string) *tokeniser {
	return &tokeniser{input: args}
}

func tokenize(args string) ([]string, error) {
	ap := NewTokenizer(args)

	return ap.parse()
}

// ExecutableRequest is a data structure that encapsulates both its command and corresponding
// args to run
type ExecutableRequest struct {
	Cmd  string
	Args []string
	// TODO: extend to identify builtins
}

// Parser consumes an input line, tokenising and parsing both the cmd and args.
type Parser struct {
	input string
}

func NewParser(input string) *Parser {
	return &Parser{input}
}

func (p *Parser) Parse() (ExecutableRequest, error) {
	tokens, err := tokenize(p.input)
	if err != nil {
		return ExecutableRequest{}, err
	}

	if len(tokens) == 0 {
		return ExecutableRequest{}, ErrNoArgsFound
	}

	exr := ExecutableRequest{
		Cmd:  tokens[0],
		Args: tokens[1:],
	}

	return exr, nil
}
