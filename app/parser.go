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
	ErrNoFileDefined       = errors.New("no file defined")
	operators              = []string{"1>>", "2>>", ">>", "1>", "2>", ">"} // Ordered by longest first
)

const (
	SingleQuote = '\''
	DoubleQuote = '"'
	WhiteSpace  = ' '
	Backslash   = '\\'
	DollarSign  = '$'
	Backtick    = '`'
)

type TokenKind int

func (t TokenKind) String() string {
	switch t {
	case Word:
		return "Word"
	case Operator:
		return "Operator"
	default:
		return "Unknown"
	}
}

const (
	_ TokenKind = iota
	Word
	Operator
)

type Token struct {
	Value string
	Kind  TokenKind
}

type tokenizer struct {
	line             string
	pos              int
	word             strings.Builder
	tokens           []Token
	backslashEscapes map[byte]bool
}

func (t *tokenizer) eof() bool {
	return t.pos >= len(t.line)
}

func (t *tokenizer) peek() (byte, bool) {
	if t.eof() {
		return 0, false
	}
	return t.line[t.pos], true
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
		t.tokens = append(t.tokens, Token{Value: t.word.String(), Kind: Word})
		t.word.Reset()
	}
}

func (t *tokenizer) skipSpaces() {
	for char, found := t.peek(); found && char == WhiteSpace; char, found = t.peek() {
		t.advance()
	}
}

func (t *tokenizer) readOperator() bool {
	remaining := t.line[t.pos:]

	for _, op := range operators {
		if !strings.HasPrefix(remaining, op) {
			continue
		}
		if t.word.Len() > 0 && hasFDPrefix(op) {
			continue
		}
		t.flushWord()
		t.tokens = append(t.tokens, Token{Value: op, Kind: Operator})
		t.pos += len(op)
		return true
	}
	return false
}

func (t *tokenizer) tokenize() ([]Token, error) {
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
			if t.readOperator() {
				continue
			}
			t.word.WriteByte(char)
			t.advance()
		}

		if err != nil {
			return nil, err
		}
	}

	if t.word.Len() > 0 {
		t.tokens = append(t.tokens, Token{Value: t.word.String(), Kind: Word})
		t.word.Reset()
	}

	return t.tokens, nil
}

// hasFDPrefix reports whether the leading character is a file descriptor integer
func hasFDPrefix(s string) bool {
	return len(s) > 0 && s[0] >= '1' && s[0] <= '2'
}

func NewTokenizer(line string) *tokenizer {
	backslashEscapes := map[byte]bool{
		DollarSign:  true,
		Backtick:    true,
		DoubleQuote: true,
		Backslash:   true,
	}
	return &tokenizer{line: line, backslashEscapes: backslashEscapes}
}

func tokenizeLine(line string) ([]Token, error) {
	t := NewTokenizer(line)

	return t.tokenize()
}

type Redirect struct {
	// FD is file descriptor: i.e. 1 is stdout and 2 is stderr
	FD     int
	Path   string
	Append bool
}

type Command struct {
	Name      string
	Args      []string
	Redirects []Redirect
}

// parseOperator parses the operator token and returns its corresponding
// file descriptor and append status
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

func ParseLine(line string) (Command, error) {
	tokens, err := tokenizeLine(line)
	// Every error returned here describes an invalid input on the current line
	if err != nil {
		return Command{}, fmt.Errorf("%w: %w", ErrSyntax, err)
	}
	return NewCommand(tokens)
}
