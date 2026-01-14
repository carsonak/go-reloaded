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

// Get the first word in a string.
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

/////////////// PRIVATE METHODS ////////////////

// Skip white space characters in the input text.
func (lx *Lexer) skipWhitespace() {
	str := lx.input[lx.rp:]
	end := 0

	for i, r := range str {
		if !unicode.IsSpace(r) {
			end = i
			break
		}
	}

	if end == 0 {
		firstRune, _ := utf8.DecodeLastRuneInString(str)
		if unicode.IsSpace(firstRune) {
			end = len(str)
		}
	}

	lx.rp += end
}

func (lx *Lexer) peekCommand() (token.Token, error) {
	str := lx.input[lx.rp:]
	end := 0
	_, runeLen := utf8.DecodeRuneInString(str)

	// Incase of end of string, end is not be advanced
	end += runeLen
	cmd := fisrtWord(str[end:])

	tokenType, exists := token.Keywords[cmd]
	if !exists {
		maxRunes := 10
		errorString := fmt.Sprintf("Unknown command: >%.*s", maxRunes, str)

		if len(str) > maxRunes {
			errorString += "..."
		}

		return token.Token{Id: token.Unknown, Val: cmd}, errors.New(errorString)
	}

	end += len(cmd)
	if str[end] != ')' {
		maxRunes := 10
		errorString := fmt.Sprintf("Missing closing parenthesis: >%.*s", maxRunes, str)

		if len(str) > maxRunes {
			errorString += "..."
		}

		return token.Token{}, errors.New(errorString)
	}

	end++
	return token.Token{Id: tokenType, Val: str[:end]}, nil
}

func (lx *Lexer) peekQuote() (token.Token, error) {
	str := lx.input[lx.rp:]
	end := 0

	for i, r := range str {
		if i > 0 && r == '\'' {
			end = i + 1
			break
		}
	}

	if end == 0 {
		maxRunes := 10
		errorString := fmt.Sprintf("Missing closing quote: >%.*s", maxRunes, str)

		if len(str) > maxRunes {
			errorString += "..."
		}

		return token.Token{}, errors.New(errorString)
	}

	return token.Token{Id: token.Quote, Val: str[:end]}, nil
}

func (lx *Lexer) peekPunctuation() (token.Token, error) {
	str := lx.input[lx.rp:]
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

	return token.Token{Id: token.Quote, Val: str[:end]}, nil
}

// Return the next word token without advancing the rune pointer.
func (lx *Lexer) peekWord() (token.Token, error) {
	str := lx.input[lx.rp:]
	end := 0

	for i, r := range str {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			end = i
		}
	}

	if end == 0 {
		firstRune, _ := utf8.DecodeRuneInString(str)

		if unicode.IsLetter(firstRune) && unicode.IsNumber(firstRune) {
			end = len(str)
		}
	}

	return token.Token{Id: token.Word, Val: str[:end]}, nil
}

/////////////// PUBLIC METHODS /////////////////

// Return a new instance of a Lexer struct initialised with the given text.
func New(input_text string) Lexer {
	return Lexer{input: input_text}
}

// Return the next token in the input text.
func (lx *Lexer) PeekNext() (token.Token, error) {
	lx.skipWhitespace()

	if lx.rp >= len(lx.input) {
		return token.Token{Id: token.EOF}, nil
	}

	var err error = nil
	var tok token.Token
	firstRune, _ := utf8.DecodeRuneInString(lx.input[lx.rp:])

	if firstRune == '(' {
		tok, err = lx.peekCommand()
	} else if firstRune == '\'' {
		tok, err = lx.peekQuote()
	} else if isPunctuation(firstRune) {
		tok, err = lx.peekPunctuation()
	} else {
		tok, err = lx.peekWord()
		if err == nil && (tok.Val == "a" || tok.Val == "A") {
			tok.Id = token.ArticleA
		}
	}

	return tok, err
}

// Return the next token in the input text.
func (lx *Lexer) NextToken() (token.Token, error) {
	tok, err := lx.PeekNext()

	if err == nil {
		lx.rp += len(tok.Val)
	}

	return tok, err
}
