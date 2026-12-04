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
	ErrEmptyCommand        = errors.New("tokenising returned zero words")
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
	word  strings.Builder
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
// to the word buffer.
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
		t.word.WriteByte(char)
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
		if canEscapeWithBackslash[nChar] {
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

func (t *tokeniser) readEscape() error {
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

func (t *tokeniser) flushWord() {
	if t.word.Len() > 0 {
		t.args = append(t.args, t.word.String())
		t.word.Reset()
	}
}

func (t *tokeniser) skipSpaces() {
	for char, found := t.peek(); found && char == WhiteSpace; char, found = t.peek() {
		t.advance()
	}
}

func (t *tokeniser) tokenize() ([]string, error) {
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
	}

	if t.word.Len() > 0 {
		t.args = append(t.args, t.word.String())
		t.word.Reset()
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
	t := NewTokenizer(args)

	return t.tokenize()
}

type Command struct {
	Name string
	Args []string
	// TODO: extend to identify builtins
}

func ParseLine(input string) (Command, error) {
	tokens, err := tokenize(input)
	if err != nil {
		return Command{}, err
	}

	if len(tokens) == 0 {
		return Command{}, ErrEmptyCommand
	}

	cmd := Command{
		Name: tokens[0],
		Args: tokens[1:],
	}

	return cmd, nil
}
