package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrUnclosedSingleQuote    = errors.New("closing single quote not found")
	ErrUnclosedDoubleQuote    = errors.New("closing double quote not found")
	ErrEndingInBackslash      = errors.New("last character cannot end in backslash")
	ErrEndOfInputArg          = errors.New("at end of input arg")
	ErrEmptyCommand           = errors.New("empty input provided")
	ErrSyntax                 = errors.New("illegal syntax provided")
	ErrRedirect               = errors.New("cannot redirect")
	ErrNoFileDefined          = errors.New("no file defined")
	ErrFileDescriptorNotFound = errors.New("file descriptor is not found")
)

const (
	SingleQuote          = '\''
	DoubleQuote          = '"'
	WhiteSpace           = ' '
	Backslash            = '\\'
	DollarSign           = '$'
	Backtick             = '`'
	RedirectStdOut       = "1>"
	RedirectStdErr       = "2>"
	RedirectAppendStdOut = "1>>"
	RedirectAppendStdErr = "2>>"
	FDStdOut             = '1'
	FDStdErr             = '2'
	RedirectDefault      = '>'
)

var FDbyRedirectOperator = map[string]byte{
	RedirectStdOut:       FDStdOut,
	RedirectStdErr:       FDStdErr,
	RedirectAppendStdOut: FDStdOut,
	RedirectAppendStdErr: FDStdErr,
}

// digitByteToInt returns the integer representation of the ascii like digit
// which is in byte type. So '2' is 2 (int). It only converts single digit ascii
// and returns boolean indicating if the conversion was successful.
func digitByteToInt(b byte) (int, bool) {
	if b < '0' || b > '9' {
		return 0, false
	}
	return int(b - '0'), true
}

type TokenKind int

func (t TokenKind) String() string {
	switch t {
	case Word:
		return "Word"
	case OverwriteOperator:
		return "OverwriteOperator"
	case AppendOperator:
		return "AppendOperator"
	default:
		return "Unknown"
	}
}

const (
	_ TokenKind = iota
	Word
	OverwriteOperator
	AppendOperator
)

type Token struct {
	Value string
	Kind  TokenKind
}

type tokenizer struct {
	input            string
	pos              int
	word             strings.Builder
	args             []Token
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
		t.args = append(t.args, Token{Value: t.word.String(), Kind: Word})
		t.word.Reset()
	}
}

func (t *tokenizer) skipSpaces() {
	for char, found := t.peek(); found && char == WhiteSpace; char, found = t.peek() {
		t.advance()
	}
}

func (t *tokenizer) readRedirects(char byte) (found bool) {
	// Need to check for buffer being empty, which indicates the start of a word in which
	// FileDescriptors can be interpreted
	if t.word.Len() == 0 {
		// Redirect append to stdout `1>>`
		if char == FDStdOut && t.pos+2 < len(t.input) && t.input[t.pos+1] == RedirectDefault && t.input[t.pos+2] == RedirectDefault {

			t.flushWord()
			t.args = append(t.args, Token{Value: RedirectAppendStdOut, Kind: AppendOperator})
			t.advance()
			t.advance()
			t.advance()
			return true
		}

		// Redirect overwrite to stdout `1>`
		if char == FDStdOut && t.pos+1 < len(t.input) && t.input[t.pos+1] == '>' {
			t.flushWord()
			t.args = append(t.args, Token{Value: RedirectStdOut, Kind: OverwriteOperator})
			t.advance()
			t.advance()
			return true
		}
		// Redirect append to stderr `2>>`
		if char == FDStdErr && t.pos+2 < len(t.input) && t.input[t.pos+1] == RedirectDefault && t.input[t.pos+2] == RedirectDefault {

			t.flushWord()
			t.args = append(t.args, Token{Value: RedirectAppendStdErr, Kind: AppendOperator})
			t.advance()
			t.advance()
			t.advance()
			return true
		}
		// Redirect overwrite to stderr `2>`
		if char == FDStdErr && t.pos+1 < len(t.input) && t.input[t.pos+1] == '>' {
			t.flushWord()
			t.args = append(t.args, Token{Value: RedirectStdErr, Kind: OverwriteOperator})
			t.advance()
			t.advance()
			return true
		}
	}

	// There is an ordering to this:
	// - Check Append `>>` operators first because they look ahead the furthest
	// - Check Overwrites `>` operators next

	// Default `>>`:  Redirect append to stdout `1>>`
	if char == RedirectDefault && t.pos+1 < len(t.input) && t.input[t.pos+1] == RedirectDefault {
		t.flushWord()
		t.args = append(t.args, Token{Value: RedirectAppendStdOut, Kind: AppendOperator})
		t.advance()
		t.advance()
		return true
	}
	// Default `>`: Redirect to stdout `1>`
	if char == RedirectDefault {
		t.flushWord()
		t.args = append(t.args, Token{Value: RedirectStdOut, Kind: OverwriteOperator})
		t.advance()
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
			if found := t.readRedirects(char); found {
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
		t.args = append(t.args, Token{Value: t.word.String(), Kind: Word})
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

func tokenizeLine(args string) ([]Token, error) {
	t := NewTokenizer(args)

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

func NewCommand(tokens []Token) (Command, error) {
	if len(tokens) == 0 {
		return Command{}, fmt.Errorf("%w: %w", ErrSyntax, ErrEmptyCommand)
	}
	name := tokens[0]
	args := make([]string, 0, len(tokens))
	var redirects []Redirect

	for i := 1; i < len(tokens); i++ {
		// Append operator `>>`
		if tokens[i].Kind == AppendOperator {
			if i < len(tokens)-1 && tokens[i+1].Kind == Word {
				if fd, exists := FDbyRedirectOperator[tokens[i].Value]; exists {
					redirects = append(redirects, Redirect{
						FD:     int(fd - '0'),
						Path:   tokens[i+1].Value,
						Append: true,
					})
					i++
					continue
				}
				return Command{}, fmt.Errorf("%w: %w", ErrSyntax, ErrFileDescriptorNotFound)
			}
			return Command{}, fmt.Errorf("%w:%w", ErrSyntax, ErrNoFileDefined)
		}

		// Overwrite operator `>`
		if tokens[i].Kind == OverwriteOperator {
			if i < len(tokens)-1 && tokens[i+1].Kind == Word {
				if fd, exists := FDbyRedirectOperator[tokens[i].Value]; exists {
					redirects = append(redirects, Redirect{
						FD:     int(fd - '0'),
						Path:   tokens[i+1].Value,
						Append: false,
					})
					i++
					continue
				}
				return Command{}, fmt.Errorf("%w:%w", ErrSyntax, ErrFileDescriptorNotFound)
			}
			return Command{}, fmt.Errorf("%w:%w", ErrSyntax, ErrNoFileDefined)
		}
		args = append(args, tokens[i].Value)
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
