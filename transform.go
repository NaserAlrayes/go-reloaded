package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var (
	caseMarker   = regexp.MustCompile(`^\((up|low|cap)(?:, ?(\d+))?\)$`)
	onlyPunct    = regexp.MustCompile(`^[.,!?:;]+$`)
	leadingPunct = regexp.MustCompile(`^([.,!?:;]+)(.*)$`)
)

// transform applies every text rule in order and returns the corrected text.
func transform(text string) string {
	words := strings.Fields(text)

	words = applyMarkers(words)
	words = fixPunctuation(words)
	words = fixQuotes(words)
	words = fixArticles(words)

	return strings.Join(words, " ")
}

// applyMarkers handles (up) (low) (cap) (up, N) (hex) and (bin).
// A marker acts on the words already collected, then is dropped.
func applyMarkers(words []string) []string {
	out := []string{}

	for i := 0; i < len(words); i++ {
		matched := false

		// two tokens joined: "(up," + "2)"
		if i+1 < len(words) {
			if m := caseMarker.FindStringSubmatch(words[i] + " " + words[i+1]); m != nil {
				applyCase(out, m)
				i++
				matched = true
			}
		}

		// single token: "(up)" or "(up,2)"
		if !matched {
			if m := caseMarker.FindStringSubmatch(words[i]); m != nil {
				applyCase(out, m)
				matched = true
			}
		}

		if matched {
			continue
		}

		switch words[i] {
		case "(hex)":
			if len(out) > 0 {
				out[len(out)-1] = convertBase(out[len(out)-1], 16, "hex")
			}
			continue
		case "(bin)":
			if len(out) > 0 {
				out[len(out)-1] = convertBase(out[len(out)-1], 2, "bin")
			}
			continue
		}

		out = append(out, words[i])
	}

	return out
}

// applyCase uppercases, lowercases or capitalizes the last N words of out.
// m is a regex submatch: m[1] is the action, m[2] is the optional count.
func applyCase(out []string, m []string) {
	count := 1
	if m[2] != "" {
		// safe to ignore: \d+ guarantees digits
		count, _ = strconv.Atoi(m[2])
	}

	if count > len(out) {
		count = len(out)
	}

	for j := len(out) - count; j < len(out); j++ {
		switch m[1] {
		case "up":
			out[j] = strings.ToUpper(out[j])
		case "low":
			out[j] = strings.ToLower(out[j])
		case "cap":
			out[j] = capitalize(out[j])
		}
	}
}

// fixPunctuation attaches punctuation to the word before it,
// leaving a space before the word that follows.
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

// fixQuotes moves paired ' marks against the words they enclose.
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

// fixArticles turns "a" into "an" before a word starting with a vowel or h.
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

// findNonASCII reports the first character above the ASCII range.
func findNonASCII(text string) (bad string, ok bool) {
	for _, r := range text {
		if r > 127 {
			return string(r), false
		}
	}
	return "", true
}

// capitalize uppercases the first letter and lowercases the rest.
// Byte slicing is safe only because input is ASCII-only.
func capitalize(word string) string {
	if word == "" {
		return word
	}
	return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
}

// convertBase reads word in the given base and returns its decimal form.
func convertBase(word string, base int, marker string) string {
	n, err := strconv.ParseInt(word, base, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %q is not a valid %s number\n", word, marker)
		os.Exit(1)
	}
	return strconv.FormatInt(n, 10)
}
