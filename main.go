package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	args := os.Args[1:]

	var inputFile io.Reader
	var outputFile io.Writer

	// Check arguments to set input/output targets dynamically.
	// Supports explicit file names or fallback pipes via stdin/stdout.
	switch len(args) {
	case 2:
		inFile, err := os.Open(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
			os.Exit(1)
		}
		defer inFile.Close()
		inputFile = inFile

		outFile, err := os.Create(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer outFile.Close()
		outputFile = outFile

	case 0:
		inputFile = os.Stdin
		outputFile = os.Stdout

	default:
		fmt.Println("Usage: go run . <input_file> <output_file> (or pipe via stdin)")
		os.Exit(1)
	}

	if err := processInOut(inputFile, outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error processing streams: %v\n", err)
		os.Exit(1)
	}
}