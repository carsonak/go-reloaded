package lexer

import (
	"unicode"

	"go-reloaded/token"
)

// Context data used while lexing text.
type Lexer struct {
	input string // text to be processed.
	rp    int    // rune pointer.
}

// Return a new instance of a Lexer struct initialised with the given text.
func New(input_text string) Lexer {
	return Lexer{input: input_text}
}

// Check if a rune is a punctuation character.
func isPunctuation(r rune) bool {
	return r == '.' || r == ',' || r == '!' || r == '?' || r == ':' || r == ';'
}

// Skip white space characters in the input text.
func (self *Lexer) skipWhitespace() {
	for unicode.IsSpace(rune(self.input[self.rp])) {
		self.rp++
	}
}

// Return the next token in the input text.
func (self *Lexer) NextToken() token.Token {
	self.skipWhitespace()
	var tok token.Token
	current := self.input[self.rp]

	if current == '(' {
		tok = self.readCommand()
	} else if current == '\'' {
		tok = self.readQuote()
	} else if isPunctuation(current) {
		tok = self.readPunctuation()
	} else {
		tok = self.readWord()
		if string(tok.Val) == "a" {
			tok.Id = token.ArticleA
		}
	}

	return tok
}

func (self *Lexer) readCommand() token.Token {}
