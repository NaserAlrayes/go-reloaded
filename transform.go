package main

import (
	"regexp"
	"strconv"
	"strings"
)

var caseMarker = regexp.MustCompile(`^\((up|low|cap)(?:, ?(\d+))?\)$`)

func transform(text string) string {
	words := strings.Fields(text)

	words = applyMarkers(words)
	words = fixPunctuation(words)
	words = fixQuotes(words)
	words = fixArticles(words)

	return strings.Join(words, " ")
}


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
