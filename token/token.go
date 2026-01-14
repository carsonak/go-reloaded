package token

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
