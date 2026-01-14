package main

import (
	"fmt"
	"os"

	"go-reloaded/lexer"
	"go-reloaded/token"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "USAGE: %s input_file output_file\n", os.Args[0])
		os.Exit(1)
	}

	inputFile := os.Args[1]
	// outputFile := os.Args[2]
	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR: could not read file '", inputFile, "':", err)
		os.Exit(1)
	}

	lxr := lexer.New(string(content))

	for {
		tok, err := lxr.NextToken()
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			os.Exit(1)
		}

		if tok.Id == token.EOF {
			fmt.Println(tok.ToString())
			break
		}

		fmt.Println(tok.ToString())
	}
}
