package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"go-lab-1/internal/console"
)

func wordsByLength(text string) []string {
	const insideWord = "'’ʼ-"
	parts := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) &&
			!strings.ContainsRune(insideWord, r)
	})
	words := make([]string, 0, len(parts))
	for _, part := range parts {
		if word := strings.Trim(part, insideWord); word != "" {
			words = append(words, word)
		}
	}
	sort.SliceStable(words, func(i, j int) bool {
		return utf8.RuneCountInString(words[i]) > utf8.RuneCountInString(words[j])
	})
	return words
}

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Введіть рядок: ")
	line, err := in.ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	words := wordsByLength(line)
	if len(words) == 0 {
		fmt.Fprintln(out, "У рядку немає слів.")
		return nil
	}
	fmt.Fprintln(out, "Слова за спаданням довжини:", strings.Join(words, " "))
	return nil
}

func main() {
	console.Run(run)
}
