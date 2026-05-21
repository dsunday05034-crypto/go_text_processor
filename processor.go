package main

import (
	"bufio"
	"io"
	"strings"
)

// processInOut scans streams line by line.
func processInOut(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	writer := bufio.NewWriter(w)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if _, err := writer.WriteString("\n"); err != nil {
				return err
			}
			continue
		}

		processedLine := processLines(line)
		if _, err := writer.WriteString(processedLine + "\n"); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	return writer.Flush()
}

// processLines pipelines transformations sequentially over a single line of text.
func processLines(line string) string {
	line = applyCommand(line)
	line = cleanText(line)
	line = fixArticle(line)
	return strings.TrimSpace(line)
}
