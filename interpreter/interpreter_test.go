package interpreter

import (
	"testing"

	"go-reloaded/lexer"
)

func TestWordTokens(t *testing.T) {
	t.Run("single word", func(t *testing.T) {
		input := "word"
		expected := "word"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})

	t.Run("number", func(t *testing.T) {
		input := "1234567890"
		expected := "1234567890"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})

	t.Run("multiple words", func(t *testing.T) {
		input := "Lorem Ipsum is simply dummy text of the printing and typesetting industry"
		expected := "Lorem Ipsum is simply dummy text of the printing and typesetting industry"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("odd spacing", func(t *testing.T) {
		input := "   	Lorem 	     	Ipsum  is  		 		  simply dummy	 text	 "
		expected := "Lorem Ipsum is simply dummy text"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})
}

func TestUnknownTokens(t *testing.T) {
	t.Run("single unknown", func(t *testing.T) {
		input := "$"
		expected := "$"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("multiple unknowns", func(t *testing.T) {
		input := "$ >_< 123 00- 123    ^ 77 & 2%19)"
		expected := "$ >_< 123 00 - 123 ^ 77 & 2 % 19 )"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("odd spacing", func(t *testing.T) {
		input := "$ 	     >_<"
		expected := "$ >_<"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})
}

// quotes

func TestQuoteTokens(t *testing.T) {
	t.Run("empty quotation", func(t *testing.T) {
		input := "''"
		expected := "''"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("single word quotation", func(t *testing.T) {
		input := "'Zone'"
		expected := "'Zone'"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("Full quote", func(t *testing.T) {
		input := "	'Life is like riding a bicycle. To keep your balance, you must keep moving.' "
		expected := "'Life is like riding a bicycle. To keep your balance, you must keep moving.'"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("odd spacing", func(t *testing.T) {
		input := "'   May the \tforce be with you '"
		expected := "'May the force be with you'"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("separate quote", func(t *testing.T) {
		input := "He said:'I am an optimist' , just yesterday."
		expected := "He said: 'I am an optimist', just yesterday."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})
}

func TestBadQuoteTokens(t *testing.T) {
	t.Run("single quote", func(t *testing.T) {
		input := "'"
		expected := "ERROR"

		_, err := Interprate(lexer.New(input))
		if err == nil {
			t.Errorf("Input: %q\nExpected: %q\nError: %v", input, expected, err)
		}
	})

	t.Run("no closing quote", func(t *testing.T) {
		input := "' World"
		expected := "ERROR"

		_, err := Interprate(lexer.New(input))
		if err == nil {
			t.Errorf("Input: %q\nExpected: %q\nError: %v", input, expected, err)
		}
	})

	t.Run("no opening quote", func(t *testing.T) {
		input := "Hello '"
		expected := "ERROR"

		_, err := Interprate(lexer.New(input))
		if err == nil {
			t.Errorf("Input: %q\nExpected: %q\nError: %v", input, expected, err)
		}
	})
}

func TestArticleATokens(t *testing.T) {
	t.Run("lower case", func(t *testing.T) {
		input := "a house a apple a egg a icecream a onion a uncle a carrot"
		expected := "an house an apple an egg an icecream an onion an uncle a carrot"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("upper case", func(t *testing.T) {
		input := "A house A apple A egg A icecream A onion A uncle A carrot"
		expected := "An house An apple An egg An icecream An onion An uncle A carrot"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})
}

func TestPunctuationTokens(t *testing.T) {
	t.Run("full stop", func(t *testing.T) {
		input := "Hello there.Sample text. Green .Joe."
		expected := "Hello there. Sample text. Green. Joe."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("comma", func(t *testing.T) {
		input := "Hello there,Sample text, Green ,Joe,"
		expected := "Hello there, Sample text, Green, Joe,"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("exclamation mark", func(t *testing.T) {
		input := "Hello there!Sample text! Green !Joe!"
		expected := "Hello there! Sample text! Green! Joe!"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("question mark", func(t *testing.T) {
		input := "Hello there?Sample text? Green ?Joe?"
		expected := "Hello there? Sample text? Green? Joe?"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("colon", func(t *testing.T) {
		input := "Hello there:Sample text: Green :Joe:"
		expected := "Hello there: Sample text: Green: Joe:"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("semi-colon", func(t *testing.T) {
		input := "Hello there;Sample text; Green ;Joe;"
		expected := "Hello there; Sample text; Green; Joe;"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})

	t.Run("combination", func(t *testing.T) {
		input := "I was sitting over there ,and then .. . BAMM! !"
		expected := "I was sitting over there, and then... BAMM!!"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
		}
	})
}

func TestHexCommandToken(t *testing.T) {
	t.Run("lower case letters", func(t *testing.T) {
		input := "1234567890abcdef (hex)"
		expected := "1311768467294899695"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})

	t.Run("upper case letters", func(t *testing.T) {
		input := "1234567890ABCDEF (hex)"
		expected := "1311768467294899695"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})
}

func TestBinCommandToken(t *testing.T) {
	t.Run("large binary number", func(t *testing.T) {
		input := "1001000110100010101100111100010010000101010111100110111101111 (bin)"
		expected := "1311768467294899695"

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})
}

func TestCapCommandToken(t *testing.T) {
	t.Run("no arguments", func(t *testing.T) {
		input := "I met James, FELIX, alice, george (cap) and Christina."
		expected := "I met James, FELIX, alice, George and Christina."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})

	t.Run("single argument", func(t *testing.T) {
		input := "I met James, FELIX, alice, george (cap, 4) and Christina."
		expected := "I met James, FELIX, Alice, George and Christina."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})
}

func TestLowCommandToken(t *testing.T) {
	t.Run("no arguments", func(t *testing.T) {
		input := "I met JAMES, felix, ALICE, GEORGE (low) and Christina."
		expected := "I met JAMES, felix, ALICE, george and Christina."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})

	t.Run("single argument", func(t *testing.T) {
		input := "I met JAMES, felix, ALICE, GEORGE (low, 4) and Christina."
		expected := "I met james, felix, alice, george and Christina."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})
}

func TestUpCommandToken(t *testing.T) {
	t.Run("no arguments", func(t *testing.T) {
		input := "I met James, FELIX, alice, george (up) and Christina."
		expected := "I met James, FELIX, alice, GEORGE and Christina."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})

	t.Run("single argument", func(t *testing.T) {
		input := "I met James, FELIX, alice, george (up, 4) and Christina."
		expected := "I met JAMES, FELIX, ALICE, GEORGE and Christina."

		output, err := Interprate(lexer.New(input))
		if err != nil || output != expected {
			t.Errorf("Input: %q; Ouput\t: %q; Expected: %q;", input, output, expected)
		}
	})
}

func TestAllTokens(t *testing.T) {
	input := " it (cap) was ,    it was                            (up)" +
		"Punctuation tests are . .. kinda boring " +
		"foolishness (cap, 6),itwastheepochofbelief,    ,,darkness it?" +
		"   spring!IT!!!WAS THE (low, 3) winter of despair. (up, 3)  " +
		"$ >_< 123 00- 123    ^ 77 & 2%19) 1234567890abcdef (hex) " +
		"1001000110100010101100111100010010000101010111100110111101111 (bin) " +
		"There it was. A amazing rock !   🧐 'Elton John ' " +
		"harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '"
	expected := "It was, it WAS " +
		"Punctuation Tests Are... Kinda Boring " +
		"Foolishness, itwastheepochofbelief,,, darkness it? " +
		"spring! it!!! was the WINTER OF DESPAIR. " +
		"$ >_< 123 00 - 123 ^ 77 & 2 % 19 ) 1311768467294899695 " +
		"1311768467294899695 " +
		"There it was. An amazing rock! 🧐 'Elton John' " +
		"Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'"

	output, err := Interprate(lexer.New(input))
	if err != nil || output != expected {
		t.Errorf("Input: %q\nOuput\t: %q\nExpected: %q\nError: %v", input, output, expected, err)
	}
}
