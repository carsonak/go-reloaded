package lexer

import (
	"testing"

	"go-reloaded/token"
)

// Empty String.

func TestEmptyString(t *testing.T) {
	l := New("")

	t.Run("NextToken", func(t *testing.T) {
		tok, err := l.NextToken()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
		}
	})

	t.Run("PeekNext", func(t *testing.T) {
		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
		}

		tok, err = l.PeekNext()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected empty string to to return EOF token. Error: %v", err)
		}
	})
}

// `(bin)` command

func TestBinCommandTokens(t *testing.T) {
	t.Run("single bin token", func(t *testing.T) {
		l := New("(bin)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Bin || len(tok.Args) != 0 {
			t.Errorf("Expected peeking returns the `(bin)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Bin || len(tok.Args) != 0 {
			t.Errorf("Expected next returns the `(bin)` command token. Error: %v", err)
		}
	})
}

// func TestBadBinCommandTokens(t *testing.T) {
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

func TestCapCommandTokens(t *testing.T) {
	t.Run("single cap token", func(t *testing.T) {
		l := New("(cap)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Cap || len(tok.Args) != 0 {
			t.Errorf("Expected peeking returns the `(cap)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Cap || len(tok.Args) != 0 {
			t.Errorf("Expected next returns the `(cap)` command token. Error: %v", err)
		}
	})

	t.Run("cap token with argument", func(t *testing.T) {
		l := New("(cap, 10)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Cap || len(tok.Args) != 1 {
			t.Errorf("Expected peeking returns the `(cap)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Cap || len(tok.Args) != 1 {
			t.Errorf("Expected next returns the `(cap)` command token. Error: %v", err)
		}
	})
}

// `(hex)` command

func TestHexCommandTokens(t *testing.T) {
	t.Run("single hex token", func(t *testing.T) {
		l := New("(hex)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Hex || len(tok.Args) != 0 {
			t.Errorf("Expected peeking returns the `(hex)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Hex || len(tok.Args) != 0 {
			t.Errorf("Expected next returns the `(hex)` command token. Error: %v", err)
		}
	})
}

// func TestBadHexCommandTokens(t *testing.T) {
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

func TestLowCommandTokens(t *testing.T) {
	t.Run("single low token", func(t *testing.T) {
		l := New("(low)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Low || len(tok.Args) != 0 {
			t.Errorf("Expected peeking returns the `(low)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Low || len(tok.Args) != 0 {
			t.Errorf("Expected next returns the `(low)` command token. Error: %v", err)
		}
	})

	t.Run("low token with argument", func(t *testing.T) {
		l := New("(low, 10)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Low || len(tok.Args) != 1 {
			t.Errorf("Expected peeking returns the `(low)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Low || len(tok.Args) != 1 {
			t.Errorf("Expected next returns the `(low)` command token. Error: %v", err)
		}
	})
}

// `(up)` command

func TestUpCommandTokens(t *testing.T) {
	t.Run("single up token", func(t *testing.T) {
		l := New("(up)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Up || len(tok.Args) != 0 {
			t.Errorf("Expected peeking returns the `(up)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Up || len(tok.Args) != 0 {
			t.Errorf("Expected next returns the `(up)` command token. Error: %v", err)
		}
	})

	t.Run("up token with argument", func(t *testing.T) {
		l := New("(up, 10)")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Up || len(tok.Args) != 1 {
			t.Errorf("Expected peeking returns the `(up)` command token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Up || len(tok.Args) != 1 {
			t.Errorf("Expected next returns the `(up)` command token. Error: %v", err)
		}
	})
}

func TestPunctuationTokens(t *testing.T) {
	t.Run("full stop", func(t *testing.T) {
		l := New(".")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected peeking returns a punctuation token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected next returns a punctuation token. Error: %v", err)
		}
	})

	t.Run("comma", func(t *testing.T) {
		l := New(",")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected peeking returns a punctuation token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected next returns a punctuation token. Error: %v", err)
		}
	})

	t.Run("exclamation mark", func(t *testing.T) {
		l := New("!")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected peeking returns a punctuation token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected next returns a punctuation token. Error: %v", err)
		}
	})

	t.Run("question mark", func(t *testing.T) {
		l := New("?")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected peeking returns a punctuation token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected next returns a punctuation token. Error: %v", err)
		}
	})

	t.Run("colon", func(t *testing.T) {
		l := New(":")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected peeking returns a punctuation token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected next returns a punctuation token. Error: %v", err)
		}
	})

	t.Run("semi-colon", func(t *testing.T) {
		l := New(";")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected peeking returns a punctuation token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected next returns a punctuation token. Error: %v", err)
		}
	})

	t.Run("combination", func(t *testing.T) {
		l := New(".,!?:;")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected peeking returns a punctuation token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.Punctuation {
			t.Errorf("Expected next returns a punctuation token. Error: %v", err)
		}
	})
}

// word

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

// Indefinite article 'a'

func TestArticleToken(t *testing.T) {
	l := New("a")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.ArticleA {
		t.Errorf("Expected peeking returns an article token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.ArticleA {
		t.Errorf("Expected next returns an article token. Error: %v", err)
	}
}

// Unknown token

func TestUnknownToken(t *testing.T) {
	l := New("*")

	tok, err := l.PeekNext()
	if err != nil || tok.Id != token.Unknown {
		t.Errorf("Expected peeking returns an unknown token. Error: %v", err)
	}

	tok, err = l.NextToken()
	if err != nil || tok.Id != token.Unknown {
		t.Errorf("Expected next returns an unknown token. Error: %v", err)
	}
}

func TestWhitespaceToken(t *testing.T) {
	t.Run("single space", func(t *testing.T) {
		l := New(" ")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected peeking returns an unknown token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected next returns an unknown token. Error: %v", err)
		}
	})

	t.Run("multiple spaces", func(t *testing.T) {
		l := New("    			 		\t  \t\t")

		tok, err := l.PeekNext()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected peeking returns an unknown token. Error: %v", err)
		}

		tok, err = l.NextToken()
		if err != nil || tok.Id != token.EOF {
			t.Errorf("Expected next returns an unknown token. Error: %v", err)
		}
	})
}
