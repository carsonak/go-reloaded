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
func tokensToString(tokens []token.Token) (string, error) {
	builder := strings.Builder{}
	inQuotes := false
	space := " "

	for i, tok := range tokens {
		if i < 1 {
			space = ""
		} else if inQuotes && (tok.Id == token.Quote || tokens[i-1].Id == token.Quote) {
			space = ""
		} else if tok.Id == token.Punctuation {
			space = ""
		} else {
			space = " "
		}

		if tok.Id == token.Quote {
			inQuotes = !inQuotes
		}

		builder.WriteString(space + tok.Val)
	}

	output := builder.String()

	if inQuotes {
		return output, errors.New("missing closing quotation")
	}

	return output, nil
}

// Find the last `n` tokens of a given type in a slice and return their values.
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
	currTok, err := lxr.NextToken()
	var prevTok *token.Token = nil

loop:
	for err == nil && currTok.Id != token.EOF {
		switch currTok.Id {
		case token.Punctuation, token.ArticleA, token.Quote, token.Unknown, token.Word:
			if currTok.Id == token.Word && prevTok != nil && prevTok.Id == token.ArticleA {
				firstByte := currTok.Val[0]
				if isVowel(firstByte) || firstByte == 'h' {
					prevTok.Val += "n"
					prevTok = nil
				}
			}

			processed = append(processed, currTok)
			prevTok = &processed[len(processed)-1]
		case token.Bin, token.Hex:
			if len(currTok.Args) > 0 {
				err = fmt.Errorf(
					"`%s` command does not take any arguments",
					token.TokenTypeAsString[currTok.Id],
				)
				break loop
			}

			words := valOfLastNTokens(processed, token.Word, 1)

			if len(words) < 1 {
				err = fmt.Errorf(
					"missing number before `%s` command",
					token.TokenTypeAsString[currTok.Id],
				)
				break loop
			}

			numString := words[0]
			var num int64

			switch currTok.Id {
			case token.Bin:
				num, err = strconv.ParseInt(*numString, 2, 0)
			case token.Hex:
				num, err = strconv.ParseInt(*numString, 16, 0)
			}

			if err == nil {
				*numString = fmt.Sprint(num)
			}
		case token.Cap, token.Low, token.Up:
			wordsToConvert := 1

			if len(currTok.Args) > 1 {
				err = fmt.Errorf(
					"`%s` command takes at most one argument",
					token.TokenTypeAsString[currTok.Id],
				)
				break loop
			} else if len(currTok.Args) == 1 {
				wordsToConvert, _ = strconv.Atoi(currTok.Args[0])
			}

			if wordsToConvert < 1 {
				err = fmt.Errorf(
					"invalid argument to `%s` command",
					token.TokenTypeAsString[currTok.Id],
				)
				break loop
			}

			words := valOfLastNTokens(processed, token.Word, wordsToConvert)

			if len(words) < wordsToConvert {
				err = fmt.Errorf(
					"not enough words before the `%s` command, expected %d got %d",
					token.TokenTypeAsString[currTok.Id], wordsToConvert, len(words),
				)
				break loop
			}

			switch currTok.Id {
			case token.Cap:
				capitaliseWords(words)
			case token.Low:
				lowerWords(words)
			case token.Up:
				upperWords(words)
			}
		}

		currTok, err = lxr.NextToken()
	}

	if err != nil {
		return "", err
	}

	return tokensToString(processed)
}
