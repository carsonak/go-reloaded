package interpreter

import (
	"errors"
	"fmt"
	"strconv"

	"go-reloaded/token"

	"go-reloaded/lexer"
)

///////////////// PRIVATE FUNCTIONS ///////////////

func isVowel(c byte) bool {
	return c == 'a' || c == 'e' || c == 'i' ||
		c == 'o' || c == 'u'
}

///////////////// PUBLIC FUNCTIONS ////////////////

func Interprate(lxr lexer.Lexer) (string, error) {
	processed := []token.Token(nil)
	tok, err := lxr.NextToken()
	var articleRef *token.Token = nil

	for err == nil && tok.Id != token.EOF {
		switch tok.Id {
		case token.Punctuation | token.Quote:
			processed = append(processed, tok)
		case token.Word:
			firstByte := tok.Val[0]
			if articleRef != nil && (isVowel(firstByte) || firstByte == 'h') {
				articleRef.Val += "n"
			}

			articleRef = nil
			processed = append(processed, tok)
		case token.ArticleA:
			articleRef = &tok
			processed = append(processed, tok)
		case token.Bin:
			var numString *string = nil
			for i := len(processed) - 1; i >= 0; i-- {
				if processed[i].Id == token.Word {
					numString = &processed[i].Val
					break
				}
			}

			if numString == nil {
				return "", errors.New("missing number to convert before `(bin)` command")
			}

			var num int64
			num, err = strconv.ParseInt(*numString, 2, 0)
			if err != nil {
				return "", err
			}

			*numString = fmt.Sprint(num)
		case token.Hex:
			var numString *string
			for i := len(processed) - 1; i >= 0; i-- {
				if processed[i].Id == token.Word {
					numString = &processed[i].Val
				}
			}

			if numString == nil {
				return "", errors.New("missing number to convert before `(hex)` command")
			}

			var num int64
			num, err = strconv.ParseInt(*numString, 16, 0)
			if err != nil {
				return "", err
			}

			*numString = fmt.Sprint(num)
		}

		tok, err = lxr.NextToken()
		case Cap:
		case Low:
		case Up:
	}

	if err != nil {
		return "", err
	}
}
