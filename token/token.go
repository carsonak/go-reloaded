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
		Unknown:     "Unknown",
		EOF:         "EOF",
		Punctuation: "Punctuation",
		Quote:       "Quote",
		Word:        "Word",
		ArticleA:    "ArticleA",
		Bin:         "Bin",
		Cap:         "Cap",
		Hex:         "Hex",
		Low:         "Low",
		Up:          "Up",
	}

	return fmt.Sprintf("{ %s, %q, %v }", IdAsString[tok.Id], tok.Val, tok.Args)
}
