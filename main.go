package main

import (
	"fmt"
	"io/ioutil"
)

func main() {
	// File name: overview.txt
	filename := "overview.txt"

	// Read file
	content, err := ioutil.ReadFile(filename)
	if err != nil {
		fmt.Println("The file could not be read:", err)
		return
	}

	text := string(content)

	sentences := SplitSentences(text)

	for i, s := range sentences {
		fmt.Printf("%d: %s\n", i+1, s)

		words := CountWord(s)
		fmt.Printf("  Words: %v\n", words)
	}

	counts := WordsPerSentence(text)
	for i, c := range counts {
		fmt.Printf("Sentence %d: %d word\n", i+1, c)
	}

	count := CountSentences(text)
	fmt.Println("Total number of sentences: ", count)

	totalWord := TotalWords(text)
	fmt.Println("Total number of words:", totalWord)

	minWord, maxWord := MaxMinWord(text)
	fmt.Println("Longest word:", maxWord)
	fmt.Println("Shortest word:", minWord)

	w, c := LongestWord(text)
	fmt.Printf("Most repeated: %s (x%d)\n", w, c)

	pal := FindPalindromes(text)
	fmt.Println("Palindrome words: ", pal)

}
