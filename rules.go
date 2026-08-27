package main

import (
	"regexp"
	"strings"
)

var (
	onlyPunct    = regexp.MustCompile(`^[.,!?:;]+$`)
	leadingPunct = regexp.MustCompile(`^([.,!?:;]+)(.*)$`)
)

func fixPunctuation(words []string) []string {
	out := []string{}

	for _, w := range words {
		// punctuation only: "." or "..." or "!?"
		if onlyPunct.MatchString(w) {
			if len(out) > 0 {
				out[len(out)-1] += w
			} else {
				out = append(out, w)
			}
			continue
		}

		// starts with punctuation: ",and"
		if m := leadingPunct.FindStringSubmatch(w); m != nil {
			if len(out) > 0 {
				out[len(out)-1] += m[1]
			} else {
				out = append(out, m[1])
			}
			out = append(out, m[2])
			continue
		}

		out = append(out, w)
	}

	return out
}

func fixQuotes(words []string) []string {
	out := []string{}
	open := false   // are we inside a quoted section?
	attach := false // does the next word need a leading quote?

	for _, w := range words {
		if w == "'" {
			if open {
				// closing quote
				if len(out) > 0 {
					out[len(out)-1] += "'"
				} else {
					out = append(out, "'")
				}
				open = false
			} else {
				// opening quote
				open = true
				attach = true
			}
			continue
		}

		if attach {
			out = append(out, "'"+w)
			attach = false
			continue
		}

		out = append(out, w)
	}

	return out
}

func fixArticles(words []string) []string {
	for i := 0; i < len(words)-1; i++ {
		if words[i] != "a" && words[i] != "A" {
			continue
		}

		next := strings.ToLower(words[i+1])
		if next == "" {
			continue
		}

		switch next[0] {
		case 'a', 'e', 'i', 'o', 'u', 'h':
			words[i] += "n"
		}
	}

	return words
}
