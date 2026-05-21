package main

import (
	"regexp"
	"strings"
)

// Global regex definitions for pattern-matching in text cleaning operations.
var (
	punctBefore = regexp.MustCompile(`\s+([.,?!:;]+)`)
	punctAfter  = regexp.MustCompile(`([.,?!:;])([^\s.,?!:;])`)
	quoteTrim   = regexp.MustCompile(`'\s*(.*?)\s*'`)
)

// cleanText drops spaces before punctuation marks and balances quoting spans.
func cleanText(s string) string {
	s = punctBefore.ReplaceAllString(s, "$1")
	s = punctAfter.ReplaceAllString(s, "$1 $2")
	s = quoteTrim.ReplaceAllString(s, "'$1'")
	return strings.TrimSpace(s)
}
