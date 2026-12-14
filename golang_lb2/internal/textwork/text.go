// Package textwork implements the two string operations for variant 2.
package textwork

import (
	"fmt"
	"io"
	"unicode"
)

// Result is the printed result of one text operation.
type Result struct {
	Label string
	Count int
}

// Analyzer is implemented by each text operation.
type Analyzer interface {
	Analyze([]rune) []Result
}

// PrintResults calls the operation through its interface and prints its results.
func PrintResults(out io.Writer, operation Analyzer, text []rune) {
	for _, result := range operation.Analyze(text) {
		fmt.Fprintf(out, "%s: %d\n", result.Label, result.Count)
	}
}

// WordCounter counts words composed of Unicode letters.
type WordCounter struct{}

func (WordCounter) Analyze(text []rune) []Result {
	return []Result{{"Кількість слів", countWords(text)}}
}

func joiner(r rune) bool {
	return r == '\'' || r == '’' || r == 'ʼ' || r == '-'
}

func countWords(text []rune) int {
	count, inWord := 0, false
	for i, r := range text {
		switch {
		case joiner(r):
			inWord = inWord && i+1 < len(text) &&
				unicode.IsLetter(text[i+1]) && !joiner(text[i+1])
		case unicode.IsLetter(r):
			if !inWord {
				count++
			}
			inWord = true
		case unicode.IsMark(r):
			// A combining mark does not start a word or break one.
		default:
			inWord = false
		}
	}
	return count
}

// PatternCounter counts occurrences of the groups abc and aba.
type PatternCounter struct{}

func (PatternCounter) Analyze(text []rune) []Result {
	return []Result{
		{"Входжень abc", countOccurrences(text, []rune("abc"))},
		{"Входжень aba", countOccurrences(text, []rune("aba"))},
	}
}

func countOccurrences(text, pattern []rune) int {
	count := 0
	for start := 0; start+len(pattern) <= len(text); start++ {
		matches := true
		for i, symbol := range pattern {
			if text[start+i] != symbol {
				matches = false
				break
			}
		}
		if matches {
			count++
		}
	}
	return count
}
