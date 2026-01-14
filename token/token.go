package token

import "fmt"

type Type int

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

var Keywords = map[string]Type{
	"bin": Bin,
	"cap": Cap,
	"hex": Hex,
	"low": Low,
	"up":  Up,
}

// Represents a token used by the lexer.
type Token struct {
	Id   Type
	Val  string
	Args []string
}

func (tok Token) ToString() string {
	IdAsString := map[Type]string{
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

	return fmt.Sprintf("{ %s, %q, %v }", IdAsString[tok.Id], tok.Val, tok.Args)
}
