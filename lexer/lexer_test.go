package lexer

import (
	"testing"

	"go-reloaded/token"
)

// Empty String.

func TestNextTokenOnAnEmptyString(t *testing.T) {
	l := New("")

	tok, err := l.NextToken()
	if err != nil || tok.Id != token.EOF {
		t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.EOF {
		t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
	}
}

func TestPeekNextOnAnEmptyString(t *testing.T) {
	l := New("")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.EOF {
		t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
	}

	tok, err = l.PeekNext()
	if err != nil || tok.Id != token.EOF {
		t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
	}
}

// `(bin)` command

func TestBinCommandToken(t *testing.T) {
	l := New("(bin)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Bin || len(tok.Args) != 0 {
		t.Errorf("Expected peeking returns the `(bin)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Bin || len(tok.Args) != 0 {
		t.Errorf("Expected next returns the `(bin)` command token. Error: %v", err)
	}
}

// func TestBadBinCommandToken(t *testing.T) {
// 	l := New("(bin, 10)")

// 	_, err := l.PeekNext()
// 	if err == nil {
// 		t.Errorf("Expected peeking on `(bin, 10)` to fail")
// 	}

// 	_, err = l.NextToken()
// 	if err == nil {
// 		t.Errorf("Expected next on `(bin, 10)` to fail")
// 	}
// }

// `(cap)` command

func TestCapCommandToken(t *testing.T) {
	l := New("(cap)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Cap || len(tok.Args) != 0 {
		t.Errorf("Expected peeking returns the `(cap)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Cap || len(tok.Args) != 0 {
		t.Errorf("Expected next returns the `(cap)` command token. Error: %v", err)
	}

	l = New("(cap, 10)")

	tok, err = l.PeekNext()
	if err != nil || tok.Id != token.Cap || len(tok.Args) != 1 {
		t.Errorf("Expected peeking returns the `(cap)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Cap || len(tok.Args) != 1 {
		t.Errorf("Expected next returns the `(cap)` command token. Error: %v", err)
	}
}

// `(hex)` command

func TestHexCommandToken(t *testing.T) {
	l := New("(hex)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Hex || len(tok.Args) != 0 {
		t.Errorf("Expected peeking returns the `(hex)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Hex || len(tok.Args) != 0 {
		t.Errorf("Expected next returns the `(hex)` command token. Error: %v", err)
	}
}

// func TestBadHexCommandToken(t *testing.T) {
// 	l := New("(hex, 10)")

// 	_, err := l.PeekNext()
// 	if err == nil {
// 		t.Errorf("Expected peeking on `(hex, 10)` fails")
// 	}

// 	_, err = l.NextToken()
// 	if err == nil {
// 		t.Errorf("Expected next on `(hex, 10)` fails")
// 	}
// }

// `(low)` command

func TestLowCommandToken(t *testing.T) {
	l := New("(low)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Low || len(tok.Args) != 0 {
		t.Errorf("Expected peeking returns the `(low)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Low || len(tok.Args) != 0 {
		t.Errorf("Expected next returns the `(low)` command token. Error: %v", err)
	}

	l = New("(low, 10)")

	tok, err = l.PeekNext()
	if err != nil || tok.Id != token.Low || len(tok.Args) != 1 {
		t.Errorf("Expected peeking returns the `(low)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Low || len(tok.Args) != 1 {
		t.Errorf("Expected next returns the `(low)` command token. Error: %v", err)
	}
}

// `(up)` command

func TestUpCommandToken(t *testing.T) {
	l := New("(up)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Up || len(tok.Args) != 0 {
		t.Errorf("Expected peeking returns the `(up)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Up || len(tok.Args) != 0 {
		t.Errorf("Expected next returns the `(up)` command token. Error: %v", err)
	}

	l = New("(up, 10)")

	tok, err = l.PeekNext()
	if err != nil || tok.Id != token.Up || len(tok.Args) != 1 {
		t.Errorf("Expected peeking returns the `(up)` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Up || len(tok.Args) != 1 {
		t.Errorf("Expected next returns the `(up)` command token. Error: %v", err)
	}
}

// words

func TestWordToken(t *testing.T) {
	l := New("Fuzz")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Word {
		t.Errorf("Expected peeking returns a word token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Word {
		t.Errorf("Expected next returns a word token. Error: %v", err)
	}
}
