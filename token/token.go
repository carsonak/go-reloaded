package token

import "fmt"

type Type int

// Token types.
const (
	Unknown Type = iota

	EOF
	Punctuation
	Quote
	Word

	// Articles
	ArticleA

	// Commands
	Bin
	Cap
	Hex
	Low
	Up
)

// Represents a token used by the lexer.
type Token struct {
	Id   Type
	Val  string   // The raw value of the token.
	Args []string // Arguments of a command token.
}

// Token types as strings.
var TokenTypeAsString = map[Type]string{
	ArticleA:    "ArticleA",
	Bin:         "Bin",
	Cap:         "Cap",
	EOF:         "EOF",
	Hex:         "Hex",
	Low:         "Low",
	Punctuation: "Punctuation",
	Quote:       "Quote",
	Unknown:     "Unknown",
	Up:          "Up",
	Word:        "Word",
}

// command token keywords
var Keywords = map[string]Type{
	"bin": Bin,
	"cap": Cap,
	"hex": Hex,
	"low": Low,
	"up":  Up,
}

// Return the string representation of Token struct.
func (tok Token) ToString() string {
	return fmt.Sprintf("{ %s, %q, %v }", TokenTypeAsString[tok.Id], tok.Val, tok.Args)
}
