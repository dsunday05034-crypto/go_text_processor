package main

import (
	"strconv"
	"strings"
	"unicode"
)

// applyCommand parses text for string operations and macro array conversions.
func applyCommand(s string) string {
	words := strings.Fields(s)
	var result []string

	for i := 0; i < len(words); i++ {
		// Handle immediate singular conversions
		if len(result) > 0 {
			last := len(result) - 1
			switch words[i] {
			case "(hex)":
				result[last] = hexTodec(result[last])
				continue
			case "(bin)":
				result[last] = binTodec(result[last])
				continue
			case "(low)":
				result[last] = strings.ToLower(result[last])
				continue
			case "(up)":
				result[last] = strings.ToUpper(result[last])
				continue
			case "(cap)":
				result[last] = capitalize(result[last])
				continue
			}
		}

		// Handle macro array conversions with optional numeric parameters
		if strings.HasPrefix(words[i], "(") && strings.HasSuffix(words[i], ",") && i+1 < len(words) {
			var numStr string
			for _, r := range words[i+1] {
				if unicode.IsDigit(r) {
					numStr += string(r)
				}
			}

			n := 1
			if numStr != "" {
				n, _ = strconv.Atoi(numStr)
			}

			start := len(result) - n
			if start < 0 {
				start = 0
			}

			for j := start; j < len(result); j++ {
				switch words[i] {
				case "(low,":
					result[j] = strings.ToLower(result[j])
				case "(up,":
					result[j] = strings.ToUpper(result[j])
				case "(cap,":
					result[j] = capitalize(result[j])
				}
			}
			i++ // Skip the number element parameter token
			continue
		}
		result = append(result, words[i])
	}
	return strings.Join(result, " ")
}

// capitalize capitalizes the first letter of a word and lowercases the rest.
func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

// hexTodec converts valid Hex values into base-10.
func hexTodec(hex string) string {
	val, err := strconv.ParseInt(hex, 16, 64)
	if err != nil {
		return hex
	}
	return strconv.FormatInt(val, 10)
}

// binTodec converts valid Binary values into base-10.
func binTodec(bin string) string {
	val, err := strconv.ParseInt(bin, 2, 64)
	if err != nil {
		return bin
	}
	return strconv.FormatInt(val, 10)
}
