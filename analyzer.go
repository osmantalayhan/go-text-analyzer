package main

import "strings"

func SplitSentences(text string) []string {
	var sentences []string
	var current string

	for _, ch := range text {
		current += string(ch)

		if ch == '.' || ch == '!' || ch == '?' {
			sentence := strings.TrimSpace(current)
			if sentence != "" {
				sentences = append(sentences, sentence)
			}
			current = ""
		}
	}

	leftover := strings.TrimSpace(current)
	if leftover != "" {
		sentences = append(sentences, leftover)
	}
	return sentences
}

func CountWord(sentence string) []string {
	var words []string
	var current string

	for _, ch := range sentence {

		if ch == ' ' || ch == '.' || ch == '!' || ch == '?' || ch == ';' || ch == ',' || ch == '\n' {
			if current != "" {
				words = append(words, current)
				current = ""
			}

		} else {
			current += string(ch)
		}
	}
	if current != "" {
		words = append(words, current)
	}
	return words
}

func TotalWords(text string) int {
	var count int
	var current string

	for _, ch := range text {

		if ch == ' ' || ch == '\n' || ch == '\r' {
			if current != "" {
				count++
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		count++
	}
	return count
}

func CountSentences(text string) int {
	count := 0
	for _, ch := range text {
		if ch == '.' || ch == '!' || ch == '?' {
			count++
		}
	}
	return count
}

func MaxMinWord(text string) (string, string) {
	var current string
	var minWord string
	var maxWord string

	for _, ch := range text {
		if ch == ' ' || ch == '\n' || ch == '\t' || ch == '.' || ch == ',' || ch == '!' || ch == '?' || ch == ';' {
			if current != "" {
				if minWord == "" || len(current) < len(minWord) {
					minWord = current
				}
				if maxWord == "" || len(current) > len(maxWord) {
					maxWord = current
				}
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	return minWord, maxWord
}

func WordsPerSentence(text string) []int {
	sentences := SplitSentences(text)
	counts := make([]int, len(sentences))

	for i, sentence := range sentences {
		words := CountWord(sentence)
		counts[i] = len(words)
	}
	return counts
}

func LongestWord(text string) (string, int) {
	counts := make(map[string]int)

	words := CountWord(text)

	for _, w := range words {
		w = strings.ToLower(strings.Trim(w, ".,!?;:\"'()[]{}"))
		if w == "" {
			continue
		}
		counts[w]++
	}

	var bestWord string
	bestCount := 0
	for w, c := range counts {
		if c > bestCount {
			bestCount = c
			bestWord = w
		}
	}
	return bestWord, bestCount
}

func IsPalindrome(word string) bool {
	n := len(word)
	for i := 0; i < n/2; i++ {
		if word[i] != word[n-1-i] {
			return false
		}
	}
	return true
}
func FindPalindromes(text string) []string {
	var palindromes []string
	words := CountWord(text)

	for _, w := range words {
		if IsPalindrome(w) {
			palindromes = append(palindromes, w)
		}
	}
	return palindromes
}
