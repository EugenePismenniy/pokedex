package main

import (
	"strings"
)

func cleanInput(text string) []string {

	var result []string

	trimmedText := strings.TrimSpace(text)
	if len(trimmedText) == 0 {
		return result
	}

	for _, word := range strings.Split(trimmedText, " ") {
		word2 := strings.TrimSpace(word)
		if len(word2) > 0 {
			word2 = strings.ToLower(word2)
			result = append(result, word2)
		}
	}

	return result
}
