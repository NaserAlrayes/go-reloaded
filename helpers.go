package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func findNonASCII(text string) (bad string, ok bool) {
	for _, r := range text {
		if r > 127 {
			return string(r), false
		}
	}
	return "", true
}


func capitalize(word string) string {
	if word == "" {
		return word
	}
	return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
}

func convertBase(word string, base int, marker string) string {
	n, err := strconv.ParseInt(word, base, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %q is not a valid %s number\n", word, marker)
		os.Exit(1)
	}
	return strconv.FormatInt(n, 10)
}
