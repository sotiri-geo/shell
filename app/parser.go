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
)

const (
	SingleQuote = '\''
	DoubleQuote = '"'
	WhiteSpace  = ' '
	Backslash   = '\\'
	DollarSign  = '$'
	Backtick    = '`'
)

type argParser struct {
	input string
	pos   int
	buff  strings.Builder
	args  []string
}

func (p *argParser) eof() bool {
	return p.pos >= len(p.input)
}

func (p *argParser) peek() (byte, bool) {
	if p.eof() {
		return 0, false
	}
	return p.input[p.pos], true
}

func (p *argParser) advance() error {
	if p.eof() {
		return ErrEndOfInputArg
	}
	p.pos++
	return nil
}

// readSingleQuoted iterates the cursor until closing quote or EOF, writing each byte
// to the buffer.
func (p *argParser) readSingleQuoted() error {
	if err := p.advance(); err != nil {
		return fmt.Errorf("moving to next position when reading single quotes: %w", ErrUnclosedSingleQuote)
	}
	for char, found := p.peek(); found; char, found = p.peek() {
		// Early exit when finding corresponding closing quote
		if char == SingleQuote {
			p.advance()
			return nil
		}
		p.buff.WriteByte(char)
		p.advance()
	}
	// Move cursor
	p.advance()
	return ErrUnclosedSingleQuote
}

func (p *argParser) readDoubleQuoted() error {
	canEscapeWithBackslash := map[byte]bool{
		DollarSign:  true,
		Backtick:    true,
		DoubleQuote: true,
		Backslash:   true,
	}

	if err := p.advance(); err != nil {
		return fmt.Errorf("moving to next position when reading double quotes: %w", ErrUnclosedDoubleQuote)
	}

	for char, found := p.peek(); found; char, found = p.peek() {
		// Early exit when finding corresponding closing quote
		if char == DoubleQuote {
			p.advance()
			return nil
		}
		// Non backslash - write byte to buffer
		if char != Backslash {
			p.buff.WriteByte(char)
			p.advance()
			continue
		}

		// Only backslash char reaches this point, so we can
		// inspect next element
		p.advance()
		nChar, found := p.peek()

		// Unclosed quotes take priority over backslash last character error
		if !found {
			return ErrUnclosedDoubleQuote
		}

		// Ignore backslash and flush next char only
		if canEscapeWithBackslash[nChar] {
			p.buff.WriteByte(nChar)
			p.advance()
			continue
		}
		// flush backslash to buffer
		p.buff.WriteByte(char)
	}

	// Move cursor
	p.advance()
	return ErrUnclosedDoubleQuote
}

func (p *argParser) readEscape() error {
	p.advance()
	if p.eof() {
		return ErrEndingInBackslash
	}
	if char, found := p.peek(); found {
		p.buff.WriteByte(char)
	}
	p.advance()
	return nil
}

func (p *argParser) skipSpaces() {
	// Flush arg to buffer
	if p.buff.Len() > 0 {
		p.args = append(p.args, p.buff.String())
		p.buff.Reset()
	}

	// skip whitespaces
	for char, found := p.peek(); found && char == WhiteSpace; char, found = p.peek() {
		p.advance()
	}
}

func (p *argParser) parse() ([]string, error) {
	var err error
	for char, found := p.peek(); found; char, found = p.peek() {
		switch char {
		case Backslash:
			err = p.readEscape()
		case SingleQuote:
			err = p.readSingleQuoted()
		case DoubleQuote:
			err = p.readDoubleQuoted()
		case WhiteSpace:
			p.skipSpaces()
		default:
			// ordinary chars
			p.buff.WriteByte(char)
			p.advance()
		}
	}

	if p.buff.Len() > 0 {
		p.args = append(p.args, p.buff.String())
		p.buff.Reset()
	}
	if err != nil {
		return nil, err
	}

	return p.args, nil
}

func NewArgParser(args string) *argParser {
	return &argParser{input: args}
}

func parseArgs(args string) ([]string, error) {
	ap := NewArgParser(args)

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
	// TODO check if not found, return parsing error
	cmd, args, _ := strings.Cut(p.input, " ")
	fmt.Printf("got command: %q, and args: %q - after cut string\n", cmd, args)
	pa := NewArgParser(args)
	pargs, err := pa.parse()
	if err != nil {
		return ExecutableRequest{}, err
	}

	exr := ExecutableRequest{
		Cmd:  cmd,
		Args: pargs,
	}

	return exr, nil
}
