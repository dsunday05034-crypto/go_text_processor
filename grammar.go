package main

import (
	"strings"
)

// fixArticle scans language tokens to transition descriptive indefinite articles.
func fixArticle(s string) string {
	words := strings.Fields(s)
	vowels := "aeiou"
	silentH := map[string]bool{"hour": true, "honest": true, "honor": true, "heir": true}

	for i := 0; i < len(words); i++ {
		if (words[i] == "a" || words[i] == "A") && i+1 < len(words) {
			// Strip trailing punctuation from the subsequent word to evaluate correctly
			next := strings.TrimRight(strings.ToLower(words[i+1]), ".,?!:;")
			if len(next) == 0 {
				continue
			}

			firstRune := rune(next[0])
			if strings.ContainsRune(vowels, firstRune) || silentH[next] {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return strings.Join(words, " ")
}
