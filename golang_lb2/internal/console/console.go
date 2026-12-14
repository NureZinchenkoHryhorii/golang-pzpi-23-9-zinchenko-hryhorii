// Package console contains input helpers shared by the lab programs.
package console

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// Run executes a lab program with standard input and output.
func Run(run func(*bufio.Reader, io.Writer) error) {
	if err := run(bufio.NewReader(os.Stdin), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// IntRange reads a decimal integer within inclusive bounds.
func IntRange(in *bufio.Reader, min, max int) (int, error) {
	var token string
	if _, err := fmt.Fscan(in, &token); err != nil {
		return 0, fmt.Errorf("Очікувалося ціле число від %d до %d.", min, max)
	}
	n, err := strconv.Atoi(token)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("Очікувалося ціле число від %d до %d.", min, max)
	}
	return n, nil
}

// Floats reads count finite real numbers.
func Floats(in *bufio.Reader, count int) ([]float64, error) {
	values := make([]float64, count)
	for i := range values {
		_, err := fmt.Fscan(in, &values[i])
		if err != nil || math.IsNaN(values[i]) || math.IsInf(values[i], 0) {
			return nil, fmt.Errorf("Очікувалося скінченне дійсне число № %d.", i+1)
		}
	}
	return values, nil
}

// ReadLine reads one text line and removes its line ending.
func ReadLine(in *bufio.Reader) (string, error) {
	line, err := in.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}
