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
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("could not read file:", err)
		return
	}

	err = os.WriteFile(outputFile, data, 0o644)
	if err != nil {
		fmt.Println("could not write file:", err)
		return
	}

	
}
