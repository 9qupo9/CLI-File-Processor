package main

import (
	"strings"
	"unicode/utf8"
)

func CountLines(text string) int {
	if text == "" {
		return 0
	}
	return len(strings.Split(text, "\n"))
}

func CountWords(text string) int {
	return len(strings.Fields(text))
}

func CountCharacters(text string) int {
	return utf8.RuneCountInString(text)
}

func ContainsText(text, query string) bool {
	return strings.Contains(text, query)
}
