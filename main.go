package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run . <input file> <output file>")
		os.Exit(1)
	}

	if !strings.HasSuffix(os.Args[1], ".txt") || !strings.HasSuffix(os.Args[2], ".txt") {
		fmt.Fprintln(os.Stderr, "error: both files must have a .txt extension")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not read file:", err)
		os.Exit(1)
	}

	text := string(data)

	if len(text) > 1000000 {
		fmt.Fprintf(os.Stderr, "error: input is %d characters, limit is %d\n", len(text), 1000000)
		os.Exit(1)
	}

	if bad, ok := findNonASCII(text); !ok {
		fmt.Fprintf(os.Stderr, "error: input must be ASCII only, found %q\n", bad)
		os.Exit(1)
	}

	result := transform(text)

	if err := os.WriteFile(os.Args[2], []byte(result), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "could not write file:", err)
		os.Exit(1)
	}
}
