package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	// Define command-line flags
	var inputFile string
	var outputFile string
	var indent int

	flag.StringVar(&inputFile, "input", "", "Input JSON file (if not provided, reads from stdin)")
	flag.StringVar(&outputFile, "output", "", "Output file (if not provided, writes to stdout)")
	flag.IntVar(&indent, "indent", 2, "Number of spaces for indentation (default: 2)")
	flag.Parse()

	// Read JSON data
	var input io.Reader
	if inputFile != "" {
		file, err := os.Open(inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		input = file
	} else {
		input = os.Stdin
	}

	// Read all data from input
	data, err := io.ReadAll(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	// Parse and format JSON
	var jsonData interface{}
	if err := json.Unmarshal(data, &jsonData); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	// Create indentation string
	indentStr := ""
	for i := 0; i < indent; i++ {
		indentStr += " "
	}

	// Format JSON with proper indentation
	prettyJSON, err := json.MarshalIndent(jsonData, "", indentStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting JSON: %v\n", err)
		os.Exit(1)
	}

	// Write output
	var output io.Writer
	if outputFile != "" {
		file, err := os.Create(outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		output = file
	} else {
		output = os.Stdout
	}

	// Write the pretty-printed JSON
	_, err = output.Write(prettyJSON)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		os.Exit(1)
	}

	// Add newline for better terminal output
	if outputFile == "" {
		fmt.Println()
	}
}
