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

// `bin` command

func TestGetBinCommandToken(t *testing.T) {
	l := New("(bin)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Bin {
		t.Errorf("Expected peeking returns the `bin` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Bin {
		t.Errorf("Expected next returns the `bin` command token. Error: %v", err)
	}
}

// `cap` command

func TestGetCapCommandToken(t *testing.T) {
	l := New("(cap)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Cap {
		t.Errorf("Expected peeking returns the `cap` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Cap {
		t.Errorf("Expected next returns the `cap` command token. Error: %v", err)
	}
}

// `hex` command

func TestGetHexCommandToken(t *testing.T) {
	l := New("(hex)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Hex {
		t.Errorf("Expected peeking returns the `hex` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Hex {
		t.Errorf("Expected next returns the `hex` command token. Error: %v", err)
	}
}

// `low` command

func TestGetLowCommandToken(t *testing.T) {
	l := New("(low)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Low {
		t.Errorf("Expected peeking returns the `low` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Low {
		t.Errorf("Expected next returns the `low` command token. Error: %v", err)
	}
}

// `up` command

func TestGetUpCommandToken(t *testing.T) {
	l := New("(up)")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Up {
		t.Errorf("Expected peeking returns the `up` command token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Up {
		t.Errorf("Expected next returns the `up` command token. Error: %v", err)
	}
}

// words

func TestGetWordToken(t *testing.T) {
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
