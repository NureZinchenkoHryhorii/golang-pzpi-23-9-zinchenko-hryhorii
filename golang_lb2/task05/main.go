package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"go-lab-2/internal/console"
	"go-lab-2/internal/textwork"
)

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Кількість символів n: ")
	line, err := console.ReadLine(in)
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 {
		return fmt.Errorf("n має бути натуральним числом.")
	}
	fmt.Fprint(out, "Введіть послідовність одним рядком: ")
	line, err = console.ReadLine(in)
	if err != nil {
		return err
	}
	symbols := []rune(line)
	if len(symbols) != n {
		return fmt.Errorf("Введено %d символів замість %d.", len(symbols), n)
	}
	textwork.PrintResults(out, textwork.PatternCounter{}, symbols)
	return nil
}

func main() {
	console.Run(run)
}
