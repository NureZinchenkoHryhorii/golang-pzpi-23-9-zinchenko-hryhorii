// Package console connects the lab commands to their terminal.
package console

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"go-lab-3/internal/safe"
)

// Run executes the command or demonstrates panic recovery.
func Run(run func(*bufio.Reader, io.Writer) error) {
	demo := flag.Bool("panic-demo", false, "показати відновлення після паніки")
	flag.Parse()
	err := safe.Run(func() error {
		if *demo {
			panic("демонстраційна помилка")
		}
		return run(bufio.NewReader(os.Stdin), os.Stdout)
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Count reads a decimal integer within inclusive bounds.
func Count(in *bufio.Reader, min, max int) (int, error) {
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
