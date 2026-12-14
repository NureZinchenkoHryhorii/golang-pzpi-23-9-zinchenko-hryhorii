// Package console contains shared input helpers for the lab programs.
package console

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

// Run connects a command to standard input and output.
func Run(run func(*bufio.Reader, io.Writer) error) {
	if err := run(bufio.NewReader(os.Stdin), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// IntRange reads one decimal integer within inclusive bounds.
func IntRange(in io.Reader, min, max int) (int, error) {
	var token string
	if _, err := fmt.Fscan(in, &token); err != nil {
		return 0, fmt.Errorf("Очікувалося ціле число від %d до %d.", min, max)
	}
	value, err := strconv.Atoi(token)
	if err != nil || value < min || value > max {
		return 0, fmt.Errorf("Очікувалося ціле число від %d до %d.", min, max)
	}
	return value, nil
}

// Ints reads a fixed number of decimal integers across whitespace.
func Ints(in *bufio.Reader, count int) ([]int64, error) {
	values := make([]int64, count)
	for i := range values {
		var token string
		if _, err := fmt.Fscan(in, &token); err != nil {
			return nil, fmt.Errorf("Очікувалося ціле число на позиції %d.", i+1)
		}
		value, err := strconv.ParseInt(token, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("Некоректне ціле число на позиції %d.", i+1)
		}
		values[i] = value
	}
	return values, nil
}
