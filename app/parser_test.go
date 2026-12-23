package main

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestParseLineWithRedirects(t *testing.T) {
	t.Run("ReturnsStandardOuputRedirectWithFilename", func(t *testing.T) {
		// GIVEN an input line with the > operator and a filename
		input := "echo hello > output.txt"
		want := Command{
			Name:      "echo",
			Args:      []string{"hello"},
			Redirects: []Redirect{{FD: 1, Path: "output.txt"}},
		}

		// WHEN parsing the line
		got, err := ParseLine(input)
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}

		// THEN the command has an FD 1 redirect to the file and the operator is not an argument
		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
	t.Run("IgnoresQuotedOverwriteOperator", func(t *testing.T) {
		// GIVEN an input line with a quoted ">"
		input := `echo hello ">" output.txt`
		want := Command{
			Name: "echo",
			Args: []string{"hello", ">", "output.txt"},
		}
		// WHEN parsing input
		got, err := ParseLine(input)
		if err != nil {
			t.Fatalf("could not parse line: %v", err)
		}
		// THEN a redirect is ignored and the operator, filename is parsed as an arg
		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
	t.Run("RejectsOverwriteOperatorWithNoFile", func(t *testing.T) {
		// GIVEN an input line with > as last character
		input := "echo hello >"
		// WHEN parsing input
		_, err := ParseLine(input)
		// THEN raises an ErrNoFileDefined
		if !errors.Is(err, ErrNoFileDefined) {
			t.Errorf("incorrect err: %v", err)
		}
	})
	t.Run("RejectsAppendOperatorWithNoFile", func(t *testing.T) {
		// GIVEN an input line with > as last character
		input := "echo hello >>"
		// WHEN parsing input
		_, err := ParseLine(input)
		// THEN raises an ErrNoFileDefined
		if !errors.Is(err, ErrNoFileDefined) {
			t.Errorf("incorrect err: %v", err)
		}
	})
	t.Run("ReturnsWithExplictStdOutputOverwriteOperator", func(t *testing.T) {
		// GIVEN an input line with the explicit 1> operator and a filename
		input := "echo hello 1> output.txt"
		want := Command{
			Name:      "echo",
			Args:      []string{"hello"},
			Redirects: []Redirect{{FD: 1, Path: "output.txt"}},
		}

		// WHEN parsing the line
		got, err := ParseLine(input)
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}

		// THEN the result is the same as for > and the 1 is not an argument
		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
	t.Run("AppendsToArgsAfterFilename", func(t *testing.T) {
		// GIVEN an input line with a word after the redirect filename
		input := "echo hello > output.txt again"
		want := Command{
			Name:      "echo",
			Args:      []string{"hello", "again"},
			Redirects: []Redirect{{FD: 1, Path: "output.txt"}},
		}

		// WHEN parsing the line
		got, err := ParseLine(input)
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}

		// THEN the extra word is kept as an argument after the earlier ones
		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("WritesStandardErrorToFile", func(t *testing.T) {
		// GIVEN input cmd with explicit stderr redirect to file f1
		input := "echo hello 2> output.txt"
		// WHEN Parsing
		got, err := ParseLine(input)
		// THEN
		// - Commands and args should be extracted
		// - Redirect with FD 2 and path f1
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}

		want := Command{
			Name: "echo",
			Args: []string{"hello"},
			Redirects: []Redirect{
				{
					FD:   2,
					Path: "output.txt",
				},
			},
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("ParsedLine(%q): got %+v, want %+v", input, got, want)
		}
	})
	t.Run("ReturnsCmdStdOutputAppendOperator", func(t *testing.T) {
		// GIVEN input cmd with stdout append redirect to file f1
		input := "echo hello >> output.txt"
		want := Command{
			Name: "echo",
			Args: []string{"hello"},
			Redirects: []Redirect{
				{
					FD:     1,
					Path:   "output.txt",
					Append: true,
				},
			},
		}
		// WHEN Parsing
		got, err := ParseLine(input)
		// THEN Command with Redirect Operator with Append set to True
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("ParsedLine(%q): got %+v, want %+v", input, got, want)
		}
	})
	t.Run("ReturnsCmdStdErrAppendOperator", func(t *testing.T) {
		// GIVEN input cmd with stderr append redirect to file f1
		input := "echo hello 2>> output.txt"
		want := Command{
			Name: "echo",
			Args: []string{"hello"},
			Redirects: []Redirect{
				{
					FD:     2,
					Path:   "output.txt",
					Append: true,
				},
			},
		}
		// WHEN Parsing
		got, err := ParseLine(input)
		// THEN Command with Redirect Operator with FD 2 and Append set to True
		if err != nil {
			t.Fatalf("should not fail: %v", err)
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("ParsedLine(%q): got %+v, want %+v", input, got, want)
		}
	})

	// Multiple redirect cases have repeatable setup and assertion patterns
	testMultipleRedirectCases := []struct {
		name  string
		input string
		want  Command
	}{
		{
			// GIVEN operators: stdout overwrite + stderr append
			name:  "ReturnsStdOutOverwriteOperatorFollowedByStdErrAppendOperator",
			input: "echo hello > first 2>> second",
			want: Command{
				Name: "echo",
				Args: []string{"hello"},
				Redirects: []Redirect{
					{
						FD:     1,
						Path:   "first",
						Append: false,
					},
					{
						FD:     2,
						Path:   "second",
						Append: true,
					},
				},
			},
		},
		{
			// GIVEN operators: stdout append + stderr overwrite
			name:  "ReturnsStdOutAppendOperatorFollowedByStdErrOverwriteOperator",
			input: "echo hello >> first 2> second",
			want: Command{
				Name: "echo",
				Args: []string{"hello"},
				Redirects: []Redirect{
					{
						FD:     1,
						Path:   "first",
						Append: true,
					},
					{
						FD:     2,
						Path:   "second",
						Append: false,
					},
				},
			},
		},
		{
			// GIVEN operators: stdout append + stdout append
			name:  "ReturnsMultipleRedirectsWithSameType",
			input: "echo hello > first > second",
			want: Command{
				Name: "echo",
				Args: []string{"hello"},
				Redirects: []Redirect{
					{
						FD:     1,
						Path:   "first",
						Append: false,
					},
					{
						FD:     1,
						Path:   "second",
						Append: false,
					},
				},
			},
		},
	}

	for _, tc := range testMultipleRedirectCases {
		t.Run(tc.name, func(t *testing.T) {
			// WHEN parsing
			got, err := ParseLine(tc.input)
			// THEN Command returns multiple redirects
			if err != nil {
				t.Fatalf("should not fail: %v", err)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ParsedLine(%q): got %+v, want %+v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseLine(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  Command
	}{
		{
			name:  "SplitsUnquotedCommandAndArgs",
			input: "echo hello",
			want: Command{
				Name: "echo",
				Args: []string{"hello"},
			},
		},
		{
			name:  "SplitsQuotedCommandAndArgs",
			input: `'my program' 'x y'`,
			want: Command{
				Name: "my program",
				Args: []string{"x y"},
			},
		},
		{
			name:  "FallsbackToCommandBehaviourWithIncompleteExplicitStdOutRedirect",
			input: "echo 1", // Redirct explicit 1>
			want: Command{
				Name: "echo",
				Args: []string{"1"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN the case's input line

			// WHEN parsing it
			got, err := ParseLine(tc.input)
			if err != nil {
				t.Fatalf("should not error: %v", err)
			}

			// THEN the command name and arguments match the expected ones
			if got.Name != tc.want.Name {
				t.Errorf("got command: %q, want %q", got.Name, tc.want.Name)
			}

			if !slices.Equal(got.Args, tc.want.Args) {
				t.Errorf("got args: %q, want %q", got.Args, tc.want.Args)
			}
		})
	}

	// TODO: add unhappy path for parsing
}

func TestTokenizationOperators(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  []Token
	}{
		{
			name:  "WithOverwriteSplitsAtDefaultRedirect",
			input: "echo hello > output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "1>", // `>` converts to `1>`
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "WithAppendSplitsAtDefaultRedirect",
			input: "echo hello >> output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "1>>", // `>>` converts to `1>>`
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "WithOverwriteSplitsAtStdoutRedirect",
			input: "echo hello 1> output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "1>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "WithAppendSplitsAtStdoutRedirect",
			input: "echo hello 1>> output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "1>>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "WithAppendSplitsAtStderrRedirect",
			input: "echo hello 2>> output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "2>>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "WithOverwriteSplitsAtStderrRedirect",
			input: "echo hello 2> output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "2>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "WithOverwriteIgnoresUnknownFDRedirectNumbers",
			input: "echo hello 5> output.txt", // `5>` is unknown FileDescriptor
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "5",
					Kind:  Word,
				},
				{
					Value: "1>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "CombinesAdjoiningStdoutDigitAsWord",
			input: "echo a1> output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "a1",
					Kind:  Word,
				},
				{
					Value: "1>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "CombinesAdjoiningStderrDigitAsWord",
			input: "echo a2> output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "a2",
					Kind:  Word,
				},
				{
					Value: "1>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
		{
			name:  "CombinesAdjoiningStdoutDigitWithFilename",
			input: "echo hello 1>output.txt",
			want: []Token{
				{
					Value: "echo",
					Kind:  Word,
				},
				{
					Value: "hello",
					Kind:  Word,
				},
				{
					Value: "1>",
					Kind:  Operator,
				},
				{
					Value: "output.txt",
					Kind:  Word,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN the case's input line

			// WHEN tokenizing it
			got, err := tokenizeLine(tc.input)
			if err != nil {
				t.Fatalf("should not error: %v", err)
			}

			// THEN the tokens, including their kinds, match the expected ones
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("tokens mismatch: got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseOperator(t *testing.T) {
	testCases := []struct {
		name           string
		lexeme         string
		wantFD         int
		wantAppendMode bool
	}{
		{
			name:           "ReturnsDefaultRedirect",
			lexeme:         ">",
			wantFD:         1,
			wantAppendMode: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fd, appendMode := parseOperator(tc.lexeme)

			if fd != tc.wantFD {
				t.Errorf("FD: got %d, want %d", fd, tc.wantFD)
			}

			if appendMode != tc.wantAppendMode {
				t.Errorf("Append mode: got %v, want %v", appendMode, tc.wantAppendMode)
			}
		})
	}
}

func TestTokenizationUnquoted(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "SplitsAtSpaces",
			input: "hello world",
			want:  []string{"hello", "world"},
		},
		{
			name:  "KeepsSingleWord",
			input: "hello",
			want:  []string{"hello"},
		},
		{
			name:  "CollapsesConsecutiveSpaces",
			input: "hello    world",
			want:  []string{"hello", "world"},
		},
		{
			name:  "ReturnsNoArgumentsForSpacesOnly",
			input: "   ",
			want:  []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN the case's unquoted input line
			// (WHEN and THEN are in assertTokenizedOutput)
			assertTokenizedOutput(t, tc.input, tc.want)
		})
	}
}

func TestTokenizationSingleQuoted(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "RemovesQuotes",
			input: "'hello world'",
			want:  []string{"hello world"},
		},
		{
			name:  "PreservesWhitespace",
			input: "'hello    world'",
			want:  []string{"hello    world"},
		},
		{
			name:  "PreservesWhitespaceAtQuotedEdges",
			input: "' \tx\t '",
			want:  []string{" \tx\t "},
		},
		{
			name:  "ReturnsNoArgumentsForEmptyQuotes",
			input: "''",
			want:  []string{},
		},
		{
			name:  "IgnoresStandaloneEmptyQuotesBetweenArgs",
			input: "left '' right",
			want:  []string{"left", "right"},
		},
		{
			name:  "PreservesSpecialCharacters",
			input: "'$%!~\\'",
			want:  []string{"$%!~\\"},
		},
		{
			name:  "JoinsFragmentsAroundEmptyQuotes",
			input: "hello''world",
			want:  []string{"helloworld"},
		},
		{
			name:  "ConcatenatesAdjacentQuotedFragments",
			input: "'hello''world'",
			want:  []string{"helloworld"},
		},
		{
			name:  "SplitsQuotedFragmentsSeparatedBySpaces",
			input: "'hello'   'world'",
			want:  []string{"hello", "world"},
		},
		{
			name:  "CombinesQuotedAndUnquotedFragments",
			input: "pre'x y'post next",
			want:  []string{"prex ypost", "next"},
		},
		{
			name:  "IgnoresTrailingEmptyQuotes",
			input: "helloworld''",
			want:  []string{"helloworld"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN the case's input line with single quotes
			// (WHEN and THEN are in assertTokenizedOutput)
			assertTokenizedOutput(t, tc.input, tc.want)
		})
	}
}

func TestTokenizationDoubleQuoted(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  []string
	}{
		{
			// GIVEN consecutive spaces inside double quotes
			name:  "PreservesSpaces",
			input: `"hello   world"`,
			want:  []string{"hello   world"},
		},
		{
			// GIVEN adjacent double quotes between two unquoted fragments
			name:  "JoinsFragmentsAroundEmptyQuotes",
			input: `hello""world`,
			want:  []string{"helloworld"},
		},
		{
			// GIVEN a double-quoted prefix next to unquoted text
			name:  "JoinsQuotedPrefixToUnquotedSuffix",
			input: `"hello"world`,
			want:  []string{"helloworld"},
		},
		{
			// GIVEN an unquoted prefix next to double-quoted text
			name:  "JoinsUnquotedPrefixToQuotedSuffix",
			input: `hello"world"`,
			want:  []string{"helloworld"},
		},
		{
			// GIVEN double-quoted fragments separated by an unquoted space
			name:  "SplitsQuotedFragmentsSeparatedBySpaces",
			input: `"hello" "world"`,
			want:  []string{"hello", "world"},
		},
		{
			// GIVEN a single quote inside a double-quoted argument
			name:  "KeepsLiteralSingleQuote",
			input: `"sotiri's test"`,
			want:  []string{"sotiri's test"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokenizedOutput(t, tc.input, tc.want)
		})
	}
}

func TestTokenizationBackslashEscapes(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  []string
	}{
		{
			// GIVEN an unquoted argument with three escaped spaces
			name:  "KeepsEscapedSpacesInOneArgument",
			input: `three\ \ \ spaces`,
			want:  []string{"three   spaces"},
		},
		{
			name:  "SplitsAtUnescapedSpaceBeforeEscapedSpaces",
			input: `three \ \ \ spaces`,
			want:  []string{"three", "   spaces"},
		},
		{
			name:  "SplitsAtUnescapedSpacesAfterEscapedSpace",
			input: `three\   spaces`,
			want:  []string{"three ", "spaces"},
		},
		{
			name:  "RemovesBackslashBeforeUnquotedLetter",
			input: `test\nexample`,
			want:  []string{"testnexample"},
		},
		{
			name:  "UnquotedBackslashEscapesBackslash",
			input: `hello\\world`,
			want:  []string{`hello\world`},
		},
		{
			name:  "KeepsEscapedSpecialCharactersLiteral",
			input: `\'\"\$\*\&\?`,
			want:  []string{`'"$*&?`},
		},
		{
			name:  "KeepsBackslashBeforeNewlineInsideSingleQuotes",
			input: "'shell\\\nscript'",
			want:  []string{"shell\\\nscript"},
		},
		{
			name:  "KeepsBackslashBeforeDoubleQuoteInsideSingleQuotes",
			input: `'example\"test'`,
			want:  []string{`example\"test`},
		},
		{
			name:  "JoinsSingleQuotedTextAndEscapedSingleQuote",
			input: `test'example'\'hello`,
			want:  []string{`testexample'hello`},
		},
		{
			name:  "DoubleQuotedBackslashEscapesBackslash",
			input: `"A \\ escapes itself"`,
			want:  []string{`A \ escapes itself`},
		},
		{
			name:  "DoubleQuotedBackslashEscapesDoubleQuote",
			input: `"A \" inside double quotes"`,
			want:  []string{`A " inside double quotes`},
		},
		{
			name:  "KeepsBackslashBeforeOrdinaryCharacterInsideDoubleQuotes",
			input: `"pre\qpost"`,
			want:  []string{`pre\qpost`},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assertTokenizedOutput(t, tc.input, tc.want)
		})
	}
}

func assertTokenizedOutput(t *testing.T, input string, want []string) {
	t.Helper()

	// WHEN invoking the parser with the input
	got, err := tokenizeLine(input)
	// THEN it returns the expected arguments without an error
	if err != nil {
		t.Fatalf("parseArgs(%s): %v", input, err)
	}
	if gotValues := tokenValues(got); !slices.Equal(gotValues, want) {
		t.Errorf("parseArgs(%s) = %q, want %q", input, gotValues, want)
	}
}

// tokenValues returns the text of each token. It is for the quoting and escaping
// tests, where only the text matters and every token is a Word.
func tokenValues(tokens []Token) []string {
	values := make([]string, len(tokens))
	for i, token := range tokens {
		values[i] = token.Value
	}
	return values
}

func TestTokenizationErrors(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  error
	}{
		{
			// GIVEN unquoted input ending in a backslash
			name:  "RejectsTrailingUnquotedBackslash",
			input: `hello\`,
			want:  ErrEndingInBackslash,
		},
		{
			// GIVEN a single quote with no matching closing quote
			name:  "RejectsLoneOpeningSingleQuote",
			input: "'",
			want:  ErrUnclosedSingleQuote,
		},
		{
			// GIVEN an unclosed single quote after a pair of empty quotes
			name:  "RejectsUnclosedSingleQuoteAfterEmptyQuotes",
			input: "hello'''world",
			want:  ErrUnclosedSingleQuote,
		},
		{
			// GIVEN an open double quote and a backslash at the end of input
			name:  "RejectsTrailingBackslashInsideDoubleQuotes",
			input: `"hello\`,
			want:  ErrUnclosedDoubleQuote,
		},
		{
			// GIVEN a lone character open double quote
			name:  "RejectsLoneOpenDoubleQuote",
			input: `"`,
			want:  ErrUnclosedDoubleQuote,
		},
		{
			// GIVEN a backslash that escapes the final double quote
			name:  "RejectsEscapedFinalDoubleQuote",
			input: `"hello\"`,
			want:  ErrUnclosedDoubleQuote,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// WHEN invoking the parser with the input
			got, err := tokenizeLine(tc.input)

			// THEN it returns the expected error and nil arguments
			if !errors.Is(err, tc.want) {
				t.Errorf("parseArgs(%s) error = %v, want %v", tc.input, err, tc.want)
			}
			if got != nil {
				t.Errorf("parseArgs(%s) tokens = %+v, want nil", tc.input, got)
			}
		})
	}
}
