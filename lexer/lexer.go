package lexer

import (
	"errors"
	"fmt"
	"unicode"
	"unicode/utf8"

	"go-reloaded/token"
)

// Context data used while lexing text.
type Lexer struct {
	input string // text to be processed.
	rp    int    // rune pointer.
}

/////////////// PRIVATE FUNCTIONS ////////////////

// Count white space characters at the beginning of the string.
func countLeadingWhitespace(str string) int {
	end := 0

	for i, r := range str {
		if !unicode.IsSpace(r) {
			end = i
			break
		}
	}

	if end == 0 {
		firstRune, _ := utf8.DecodeRuneInString(str)
		if unicode.IsSpace(firstRune) {
			end = len(str)
		}
	}

	return end
}

// Return the first word in a string.
// If the first rune is not a letter or number the returned string will be empty.
func fisrtWord(s string) string {
	end := 0
	for i, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			end = i
			break
		}
	}

	if end == 0 {
		firstRune, _ := utf8.DecodeRuneInString(s)
		if unicode.IsLetter(firstRune) || unicode.IsNumber(firstRune) {
			end = len(s)
		}
	}

	return s[:end]
}

// Check if a rune is a punctuation character.
func isPunctuation(r rune) bool {
	return r == '.' || r == ',' || r == '!' || r == '?' || r == ':' || r == ';'
}

func isUnknown(r rune) bool {
	return r != '(' && r != '\'' &&
		!isPunctuation(r) && !unicode.IsLetter(r) &&
		!unicode.IsNumber(r) && !unicode.IsSpace(r)
}

/////////////// PRIVATE METHODS ////////////////

// Return the next command token without advancing the rune pointer.
func (lxr *Lexer) peekCommand() (token.Token, error) {
	str := lxr.input[lxr.rp:]
	end := 0
	_, runeLen := utf8.DecodeRuneInString(str)

	// Incase of end of string, end is not be advanced
	end += runeLen
	cmd := fisrtWord(str[end:])

	tokenType, exists := token.Keywords[cmd]
	if !exists {
		maxContextLen := 20
		errorString := fmt.Sprintf("Unknown command: >%.*s", maxContextLen, str)

		if len(str) > maxContextLen {
			errorString += "..."
		}

		return token.Token{}, errors.New(errorString)
	}

	tok := token.Token{Id: tokenType}
	end += len(cmd)

	for str[end] == ',' {
		end++
		end += countLeadingWhitespace(str[end:])
		arg := fisrtWord(str[end:])

		if len(arg) < 1 {
			maxContextLen := 20
			errorString := fmt.Sprintf("Missing argument after comma: >%.*s", maxContextLen, str)

			if len(str) > maxContextLen {
				errorString += "..."
			}

			return token.Token{}, errors.New(errorString)
		}

		tok.Args = append(tok.Args, arg)
		end += len(arg)
	}

	if str[end] != ')' {
		maxContextLen := 20
		errorString := fmt.Sprintf("Missing closing parenthesis: >%.*s", maxContextLen, str)

		if len(str) > maxContextLen {
			errorString += "..."
		}

		return token.Token{}, errors.New(errorString)
	}

	end++
	tok.Val = str[:end]
	return tok, nil
}

// Return the next quote token without advancing the rune pointer.
func (lxr *Lexer) peekQuote() (token.Token, error) {
	str := lxr.input[lxr.rp:]
	end := 0

	for i, r := range str {
		if i > 0 && r == '\'' {
			end = i + 1
			break
		}
	}

	if end == 0 {
		maxContextLen := 20
		errorString := fmt.Sprintf("Missing closing quote: >%.*s", maxContextLen, str)

		if len(str) > maxContextLen {
			errorString += "..."
		}

		return token.Token{}, errors.New(errorString)
	}

	return token.Token{Id: token.Quote, Val: str[:end]}, nil
}

// Return the next punctuation token without advancing the rune pointer.
func (lxr *Lexer) peekPunctuation() (token.Token, error) {
	str := lxr.input[lxr.rp:]
	end := 0

	for i, r := range str {
		if !isPunctuation(r) {
			end = i
			break
		}
	}

	if end == 0 {
		end = len(str)
	}

	return token.Token{Id: token.Punctuation, Val: str[:end]}, nil
}

// Return the next word token without advancing the rune pointer.
func (lxr *Lexer) peekWord() (token.Token, error) {
	str := lxr.input[lxr.rp:]
	end := 0

	for i, r := range str {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			end = i
			break
		}
	}

	if end == 0 {
		firstRune, _ := utf8.DecodeRuneInString(str)

		if unicode.IsLetter(firstRune) || unicode.IsNumber(firstRune) {
			end = len(str)
		}
	}

	return token.Token{Id: token.Word, Val: str[:end]}, nil
}

// Return the next unknown token without advancing the rune pointer.
func (lxr *Lexer) peekUnknown() (token.Token, error) {
	str := lxr.input[lxr.rp:]
	end := 0

	for i, r := range str {
		if !isUnknown(r) {
			end = i
			break
		}
	}

	if end == 0 {
		firstRune, _ := utf8.DecodeRuneInString(str)

		if isUnknown(firstRune) {
			end = len(str)
		}
	}

	return token.Token{Id: token.Unknown, Val: str[:end]}, nil
}

/////////////// PUBLIC METHODS /////////////////

// Return a new instance of a Lexer struct initialised with the given text.
func New(input_text string) Lexer {
	return Lexer{input: input_text}
}

// Return the next token in the input text.
func (lxr *Lexer) PeekNext() (token.Token, error) {
	lxr.rp += countLeadingWhitespace(lxr.input[lxr.rp:])

	if lxr.rp >= len(lxr.input) {
		return token.Token{Id: token.EOF}, nil
	}

	var tok token.Token
	var err error = nil
	firstRune, _ := utf8.DecodeRuneInString(lxr.input[lxr.rp:])

	if firstRune == '(' {
		tok, err = lxr.peekCommand()
	} else if firstRune == '\'' {
		tok, err = lxr.peekQuote()
	} else if isPunctuation(firstRune) {
		tok, err = lxr.peekPunctuation()
	} else if unicode.IsLetter(firstRune) || unicode.IsNumber(firstRune) {
		tok, err = lxr.peekWord()
		if err == nil && (tok.Val == "a" || tok.Val == "A") {
			tok.Id = token.ArticleA
		}
	} else {
		tok, err = lxr.peekUnknown()
	}

	return tok, err
}

// Return the next token in the input text.
func (lxr *Lexer) NextToken() (token.Token, error) {
	tok, err := lxr.PeekNext()

	if err == nil {
		lxr.rp += len(tok.Val)
	}

	return tok, err
}
