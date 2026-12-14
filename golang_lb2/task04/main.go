package main

import (
	"bufio"
	"fmt"
	"io"

	"go-lab-2/internal/console"
	"go-lab-2/internal/textwork"
)

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Введіть рядок: ")
	line, err := console.ReadLine(in)
	if err != nil {
		return err
	}
	textwork.PrintResults(out, textwork.WordCounter{}, []rune(line))
	return nil
}

func main() {
	console.Run(run)
}
