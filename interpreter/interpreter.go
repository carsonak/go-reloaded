package interpreter

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go-reloaded/token"

	"go-reloaded/lexer"
)

///////////////// PRIVATE FUNCTIONS ///////////////

func isVowel(c byte) bool {
	c = strings.ToLower(string([]byte{c}))[0]

	return c == 'a' || c == 'e' || c == 'i' ||
		c == 'o' || c == 'u'
}

// Concatenate the values of a slice of tokens into a string.
func tokensToString(tokens []token.Token) string {
	output := ""

	for i, tok := range tokens {
		if i > 0 && tok.Id != token.Punctuation {
			output += " "
		}

		if tok.Id == token.Quote {
			tok.Val = "'" + strings.TrimSpace(tok.Val[1:len(tok.Val)-1]) + "'"
		}

		output += tok.Val
	}

	return output
}

/*
- Find the last `n` tokens of a given type in a slice and return their values.

- @param tokens slice of tokens to search.

- @param tokenType the type of the tokens to search for.

- @param n positive non-zero number indicating the number of tokens to find.
*/
func valOfLastNTokens(tokens []token.Token, tokenType token.Type, n int) []*string {
	result := []*string(nil)

	for i := len(tokens) - 1; i >= 0 && n > 0; i-- {
		if tokens[i].Id == tokenType {
			result = append(result, &tokens[i].Val)
			n--
		}
	}

	return result
}

// Capitalise the first letter of words in a slice.
func capitaliseWords(words []*string) {
	for _, wrd := range words {
		*wrd = strings.ToUpper((*wrd)[:1]) + (*wrd)[1:]
	}
}

// Turn every letter of words in a slice into lowercase.
func lowerWords(words []*string) {
	for _, wrd := range words {
		*wrd = strings.ToLower(*wrd)
	}
}

// Turn every letter of words in a slice into uppercase.
func upperWords(words []*string) {
	for _, wrd := range words {
		*wrd = strings.ToUpper(*wrd)
	}
}

///////////////// PUBLIC FUNCTIONS ////////////////

// Interprate a series of tokens from the lexer.
func Interprate(lxr lexer.Lexer) (string, error) {
	processed := []token.Token(nil)
	currentTok, err := lxr.NextToken()
	var prevTok *token.Token = nil

	for err == nil && currentTok.Id != token.EOF {
		switch currentTok.Id {
		case token.Punctuation:
			if prevTok.Id == token.Punctuation {
				prevTok.Val += currentTok.Val
			} else {
				processed = append(processed, currentTok)
				prevTok = &processed[len(processed)-1]
			}
		case token.ArticleA, token.Quote, token.Unknown, token.Word:
			if currentTok.Id == token.Word && prevTok != nil && prevTok.Id == token.ArticleA {
				firstByte := currentTok.Val[0]
				if isVowel(firstByte) || firstByte == 'h' {
					prevTok.Val += "n"
					prevTok = nil
				}
			}

			processed = append(processed, currentTok)
			prevTok = &processed[len(processed)-1]
		case token.Bin, token.Hex:
			if len(currentTok.Args) > 0 {
				return "", fmt.Errorf("`%s` command does not take any arguments", token.TokenTypeAsString[currentTok.Id])
			}

			words := valOfLastNTokens(processed, token.Word, 1)

			if len(words) < 1 {
				return "", errors.New("missing number to convert before `(bin)` command")
			}

			numString := words[0]
			var num int64

			switch currentTok.Id {
			case token.Bin:
				num, err = strconv.ParseInt(*numString, 2, 0)
				if err != nil {
					return "", err
				}
			case token.Hex:
				num, err = strconv.ParseInt(*numString, 16, 0)
				if err != nil {
					return "", err
				}
			}

			*numString = fmt.Sprint(num)
		case token.Cap, token.Low, token.Up:
			if len(currentTok.Args) > 1 {
				return "", fmt.Errorf("`%s` command takes atmost one argument", token.TokenTypeAsString[currentTok.Id])
			}

			wordsToConvert := 1

			if len(currentTok.Args) == 1 {
				wordsToConvert, err = strconv.Atoi(currentTok.Args[0])
				if err != nil {
					return "", fmt.Errorf("invalid argument to `%s` command: %v", token.TokenTypeAsString[currentTok.Id], err)
				}
			}

			if wordsToConvert < 1 {
				return "", fmt.Errorf("invalid argument to `%s` command", token.TokenTypeAsString[currentTok.Id])
			}

			words := valOfLastNTokens(processed, token.Word, wordsToConvert)

			if len(words) < wordsToConvert {
				return "", fmt.Errorf("not enough words before the `%s` "+
					"command, expected %d got %d",
					token.TokenTypeAsString[currentTok.Id], wordsToConvert, len(words))
			}

			switch currentTok.Id {
			case token.Cap:
				capitaliseWords(words)
			case token.Low:
				lowerWords(words)
			case token.Up:
				upperWords(words)
			}
		}

		currentTok, err = lxr.NextToken()
	}

	if err != nil {
		return "", err
	}

	return tokensToString(processed), nil
}
