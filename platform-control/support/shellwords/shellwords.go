// Package shellwords splits a command line into arguments using the quoting and
// escaping rules a POSIX shell applies, without running a shell. Command Jobs
// pass the arguments straight to the image, so a doubled space, an empty
// argument, or a quoted phrase must survive exactly as the user typed it.
package shellwords

import (
	"errors"
	"strings"
)

var (
	// ErrUnterminatedQuote reports a quote that is never closed.
	ErrUnterminatedQuote = errors.New("shellwords: unterminated quote")
	// ErrTrailingEscape reports a backslash at the end of the line.
	ErrTrailingEscape = errors.New("shellwords: trailing escape")
)

// Parse splits line into arguments. Single quotes are literal. Double quotes
// keep spaces and resolve the shell's backslash escapes for $, `, ", \ and a
// newline. A backslash outside quotes escapes the next character.
func Parse(line string) ([]string, error) {
	var (
		args    []string
		current strings.Builder
		quoted  bool
		started bool
		quote   rune
	)

	flush := func() {
		if !started {
			return
		}
		args = append(args, current.String())
		current.Reset()
		started = false
	}

	runes := []rune(line)
	for i := 0; i < len(runes); i++ {
		char := runes[i]

		if quoted {
			switch quote {
			case '\'':
				if char == '\'' {
					quoted = false
					continue
				}
				current.WriteRune(char)
			case '"':
				switch char {
				case '"':
					quoted = false
				case '\\':
					if i+1 >= len(runes) {
						return nil, ErrTrailingEscape
					}
					next := runes[i+1]
					if next == '$' || next == '`' || next == '"' || next == '\\' || next == '\n' {
						if next != '\n' {
							current.WriteRune(next)
						}
						i++
						continue
					}
					current.WriteRune(char)
				default:
					current.WriteRune(char)
				}
			}
			continue
		}

		switch char {
		case ' ', '\t', '\n':
			flush()
		case '\'', '"':
			quoted = true
			started = true
			quote = char
		case '\\':
			if i+1 >= len(runes) {
				return nil, ErrTrailingEscape
			}
			next := runes[i+1]
			if next == '\n' {
				i++
				continue
			}
			current.WriteRune(next)
			started = true
			i++
		default:
			current.WriteRune(char)
			started = true
		}
	}

	if quoted {
		return nil, ErrUnterminatedQuote
	}
	flush()

	return args, nil
}
